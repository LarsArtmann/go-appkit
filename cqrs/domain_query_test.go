package cqrs

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"github.com/samber/lo"
)

// waitFindTasks polls the declared QuerySet until it holds want rows.
func waitFindTasks(t *testing.T, eventSvc *EventService, want int) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		rows, err := system.Find[TaskView](context.Background(), eventSvc.System(), "tasks")
		if err == nil && len(rows) == want {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("timed out waiting for %d rows in the tasks QuerySet", want)
}

func TestEventService_DomainQuerySet_FindRoundTrip(t *testing.T) {
	t.Parallel()

	eventSvc := newDomainService(t)

	appendDomainEvent(t, eventSvc, "task.created", "task-1", 1,
		TaskCreated{ID: "task-1", Title: "Write domain tests", Status: "active", Priority: 2})
	appendDomainEvent(t, eventSvc, "task.created", "task-2", 1,
		TaskCreated{ID: "task-2", Title: "Ship v0.7.0", Status: "active", Priority: 5})
	appendDomainEvent(t, eventSvc, "task.created", "task-3", 1,
		TaskCreated{ID: "task-3", Title: "File the coeffect typo", Status: "done", Priority: 1})

	err := eventSvc.StartProjections(context.Background())
	if err != nil {
		t.Fatalf("StartProjections: %v", err)
	}

	waitFindTasks(t, eventSvc, 3)

	ctx := context.Background()
	sys := eventSvc.System()

	all, err := system.Find[TaskView](ctx, sys, "tasks")
	if err != nil {
		t.Fatalf("find all: %v", err)
	}

	if len(all) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(all))
	}

	active, err := system.Find[TaskView](ctx, sys, "tasks", system.Where("status", "active"))
	if err != nil {
		t.Fatalf("find filtered: %v", err)
	}

	if len(active) != 2 {
		t.Fatalf("expected 2 active tasks, got %d", len(active))
	}

	for _, task := range active {
		if task.Status != "active" {
			t.Errorf("filter leaked a %q task", task.Status)
		}
	}

	byPriority, err := system.Find[TaskView](ctx, sys, "tasks",
		system.OrderBy("priority", system.Desc))
	if err != nil {
		t.Fatalf("find sorted: %v", err)
	}

	if len(byPriority) != 3 || byPriority[0].ID != "task-2" || byPriority[2].ID != "task-3" {
		t.Errorf("priority-desc sort wrong: %+v", byPriority)
	}

	top, err := system.Find[TaskView](ctx, sys, "tasks",
		system.Where("status", "active"),
		system.OrderBy("priority", system.Desc),
		system.Limit(1))
	if err != nil {
		t.Fatalf("find filtered+sorted+limited: %v", err)
	}

	if len(top) != 1 || top[0].ID != "task-2" {
		t.Errorf("combined options wrong: %+v", top)
	}
}

func TestNewEventService_DomainCoeffectGate_RejectsDanglingSubscription(t *testing.T) {
	t.Parallel()

	_, err := NewEventService(EventConfig{
		Driver: memoryDriver,
		Domain: &system.DomainConfig{
			Events: []event.Type{"task.created"},
			Projections: []system.ProjectionDeclaration{
				// A count projection: consumes arbitrary event types without
				// the Created/Updated/Deleted sample convention, so the typo'd
				// type survives builder validation and hits the gate.
				system.Count("task-counts").
					On("task.creted", TaskCreated{}, 1, "ID"). // the typo the gate exists for
					Done(),
			},
		},
	})
	if err == nil {
		t.Fatal("expected construction to fail on the undeclared event type")
	}

	if !errors.Is(err, system.ErrDanglingEventSubscription) {
		t.Errorf("expected ErrDanglingEventSubscription in the chain, got: %v", err)
	}
}

func TestEventService_DomainBootstrapSkipped_WhenConsumerDeclaresProjections(t *testing.T) {
	t.Parallel()

	withDomain := newDomainService(t)

	names := planQueryNames(t, withDomain)
	if !slices.Contains(names, "tasks") {
		t.Errorf("consumer projection missing from plan: %v", names)
	}

	if slices.Contains(names, hostBootstrapDeclaration) {
		t.Errorf("bootstrap must be skipped when the consumer declares projections: %v", names)
	}

	withoutDomain, err := NewEventService(EventConfig{Driver: memoryDriver})
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = withoutDomain.Shutdown(context.Background()) })

	if !slices.Contains(planQueryNames(t, withoutDomain), hostBootstrapDeclaration) {
		t.Error("nil Domain must keep the bootstrap declaration (host guarantee)")
	}
}

// planQueryNames collects the projection plan's query names.
func planQueryNames(t *testing.T, eventSvc *EventService) []string {
	t.Helper()

	plan := eventSvc.System().ProjectionPlan()
	if plan == nil {
		t.Fatal("nil projection plan")
	}

	return lo.Map(plan.Queries, func(q metaengine.SerializableQuery, _ int) string { return q.Name })
}

func TestEventService_DomainEvolveLookup_GetPointRead(t *testing.T) {
	t.Parallel()

	eventSvc := newDomainServiceCfg(t, func(domain *system.DomainConfig) {
		domain.Evolutions = []system.EvolutionSpec{
			system.OnEvolution(
				system.Evolve[TaskView]("task").On("task.created", TaskCreated{}),
				"task.completed", TaskCompleted{},
				func(_ TaskCompleted, v *TaskView) { v.Status = "done" },
			).Done(),
		}
		domain.Projections = []system.ProjectionDeclaration{
			system.Lookup[TaskView]("get-task").Done(), // inherits the evolution folds
		}
	})

	appendDomainEvent(t, eventSvc, "task.created", "task-1", 1,
		TaskCreated{ID: "task-1", Title: "Inherit folds", Status: "active", Priority: 1})
	appendDomainEvent(t, eventSvc, "task.completed", "task-1", 2, TaskCompleted{ID: "task-1"})

	err := eventSvc.StartProjections(context.Background())
	if err != nil {
		t.Fatalf("StartProjections: %v", err)
	}

	ctx := context.Background()
	sys := eventSvc.System()

	waitFor(t, "convention and explicit folds applied", func() bool {
		task, getErr := system.Get[TaskView](ctx, sys, "get-task", "task-1")

		return getErr == nil && task.Title == "Inherit folds" && task.Status == "done"
	})

	_, err = system.Get[TaskView](ctx, sys, "get-task", "missing")
	if !errors.Is(err, system.ErrNotFound) {
		t.Errorf("expected ErrNotFound for a missing key, got: %v", err)
	}
}
