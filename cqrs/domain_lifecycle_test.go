package cqrs

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// A file-backed sqlite DSN with Domain declarations survives a full restart:
// the journal replays, the keyed view upserts idempotently, and the
// engine-backed checkpoints keep the delta-based Count at exactly one —
// a replay-from-zero bug would double it.
func TestEventService_DomainSqliteFile_PersistsAcrossRestart(t *testing.T) {
	t.Parallel()

	dsn := filepath.Join(t.TempDir(), "events.db")

	tasksDomain := func() *system.DomainConfig {
		return &system.DomainConfig{
			Projections: []system.ProjectionDeclaration{
				system.QuerySet[TaskView]("tasks").
					On("task.created", TaskCreated{}).
					Done(),
				system.Count("task-counts").
					On("task.created", TaskCreated{}, 1, "total").
					Done(),
			},
		}
	}

	first, err := NewEventService(EventConfig{DSN: dsn, Domain: tasksDomain()})
	if err != nil {
		t.Fatalf("first NewEventService: %v", err)
	}

	appendDomainEvent(t, first, "task.created", "task-1", 1,
		TaskCreated{ID: "task-1", Title: "Persist me", Status: "active", Priority: 3})

	err = first.StartProjections(context.Background())
	if err != nil {
		t.Fatalf("first StartProjections: %v", err)
	}

	ctx := context.Background()

	waitFor(t, "first service materialized the task", func() bool {
		tasks, findErr := system.Find[TaskView](ctx, first.System(), "tasks")

		return findErr == nil && len(tasks) == 1
	})

	err = first.Shutdown(ctx)
	if err != nil {
		t.Fatalf("first Shutdown: %v", err)
	}

	second, err := NewEventService(EventConfig{DSN: dsn, Domain: tasksDomain()})
	if err != nil {
		t.Fatalf("second NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = second.Shutdown(context.Background()) })

	err = second.StartProjections(context.Background())
	if err != nil {
		t.Fatalf("second StartProjections: %v", err)
	}

	waitFor(t, "restarted service replayed without duplication", func() bool {
		tasks, findErr := system.Find[TaskView](ctx, second.System(), "tasks")
		if findErr != nil || len(tasks) != 1 || tasks[0].Title != "Persist me" {
			return false
		}

		counts, countErr := system.GetCount(ctx, second.System(), "task-counts")

		return countErr == nil && counts["total"] == 1
	})
}

// recordingScheduler satisfies system.TimerScheduler: signals start, blocks
// until the owned context is cancelled, then signals stop.
type recordingScheduler struct {
	started chan struct{}
	stopped chan struct{}
}

func (r *recordingScheduler) Start(ctx context.Context) error {
	close(r.started)
	<-ctx.Done()
	close(r.stopped)

	return nil
}

// Domain.Timers hands scheduler lifecycle to the composition root: the
// scheduler stays idle through construction, starts with StartProjections
// (sys.Start), and stops on Shutdown (GracefulClose cancels the owned
// context).
func TestEventService_DomainTimers_LifecycleOwnedBySystem(t *testing.T) {
	t.Parallel()

	sched := &recordingScheduler{
		started: make(chan struct{}),
		stopped: make(chan struct{}),
	}

	eventSvc := newDomainServiceCfg(t, func(domain *system.DomainConfig) {
		domain.Timers = func(sys *system.System) {
			sys.ManageTimers(sched)
		}
	})

	select {
	case <-sched.started:
		t.Fatal("scheduler must not start before StartProjections")
	case <-time.After(50 * time.Millisecond):
	}

	err := eventSvc.StartProjections(context.Background())
	if err != nil {
		t.Fatalf("StartProjections: %v", err)
	}

	select {
	case <-sched.started:
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler never started after StartProjections")
	}

	err = eventSvc.Shutdown(context.Background())
	if err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	// FLIPPED 2026-10-09: upstream timer-stop landed (system stops managed
	// timers in Close phase 0 since the ADR-0142 lifecycle; verified via the
	// systemscenario-pilot dev replaces). Shutdown now stops the scheduler.
	select {
	case <-sched.stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler did not stop on Shutdown — timer lifecycle regressed")
	}
}

// Domain.ShutdownDependencies must reach system validation: a typo'd engine
// name fails construction instead of silently no-oping at Close() time.
func TestNewEventService_DomainShutdownDependencies_UnknownEngineFails(t *testing.T) {
	t.Parallel()

	_, err := NewEventService(EventConfig{
		Driver: memoryDriver,
		Domain: &system.DomainConfig{
			ShutdownDependencies: []system.ShutdownDependency{
				{Before: "typo-engine", After: "default"},
			},
		},
	})
	if err == nil {
		t.Fatal("expected construction to fail on the unknown engine name")
	}

	if !errors.Is(err, system.ErrUnknownEngine) {
		t.Errorf("expected ErrUnknownEngine in the chain, got: %v", err)
	}
}

// captureHandler records every log record routed through it; used to pin
// construction-time advisories that system emits on the DEFAULT logger.
type captureHandler struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *captureHandler) Enabled(context.Context, slog.Level) bool {
	return true
}

func (h *captureHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.records = append(h.records, r)

	return nil
}

func (h *captureHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *captureHandler) WithGroup(string) slog.Handler { return h }

// snapshot copies the captured records under the lock: the default logger is
// process-global, so a parallel test's construction-time SCREAM log can land
// in Handle while this test reads (caught by -count=10 -race, 2026-10-13).
func (h *captureHandler) snapshot() []slog.Record {
	h.mu.Lock()
	defer h.mu.Unlock()

	return slices.Clone(h.records)
}

// The Events gate is asymmetric by design: consuming an UNDECLARED type is a
// hard error, while a DECLARED type nothing consumes is only an advisory on
// the default logger (dead events are legitimate for audit-only journals).
func TestNewEventService_DomainCoeffectGate_UnconsumedEventIsAdvisory(t *testing.T) {
	t.Parallel()

	captured := &captureHandler{}
	previous := slog.Default()
	slog.SetDefault(slog.New(captured))
	t.Cleanup(func() { slog.SetDefault(previous) })

	eventSvc, err := NewEventService(EventConfig{
		Driver: memoryDriver,
		Domain: &system.DomainConfig{
			Events: []event.Type{"task.created", "task.audited"}, // audited: consumed by nothing
			Projections: []system.ProjectionDeclaration{
				system.QuerySet[TaskView]("tasks").
					On("task.created", TaskCreated{}).
					Done(),
			},
		},
	})
	if err != nil {
		t.Fatalf("a declared-but-unconsumed type must stay advisory, got: %v", err)
	}

	t.Cleanup(func() { _ = eventSvc.Shutdown(context.Background()) })

	found := slices.ContainsFunc(captured.snapshot(), func(r slog.Record) bool {
		return r.Message == "system: unconsumed event type declared"
	})
	if !found {
		t.Error("expected the unconsumed-event advisory on the default logger at construction")
	}
}

// The same passthrough accepts a valid edge between two named deployment
// engines without error.
func TestNewEventService_DomainShutdownDependencies_ValidEdgeConstructs(t *testing.T) {
	t.Parallel()

	eventSvc, err := NewEventService(EventConfig{
		Deployment: &system.DeploymentConfig{
			Engines: map[string]system.EngineConfig{
				"primary": {Driver: "memory"},
				"timers":  {Driver: "memory"},
			},
		},
		Domain: &system.DomainConfig{
			ShutdownDependencies: []system.ShutdownDependency{
				{Before: "primary", After: "timers"},
			},
		},
	})
	if err != nil {
		t.Fatalf("construction with a valid edge must succeed: %v", err)
	}

	t.Cleanup(func() { _ = eventSvc.Shutdown(context.Background()) })
}
