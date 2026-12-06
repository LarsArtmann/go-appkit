package cqrs

// Tests for the EventConfig.Domain merge contract (mergeDomain) and the
// behavioral metaengine surface it unlocks through a live EventService:
// QuerySet/Find round-trips, the Events coeffect typo gate, bootstrap-skip,
// and Evolve/Lookup point reads.

import (
	"context"
	"log/slog"
	"reflect"
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// ── Merge contract (pure unit) ──

func TestMergeDomain_NilDomain_KeepsWrapperBehavior(t *testing.T) {
	t.Parallel()

	merged := mergeDomain(EventConfig{}, newInFlightTracker(), nil, nil)

	if len(merged.Projections) != 1 {
		t.Errorf("nil Domain: expected the single bootstrap projection, got %d", len(merged.Projections))
	}

	if len(merged.Middleware) != 1 {
		t.Errorf("nil Domain: expected only the tracker (nil auditor adds nothing), got %d",
			len(merged.Middleware))
	}

	if merged.CheckpointStore != nil {
		t.Error("nil Domain: expected nil CheckpointStore (system default)")
	}

	if len(merged.ProjectionHostOptions) != 0 {
		t.Errorf("nil Domain: expected no host options, got %d", len(merged.ProjectionHostOptions))
	}
}

func TestMergeDomain_MiddlewareOrder_TrackerThenDomainThenConfig(t *testing.T) {
	t.Parallel()

	tracker := newInFlightTracker()

	var order []string

	var pendingInsideDomainTag int

	domainMW := func(next command.Handler) command.Handler {
		return func(ctx context.Context, cmd command.Command) error {
			pendingInsideDomainTag = tracker.pendingCount()
			order = append(order, "domain")

			return next(ctx, cmd)
		}
	}

	cfgMW := func(next command.Handler) command.Handler {
		return func(ctx context.Context, cmd command.Command) error {
			order = append(order, "config")

			return next(ctx, cmd)
		}
	}

	merged := mergeDomain(EventConfig{
		CommandMiddleware: []command.Middleware{cfgMW},
		Domain:            &system.DomainConfig{Middleware: []command.Middleware{domainMW}},
	}, tracker, nil, nil)

	if len(merged.Middleware) != 3 {
		t.Fatalf(
			"expected 3 middleware (tracker, domain, config — nil auditor adds nothing), got %d",
			len(merged.Middleware),
		)
	}

	handler := command.Handler(func(_ context.Context, _ command.Command) error { return nil })
	for _, mw := range slices.Backward(merged.Middleware) {
		handler = mw(handler)
	}

	cmd, err := command.New("merge.order", id.NewStreamID())
	if err != nil {
		t.Fatalf("create command: %v", err)
	}

	invokeErr := handler(context.Background(), cmd)
	if invokeErr != nil {
		t.Fatalf("invoke chain: %v", invokeErr)
	}

	if !slices.Equal(order, []string{"domain", "config"}) {
		t.Errorf("expected domain middleware before config middleware, got %v", order)
	}

	if pendingInsideDomainTag != 1 {
		t.Errorf("domain middleware must run INSIDE the tracker (pending=1), saw pending=%d",
			pendingInsideDomainTag)
	}

	if got := tracker.pendingCount(); got != 0 {
		t.Errorf("tracker must release the command after the chain, pending=%d", got)
	}
}

func TestMergeDomain_ConsumerProjections_ReplaceBootstrap(t *testing.T) {
	t.Parallel()

	consumer := []system.ProjectionDeclaration{
		system.Lookup[TaskView]("get-task").
			On("task.created", TaskCreated{}).
			Done(),
	}

	merged := mergeDomain(EventConfig{
		Domain: &system.DomainConfig{Projections: consumer},
	}, newInFlightTracker(), nil, nil)

	if len(merged.Projections) != 1 {
		t.Fatalf("consumer declared 1 projection: expected it verbatim, got %d", len(merged.Projections))
	}

	if &merged.Projections[0] != &consumer[0] {
		t.Error("consumer projections must be passed through verbatim, not copied")
	}
}

func TestMergeDomain_EmptyDomainProjections_KeepBootstrap(t *testing.T) {
	t.Parallel()

	merged := mergeDomain(EventConfig{
		Domain: &system.DomainConfig{},
	}, newInFlightTracker(), nil, nil)

	if len(merged.Projections) != 1 {
		t.Errorf("empty Domain projections: expected the bootstrap declaration, got %d", len(merged.Projections))
	}
}

func TestMergeDomain_HostOptions_DerivedAppendedLast(t *testing.T) {
	t.Parallel()

	marker := projectionhost.WithBatchSize(1)

	merged := mergeDomain(EventConfig{
		Logger: slog.New(slog.DiscardHandler),
		Domain: &system.DomainConfig{ProjectionHostOptions: []projectionhost.HostOption{marker}},
	}, newInFlightTracker(), nil, nil)

	// Domain's marker (1) + derived WithLogger (1); derived wiring sits
	// after consumer options so it wins conflicts (hostOptions contract).
	if len(merged.ProjectionHostOptions) != 2 {
		t.Errorf("expected domain option + derived WithLogger, got %d", len(merged.ProjectionHostOptions))
	}
}

func TestMergeDomain_CheckpointStore_ConfigWins_ThenDomainFallback(t *testing.T) {
	t.Parallel()

	fromDomain := &countingCheckpointStore{}
	fromConfig := &countingCheckpointStore{}

	fallback := mergeDomain(EventConfig{
		Domain: &system.DomainConfig{CheckpointStore: fromDomain},
	}, newInFlightTracker(), nil, nil)
	if fallback.CheckpointStore != fromDomain {
		t.Error("nil EventConfig.CheckpointStore must fall back to Domain.CheckpointStore")
	}

	override := mergeDomain(EventConfig{
		CheckpointStore: fromConfig,
		Domain:          &system.DomainConfig{CheckpointStore: fromDomain},
	}, newInFlightTracker(), nil, nil)
	if override.CheckpointStore != fromConfig {
		t.Error("EventConfig.CheckpointStore must win over Domain.CheckpointStore")
	}
}

func TestMergeDomain_Passthrough_Verbatim(t *testing.T) {
	t.Parallel()

	commands := func(*system.System) {}
	queries := func(*system.System) {}
	timers := func(*system.System) {}
	decoder := func(_ string, _ []byte) (any, error) { return map[string]any{}, nil }

	consumer := &system.DomainConfig{
		Commands:                  commands,
		Queries:                   queries,
		Timers:                    timers,
		Events:                    []event.Type{"task.created", "task.completed"},
		DisableCoeffectValidation: true,
		ProjectionDecoder:         decoder,
		ShutdownDependencies:      []system.ShutdownDependency{{Before: "a", After: "b"}},
		Evolutions: []system.EvolutionSpec{
			system.Evolve[TaskView]("task").On("task.created", TaskCreated{}).Done(),
		},
	}

	merged := mergeDomain(EventConfig{Domain: consumer}, newInFlightTracker(), nil, nil)

	if reflect.ValueOf(merged.Commands).Pointer() != reflect.ValueOf(commands).Pointer() ||
		reflect.ValueOf(merged.Queries).Pointer() != reflect.ValueOf(queries).Pointer() ||
		reflect.ValueOf(merged.Timers).Pointer() != reflect.ValueOf(timers).Pointer() {
		t.Error("Commands/Queries/Timers funcs must pass through verbatim")
	}

	if reflect.ValueOf(merged.ProjectionDecoder).Pointer() != reflect.ValueOf(decoder).Pointer() {
		t.Error("ProjectionDecoder must pass through verbatim")
	}

	if !slices.Equal(merged.Events, consumer.Events) {
		t.Errorf("Events must pass through verbatim, got %v", merged.Events)
	}

	if !merged.DisableCoeffectValidation {
		t.Error("DisableCoeffectValidation must pass through verbatim")
	}

	if !slices.EqualFunc(merged.ShutdownDependencies, consumer.ShutdownDependencies,
		func(a, b system.ShutdownDependency) bool { return a == b }) {
		t.Errorf("ShutdownDependencies must pass through verbatim, got %v", merged.ShutdownDependencies)
	}

	if len(merged.Evolutions) != 1 || merged.Evolutions[0] != consumer.Evolutions[0] {
		t.Error("Evolutions must pass through verbatim")
	}
}

// ── Behavioral surface (live EventService) ──

// TaskView is the declared read model for the domain tests.
type TaskView struct {
	ID       string
	Title    string
	Status   string
	Priority int
}

// TaskCreated follows the Created/Updated/Deleted sample-name convention.
type TaskCreated struct {
	ID       string
	Title    string
	Status   string
	Priority int
}

// TaskCompleted has no convention suffix: it needs an explicit fold.
type TaskCompleted struct {
	ID string
}

// newDomainService builds a memory-backed service whose Domain declares a
// filterable, sortable TaskView QuerySet.
func newDomainService(t *testing.T) *EventService {
	t.Helper()

	return newDomainServiceCfg(t, func(domain *system.DomainConfig) {
		domain.Projections = []system.ProjectionDeclaration{
			system.QuerySet[TaskView]("tasks").
				On("task.created", TaskCreated{}).
				Filterable("status").
				Sortable("priority", false).
				Done(),
		}
	})
}

// newDomainServiceCfg lets a test customize the DomainConfig before
// construction; Driver and Domain are always set.
func newDomainServiceCfg(t *testing.T, customize func(*system.DomainConfig)) *EventService {
	t.Helper()

	domain := &system.DomainConfig{}
	customize(domain)

	eventSvc, err := NewEventService(EventConfig{
		Driver: memoryDriver,
		Domain: domain,
	})
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = eventSvc.Shutdown(context.Background()) })

	return eventSvc
}

// appendDomainEvent saves payload as the given version on the entity's
// stream in the journal.
func appendDomainEvent(
	t *testing.T,
	eventSvc *EventService,
	eventType event.Type,
	entity string,
	version event.Version,
	payload any,
) {
	t.Helper()

	streamID, err := id.ParseStreamID(entity)
	if err != nil {
		t.Fatalf("parse stream id %q: %v", entity, err)
	}

	evt, err := event.New(eventType, streamID, "tasks", version, payload)
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	ref := id.NewStreamRef("tasks", streamID)

	err = eventSvc.System().EventStore().Save(context.Background(), ref, []event.Event{evt}, version-1)
	if err != nil {
		t.Fatalf("save event: %v", err)
	}
}
