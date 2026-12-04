// Package cqrs provides CQRS/ES integration for go-appkit services.
// It wraps go-cqrs-lite/system (the strategic composition layer) and
// projectionhost into a lifecycle-managed EventService that integrates with
// appkit.Service for graceful shutdown.
//
// v0.5.0 BREAKING: the engine room moved from the deprecated stack/sqlite
// preset (removed at go-cqrs-lite v5, ADR-0123) to system.New with a
// DomainConfig/DeploymentConfig split. Operators can swap engines at
// deployment time (Driver/DSN/Pragmas, or a koanf YAML config file);
// developers register commands, queries, and projections on the service.
package cqrs

import (
	"context"
	// aux *sql.DB backs the default DLQ and checkpoint store
	// (projectionhost.DeadLetterStore — host plumbing, not a CQRS table;
	// the rule itself dismisses non-CQRS tables). CQRS state rides the
	// metaengine engines via system.New.
	//cqrs-lint:ignore(E023)
	"database/sql"
	"sync"
	"time"

	_ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // registers the "sqlite" driver (blank-import contract)
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// EventService manages a CQRS/ES event store via go-cqrs-lite/system.
// It wraps a system.System and its projection host with lifecycle
// management that integrates with appkit.Service.
type EventService struct {
	sys    *system.System
	dlq    projectionhost.DeadLetterStore
	auxDB  *sql.DB
	mu     sync.Mutex
	closed bool
}

// NewEventService creates an EventService from the given config.
// The engines declared by the resolved deployment config are opened
// (schema is auto-migrated by the drivers) and the projection host is
// initialized (but not started).
func NewEventService(cfg EventConfig) (*EventService, error) {
	deployment, err := resolveDeployment(cfg)
	if err != nil {
		return nil, err
	}

	aux, dlqStore, err := openAuxResources(cfg, deployment)
	if err != nil {
		return nil, err
	}

	sys, err := buildSystem(cfg, deployment, dlqStore)
	if err != nil {
		return nil, closeOnConstructionFailure(aux, err)
	}

	if aux != nil {
		sys.RegisterCloser(auxCloserName, aux)
	}

	logScreamFindings(cfg, sys)

	return &EventService{ //nolint:exhaustruct_v5 // zero-value mu and closed
		sys:   sys,
		dlq:   dlqStore,
		auxDB: aux,
	}, nil
}

// hostOptions maps EventConfig onto projectionhost options.
// Nil-valued config fields are skipped so projectionhost defaults apply.
// Consumer-supplied HostOptions come first; derived wiring wins conflicts.
// dlqStore is the default (SQL-backed) store resolved at construction; a
// consumer-supplied DLQConfig.Store takes precedence.
func (cfg EventConfig) hostOptions(
	dlqStore projectionhost.DeadLetterStore,
) []projectionhost.HostOption {
	opts := append([]projectionhost.HostOption{}, cfg.HostOptions...)

	if cfg.Logger != nil {
		opts = append(opts, projectionhost.WithLogger(cfg.Logger))
	}

	if cfg.FlightRecorder != nil {
		opts = append(opts,
			projectionhost.WithFlightRecorder(cfg.FlightRecorder, cfg.FlightRecorderTrigger))
	}

	if cfg.Metrics != nil {
		opts = append(opts, projectionhost.WithMetrics(cfg.Metrics))
	}

	if cfg.DLQ != nil {
		store := cfg.DLQ.Store
		if store == nil {
			store = dlqStore
		}

		if store != nil {
			opts = append(opts,
				projectionhost.WithDeadLetterStore(store, cfg.DLQ.Threshold))
		}
	}

	return opts
}

// System returns the underlying system.System.
// Use it for advanced wiring: MetaEngine, Publisher, EventStore,
// SnapshotStore, ProjectionPlan, introspection, and more.
func (es *EventService) System() *system.System {
	return es.sys
}

// Host returns the underlying projectionhost.Host, or nil for deployments
// without a RoleProjections instance.
// Use it to register projections before starting the service.
func (es *EventService) Host() *projectionhost.Host {
	return es.sys.ProjectionHost()
}

// DeadLetterStore returns the configured dead-letter store, or nil when the
// DLQ is disabled. The SQLite default additionally implements
// projectionhost.DeadLetterStoreAdmin (Count, ListPaged, PurgeBefore) via
// type assertion.
func (es *EventService) DeadLetterStore() projectionhost.DeadLetterStore { //nolint:ireturn // upstream interface
	return es.dlq
}

// ReplayDeadLetters re-feeds dead-letter entries to their registered
// projections. It is a pure retry: fix the handler bug first, then call this;
// successful entries are reported in ReplayResult.Replayed and must be
// removed from the store by the caller (Store.Delete or Purge). The host need
// not be running. Returns an error when the DLQ is disabled.
func (es *EventService) ReplayDeadLetters(
	ctx context.Context,
	projectionName string,
) (projectionhost.ReplayResult, error) {
	if es.dlq == nil {
		return projectionhost.ReplayResult{},
			errorfamily.NewRejection("cqrs.dlq_disabled", "DLQ is not configured")
	}

	return es.host().ReplayDeadLetters(ctx, projectionName) //nolint:wrapcheck // delegation
}

// ResetProjection rewinds a projection's checkpoint to the beginning (or to a
// specific event with reset options) so it reprocesses its stream. Pass
// projectionhost.WithPurgeDeadLetters() to also clear its dead-letter
// entries. Use after fixing a handler bug to rebuild a projection's state.
func (es *EventService) ResetProjection(
	ctx context.Context,
	name string,
	opts ...projectionhost.ResetOption,
) error {
	return es.host().Reset(ctx, name, opts...) //nolint:wrapcheck // delegation
}

// DB returns the auxiliary *sql.DB backing the default checkpoint and DLQ
// stores. Returns a Rejection when no auxiliary database exists (memory
// deployments, or fully consumer-supplied stores).
func (es *EventService) DB() (*sql.DB, error) {
	if es.auxDB == nil {
		return nil, errorfamily.NewRejection(
			"cqrs.db_not_sql", "no auxiliary SQL database for this deployment",
		)
	}

	return es.auxDB, nil
}

// ReadyCheck reports whether all registered projections are serving: every
// worker must be live (caught up and processing) or stopped (fully drained,
// normal for batch-style hosts). A worker that is idle before
// StartProjections, still catching up, backing off after a crash, draining,
// or terminally failed makes the service NOT ready — a not-yet-started
// service is never ready. Wire it into appkit.ServiceConfig.ReadyCheck so
// /health/ready serves 503 until projections are caught up and flips back if
// one dies:
//
//	cfg.ReadyCheck = eventSvc.ReadyCheck
//
// The service always runs the system auto-projection worker (the metaengine
// read models); its presence after StartProjections does not block readiness.
func (es *EventService) ReadyCheck() bool {
	for _, state := range es.host().Status() {
		switch state.Status {
		case projectionhost.WorkerLive, projectionhost.WorkerStopped:
			continue
		case projectionhost.WorkerIdle,
			projectionhost.WorkerRunning,
			projectionhost.WorkerBackoff,
			projectionhost.WorkerDraining,
			projectionhost.WorkerFailed:
			return false
		}
	}

	return true
}

// LagPerProjection reports how far behind real-time each projection is, keyed
// by projection name. Useful for dashboards and alerting; the same data
// drives staleness decisions in production.
func (es *EventService) LagPerProjection() map[string]time.Duration {
	return es.host().LagPerProjection()
}

// CheckStaleness reports a Transient error when the maximum projection lag
// exceeds maxStaleness, nil otherwise. Projections run asynchronously, so a
// command handler returning does not imply the read model has moved — use this
// as a read-time guard before serving data from a read model (or serve 503):
// with lag beyond the threshold, the projection will catch up once its worker
// drains the backlog. A maxStaleness <= 0 disables the check; a projection
// that has not processed any event yet counts as fresh.
func (es *EventService) CheckStaleness(maxStaleness time.Duration) error {
	return es.host().CheckStaleness(maxStaleness) //nolint:wrapcheck // delegation
}

// CheckProjectionStaleness is the per-projection variant of CheckStaleness:
// it guards reads served from one named read model instead of the maximum
// across all workers. Rejects (400-class) when the projection is not
// registered; a maxStaleness <= 0 disables the check first.
func (es *EventService) CheckProjectionStaleness(name string, maxStaleness time.Duration) error {
	return es.host().CheckProjectionStaleness(name, maxStaleness) //nolint:wrapcheck // delegation
}

// StartProjections starts the projection host workers.
// Must be called after all projections are registered and before the service begins serving.
func (es *EventService) StartProjections(ctx context.Context) error {
	return es.sys.Start(ctx) //nolint:wrapcheck // delegation
}

// Shutdown gracefully stops projections and closes the event store.
// In-flight commands are drained first via the system's drainer seam,
// bounded by the context, then the system ALWAYS closes — even when the
// drain context expires, engines and registered closers run, so nothing
// leaks on a stuck command handler. Drain and close errors are joined.
// Safe to call multiple times (idempotent via mutex guard).
//
// Delegates to sys.GracefulClose (system ≥ v4.14.0): the drain-error
// always-close contract — the reason this method previously hand-rolled
// Drain + Close + errors.Join — is native there (go-cqrs-lite #67).
func (es *EventService) Shutdown(ctx context.Context) error {
	es.mu.Lock()

	if es.closed {
		es.mu.Unlock()

		return nil
	}

	es.closed = true
	es.mu.Unlock()

	return es.sys.GracefulClose(ctx) //nolint:wrapcheck // delegation
}

// host returns the projection host, tolerating deployments without one.
func (es *EventService) host() *projectionhost.Host {
	return es.sys.ProjectionHost()
}
