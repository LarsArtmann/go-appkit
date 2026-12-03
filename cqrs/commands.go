package cqrs

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/middleware/v4"
	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// DefaultCommandMiddleware composes a sane command chain: recovery,
// optional OTel tracing (omit when tracer is nil), and logging. Retry,
// idempotency, and circuit breaking are deliberately NOT defaults — they
// change command semantics and belong to the consumer (append them via
// EventConfig.CommandMiddleware).
//
// The rest of this file is the typed C/Q facade: registration and dispatch
// passthroughs to the underlying system.System, and the in-flight command
// drain used by Shutdown.
func DefaultCommandMiddleware(logger *slog.Logger, tracer cqrsotel.Tracer) []command.Middleware {
	chain := []command.Middleware{middleware.CommandRecovery()}

	if tracer != nil {
		chain = append(chain, middleware.CommandTracing(tracer))
	}

	if logger != nil {
		chain = append(chain, middleware.CommandLogging(logger))
	}

	return chain
}

// RegisterDecider registers a decider for a stream type (typed passthrough
// to system.RegisterDecider). Must be called before the matching
// RegisterCommand.
func RegisterDecider[State any](
	svc *EventService,
	streamType string,
	d decider.Decider[State],
	opts ...system.RegisterDeciderOption,
) error {
	return system.RegisterDecider(svc.sys, streamType, d, opts...) //nolint:wrapcheck // delegation
}

// RegisterCommand registers a typed command handler that returns an
// system.Op (typed passthrough to system.RegisterCommand).
func RegisterCommand[Cmd command.Command, State any](
	svc *EventService,
	name command.Type,
	handler func(ctx context.Context, cmd Cmd) system.Op[State],
) error {
	return system.RegisterCommand[Cmd, State](svc.sys, name, handler)
}

// RegisterQuery registers a typed query handler (typed passthrough to
// system.RegisterQuery).
func RegisterQuery[Q any, R any](
	svc *EventService,
	name string,
	handler func(ctx context.Context, query Q) (R, error),
) error {
	return system.RegisterQuery[Q, R](svc.sys, name, handler)
}

// Dispatch sends a command through the service's command dispatcher
// (domain middleware included). The handler must have been registered via
// RegisterCommand.
func (svc *EventService) Dispatch(ctx context.Context, cmd command.Command) error {
	return svc.sys.CommandDispatcher().Dispatch(ctx, cmd) //nolint:wrapcheck // delegation
}

// DispatchQuery dispatches a typed query and returns the result (typed
// passthrough to system.DispatchQuery).
func DispatchQuery[Q query.Query, R any](ctx context.Context, svc *EventService, query Q) (R, error) {
	return system.DispatchQuery[Q, R](ctx, svc.sys, query)
}

// DispatchQueryChecked guards a typed query with the read-your-writes
// staleness check: when the maximum projection lag exceeds maxStaleness the
// query is NOT answered — the staleness error (Transient family, ideal for
// 503s) is returned instead. A maxStaleness <= 0 disables the check.
func DispatchQueryChecked[Q query.Query, R any](
	ctx context.Context,
	svc *EventService,
	maxStaleness time.Duration,
	query Q,
) (R, error) {
	var zero R

	staleErr := svc.CheckStaleness(maxStaleness)
	if staleErr != nil {
		return zero, staleErr
	}

	return DispatchQuery[Q, R](ctx, svc, query)
}

// CommandDispatcher exposes the raw command dispatcher for advanced wiring
// (publish middleware, per-name inspection).
func (svc *EventService) CommandDispatcher() *command.Dispatcher {
	return svc.sys.CommandDispatcher()
}

// QueryDispatcher exposes the raw query dispatcher for advanced wiring.
func (svc *EventService) QueryDispatcher() *query.Dispatcher {
	return svc.sys.QueryDispatcher()
}

// CommandStore exposes the system's command audit store (nil on deployments
// without one). The default-ON audit recorders write it; consumers may
// read it to feed journals or the cqrs-htmx /cqrs/commands panel.
func (svc *EventService) CommandStore() command.Store { //nolint:ireturn // upstream interface
	return svc.sys.CommandStore()
}

// QueryStore exposes the system's query audit store (nil on deployments
// without one). The default-ON audit recorders write it; consumers may
// read it to feed journals or the cqrs-htmx /cqrs/queries panel.
func (svc *EventService) QueryStore() query.QueryStore { //nolint:ireturn // upstream interface
	return svc.sys.QueryStore()
}

// QueriesForUser returns the audit records of the queries a user was
// recorded issuing, oldest first; a zero userID matches the anonymous reads.
// It answers from the query log the default audit trail writes, so it
// returns nothing when EventConfig.Audit is off. One call reads the whole
// log, so it suits an interactive request on a log of tens of thousands of
// records, not an unbounded one (trim with the system's TrimQueryLogBefore).
// A deployment without a query store answers query.ErrJournalRequired; a
// read failure is returned as the journal reported it.
func (svc *EventService) QueriesForUser(
	ctx context.Context,
	userID id.UserID,
) ([]*query.PersistedQuery, error) {
	journal, ok := svc.sys.QueryStore().(query.QueryJournal)
	if !ok {
		return nil, query.ErrJournalRequired
	}

	return query.ForUser(ctx, journal, userID) //nolint:wrapcheck // delegation
}

// QueriesForActor is QueriesForUser for the actor on the record. The cost
// and error contract are the same.
func (svc *EventService) QueriesForActor(
	ctx context.Context,
	actorID id.ActorID,
) ([]*query.PersistedQuery, error) {
	journal, ok := svc.sys.QueryStore().(query.QueryJournal)
	if !ok {
		return nil, query.ErrJournalRequired
	}

	return query.ForActor(ctx, journal, actorID) //nolint:wrapcheck // delegation
}

// TrimQueryLogBefore erases every query audit record older than cutoff and
// returns how many went. It is the retention knob for the log the default
// audit trail writes: what remains folds to the same state, so nothing else
// is touched. The engine must implement metaengine.JournalSweeper (the
// SQLite and Turso engines do); any other engine, and a deployment without
// a query store, answers an error matching system.ErrTrimUnavailable.
func (svc *EventService) TrimQueryLogBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return svc.sys.TrimQueryLogBefore(ctx, cutoff) //nolint:wrapcheck // delegation
}

// TrimCommandLogBefore is TrimQueryLogBefore for the command audit records,
// with the same contract.
func (svc *EventService) TrimCommandLogBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return svc.sys.TrimCommandLogBefore(ctx, cutoff) //nolint:wrapcheck // delegation
}

// inFlightTracker counts commands executing through the outermost
// middleware slot so shutdown can wait for them before closing engines.
// It implements system.Drainer and is registered on the system at
// construction (sys.RegisterDrainer), so sys.Drain/GracefulClose waits for
// entire command chains before infrastructure connections drop.
type inFlightTracker struct {
	mu      sync.Mutex
	pending int
}

// newInFlightTracker creates a tracker.
func newInFlightTracker() *inFlightTracker {
	return &inFlightTracker{} //nolint:exhaustruct_v5 // zero-value fields
}

// commandMiddleware returns the outermost tracking middleware.
func (t *inFlightTracker) commandMiddleware() command.Middleware {
	return func(next command.Handler) command.Handler {
		return func(ctx context.Context, cmd command.Command) error {
			t.enter()
			defer t.exit()

			return next(ctx, cmd)
		}
	}
}

// enter records an in-flight command.
func (t *inFlightTracker) enter() {
	t.mu.Lock()
	t.pending++
	t.mu.Unlock()
}

// exit records a completed command.
func (t *inFlightTracker) exit() {
	t.mu.Lock()
	t.pending--
	t.mu.Unlock()
}

// pendingCount snapshots the in-flight count.
func (t *inFlightTracker) pendingCount() int {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.pending
}

// Drain blocks until all in-flight commands complete or the context
// expires. It never aborts running commands — that is the engines' job via
// context cancellation during close. Satisfies system.Drainer.
func (t *inFlightTracker) Drain(ctx context.Context) error {
	// Shutdown drain poll of an in-process counter, not a domain timer: there
	// are no deadlines to schedule. Durable, crash-safe deadline management is
	// the consumer's DomainConfig.Timers concern.
	//cqrs-lint:ignore(F009)
	ticker := time.NewTicker(2 * time.Millisecond)
	defer ticker.Stop()

	for t.pendingCount() > 0 {
		select {
		case <-ctx.Done():
			return errorfamily.Wrap(ctx.Err(), errorfamily.Transient,
				"cqrs.drain_cancelled", "drain cancelled before in-flight commands finished")
		case <-ticker.C:
		}
	}

	return nil
}
