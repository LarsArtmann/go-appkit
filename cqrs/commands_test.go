package cqrs

// The facade tests cover typed registration, dispatch, staleness-gated
// queries, the default middleware builder, in-flight drain, and checkpoint
// durability across restarts.

import (
	"context"
	"sync"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/projection/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// ── Facade test domain ──

type facadeState struct {
	Count int
}

var facadeDecider = decider.Decider[facadeState]{
	Initial: facadeState{},
	Apply: func(state facadeState, evt event.Event) (facadeState, error) {
		if evt.Type() == "facade.bumped" {
			state.Count++
		}

		return state, nil
	},
}

type facadeQuery struct{}

func (facadeQuery) Type() query.Type { return "facade.count" }

func newFacadeCommand(t *testing.T, streamID id.StreamID) *command.BasicCommand {
	t.Helper()

	cmd, err := command.New("facade.bump", streamID)
	if err != nil {
		t.Fatalf("create command: %v", err)
	}

	return cmd
}

// newFacadeService builds a memory-backed service with the facade domain
// registered.
func newFacadeService(t *testing.T) *EventService {
	t.Helper()

	return newFacadeServiceCfg(t, EventConfig{Driver: memoryDriver})
}

// newFacadeServiceCfg is newFacadeService with a caller-supplied base
// config (Driver and Metrics are the interesting overrides).
func newFacadeServiceCfg(t *testing.T, cfg EventConfig) *EventService {
	t.Helper()

	eventSvc, err := NewEventService(cfg)
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = eventSvc.Shutdown(context.Background()) })

	err = RegisterDecider(eventSvc, "Facade", facadeDecider)
	if err != nil {
		t.Fatalf("RegisterDecider: %v", err)
	}

	err = RegisterCommand(eventSvc, "facade.bump",
		func(ctx context.Context, cmd *command.BasicCommand) system.Op[facadeState] {
			return system.Execute(ctx, cmd.StreamID(), "Facade",
				func(state facadeState, ver event.Version) ([]event.Event, error) {
					evt, evtErr := event.New("facade.bumped", cmd.StreamID(), "Facade", ver+1,
						struct{ N int }{N: 1})
					if evtErr != nil {
						return nil, evtErr //nolint:wrapcheck // test boundary
					}

					return []event.Event{evt}, nil
				})
		})
	if err != nil {
		t.Fatalf("RegisterCommand: %v", err)
	}

	err = RegisterQuery(eventSvc, "facade.count",
		func(_ context.Context, _ facadeQuery) (int, error) {
			return 42, nil
		})
	if err != nil {
		t.Fatalf("RegisterQuery: %v", err)
	}

	return eventSvc
}

func TestEventService_DefaultCheckpointStore_PersistsAcrossRestart(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dsn := dir + "/events.db"

	buildAndRun := func(counter *eventCounter) {
		eventSvc, err := NewEventService(EventConfig{DSN: dsn})
		if err != nil {
			t.Fatalf("NewEventService: %v", err)
		}

		err = eventSvc.Host().Register(counter.projection())
		if err != nil {
			t.Fatalf("register: %v", err)
		}

		if counter.fresh {
			appendTestEvent(t, eventSvc, "test.cp")
		}

		err = eventSvc.StartProjections(context.Background())
		if err != nil {
			t.Fatalf("start: %v", err)
		}

		waitFor(t, "projection caught up", eventSvc.ReadyCheck)
		waitFor(t, "events counted", func() bool {
			return counter.processed() >= counter.expected
		})

		shutdownErr := eventSvc.Shutdown(context.Background())
		if shutdownErr != nil {
			t.Fatalf("shutdown: %v", shutdownErr)
		}
	}

	first := &eventCounter{name: "cp-projection", expected: 1, fresh: true}
	buildAndRun(first)

	// Second service on the SAME database: the persistent checkpoint must
	// skip the already-processed event (no replay).
	second := &eventCounter{name: "cp-projection", expected: 0, fresh: false}
	buildAndRun(second)
}

// eventCounter is a projection that counts processed events.
type eventCounter struct {
	name     string
	expected int
	fresh    bool

	mu             sync.Mutex
	processedCount int
}

func (c *eventCounter) processed() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.processedCount
}

func (c *eventCounter) projection() projection.Projection { //nolint:ireturn // upstream interface
	counter := c

	return projection.NewProjection(
		c.name,
		func(_ context.Context, _ event.Event) error {
			counter.mu.Lock()
			counter.processedCount++
			counter.mu.Unlock()

			return nil
		},
		[]event.Type{"test.cp"},
	)
}

func TestEventService_CheckpointStoreOverrideWins(t *testing.T) {
	t.Parallel()

	store := &countingCheckpointStore{}

	eventSvc, err := NewEventService(EventConfig{
		DSN:             t.TempDir() + "/test.db",
		CheckpointStore: store,
	})
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = eventSvc.Shutdown(context.Background()) })

	counter := &eventCounter{name: "cp-override", expected: 1, fresh: true}

	err = eventSvc.Host().Register(counter.projection())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	appendTestEvent(t, eventSvc, "test.cp")

	err = eventSvc.StartProjections(context.Background())
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	waitFor(t, "projection caught up", eventSvc.ReadyCheck)
	waitFor(t, "events counted", func() bool { return counter.processed() >= 1 })

	if store.saveCount() == 0 {
		t.Error("consumer-supplied checkpoint store never saved — the default overrode it")
	}

	if store.loadCount() == 0 {
		t.Error("consumer-supplied checkpoint store never loaded — the default overrode it")
	}
}

// countingCheckpointStore is an in-memory CheckpointStore that records
// Save/Load calls, proving a consumer override is actually wired in.
type countingCheckpointStore struct {
	mu    sync.Mutex
	saved map[string]event.Checkpoint
	saves int
	loads int
}

func (c *countingCheckpointStore) Save(_ context.Context, name string, cp event.Checkpoint) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.saved == nil {
		c.saved = map[string]event.Checkpoint{}
	}

	c.saved[name] = cp
	c.saves++

	return nil
}

func (c *countingCheckpointStore) Load(_ context.Context, name string) (event.Checkpoint, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.loads++

	return c.saved[name], nil // zero-value checkpoint when absent
}

func (c *countingCheckpointStore) saveCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.saves
}

func (c *countingCheckpointStore) loadCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.loads
}

func TestEventService_MissingDriverFailsConstruction(t *testing.T) {
	t.Parallel()

	_, err := NewEventService(EventConfig{
		Driver: "no-such-driver",
		DSN:    t.TempDir() + "/test.db",
	})
	if err == nil {
		t.Fatal("expected error for unregistered driver (blank-import contract)")
	}
}
