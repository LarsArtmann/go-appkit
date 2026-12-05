package cqrs_test

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/larsartmann/go-appkit/cqrs"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	clprojections "github.com/larsartmann/go-cqrs-lite/commandlifecycle/projections/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// exampleLazyStore delegates to the real event store once the service
// exists, so system.WithCommandLifecycle can be constructed before
// cqrs.NewEventService while still appending lifecycle events to the real
// journal. The DomainConfig.Commands hook binds the delegate during
// construction, before any dispatch can emit.
type exampleLazyStore struct {
	mu     sync.Mutex
	target event.Store
}

func (s *exampleLazyStore) bind(store event.Store) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.target = store
}

func (s *exampleLazyStore) Save(
	ctx context.Context, ref id.StreamRef, events []event.Event, expected event.Version,
) error {
	s.mu.Lock()
	target := s.target
	s.mu.Unlock()

	return target.Save(ctx, ref, events, expected) //nolint:wrapcheck // transparent proxy by design
}

func (s *exampleLazyStore) AppendBatch(
	ctx context.Context, ref id.StreamRef, events []event.Event,
) error {
	s.mu.Lock()
	target := s.target
	s.mu.Unlock()

	return target.AppendBatch(ctx, ref, events) //nolint:wrapcheck // transparent proxy by design
}

func (s *exampleLazyStore) Load(ctx context.Context, ref id.StreamRef) ([]event.Event, error) {
	s.mu.Lock()
	target := s.target
	s.mu.Unlock()

	return target.Load(ctx, ref) //nolint:wrapcheck // transparent proxy by design
}

func (s *exampleLazyStore) LoadFromVersion(
	ctx context.Context, ref id.StreamRef, version event.Version,
) ([]event.Event, error) {
	s.mu.Lock()
	target := s.target
	s.mu.Unlock()

	return target.LoadFromVersion(ctx, ref, version) //nolint:wrapcheck // transparent proxy by design
}

func (s *exampleLazyStore) LoadToVersion(
	ctx context.Context, ref id.StreamRef, maxVersion event.Version,
) ([]event.Event, error) {
	s.mu.Lock()
	target := s.target
	s.mu.Unlock()

	return target.LoadToVersion(ctx, ref, maxVersion) //nolint:wrapcheck // transparent proxy by design
}

func (s *exampleLazyStore) LoadToTimestamp(
	ctx context.Context, ref id.StreamRef, maxTime time.Time,
) ([]event.Event, error) {
	s.mu.Lock()
	target := s.target
	s.mu.Unlock()

	return target.LoadToTimestamp(ctx, ref, maxTime) //nolint:wrapcheck // transparent proxy by design
}

// Mirrors the README "Command lifecycle audit trail" recipe: ADR-0117's
// one-call lifecycle wiring plus the lazy store binding that solves the
// recorder-needs-a-store-before-construction ordering. Reads a lifecycle
// read model through the same typed query surface consumers use.
func ExampleNewEventService_domainCommandLifecycle() {
	store := &exampleLazyStore{}
	cl := system.WithCommandLifecycle(store)

	es, err := cqrs.NewEventService(cqrs.EventConfig{
		Driver: "memory",
		Domain: &system.DomainConfig{
			// Outer emits received/completed/dead-lettered; Attempt emits
			// failed/retried per attempt; retry middleware belongs between them.
			Middleware:  []command.Middleware{cl.OuterMiddleware, cl.AttemptMiddleware},
			Projections: cl.Projections, // prebuilt lifecycle read models
			Commands: func(sys *system.System) {
				store.bind(sys.EventStore())
			},
		},
	})
	if err != nil {
		fmt.Println("construct:", err)

		return
	}

	defer func() { _ = es.Shutdown(context.Background()) }()

	err = es.StartProjections(context.Background())
	if err != nil {
		fmt.Println("start:", err)

		return
	}

	// Read the lifecycle models like any declared query (after commands
	// have flowed and the lifecycle projections caught up):
	counts, err := metaengine.ExecuteTypedByName[
		clprojections.RetryCountQuery, map[string]int64](
		context.Background(), es.System().MetaEngine(), clprojections.RetryCount().Name,
		clprojections.RetryCountQuery{})
	if err != nil {
		fmt.Println("retry counts:", err)

		return
	}

	fmt.Println("commands tracked:", len(counts))

	// Output:
	// commands tracked: 0
}

// Mirrors the README "Streaming read models" recipe: watch a declared
// collection, dispatch a command, and the materialized change streams to
// the EventSource client as a Server-Sent Event. Reconnection replay is
// enabled by watcher.WithReplay and capped by WithSSEReplayLimit.
func ExampleEventService_System() {
	type taskView struct {
		ID       string
		Title    string
		Status   string
		Priority int
	}

	type taskCreated struct {
		ID       string
		Title    string
		Status   string
		Priority int
	}

	type taskState struct{ Count int }

	taskDecider := decider.Decider[taskState]{
		Initial: taskState{},
		Apply: func(state taskState, evt event.Event) (taskState, error) {
			if evt.Type() == "task.created" {
				state.Count++
			}

			return state, nil
		},
	}

	es, err := cqrs.NewEventService(cqrs.EventConfig{
		Driver: "memory",
		Domain: &system.DomainConfig{
			Projections: []system.ProjectionDeclaration{
				system.QuerySet[taskView]("tasks").
					On("task.created", taskCreated{}).
					Done(),
			},
		},
	})
	if err != nil {
		fmt.Println("construct:", err)

		return
	}

	defer func() { _ = es.Shutdown(context.Background()) }()

	err = cqrs.RegisterDecider(es, "Tasks", taskDecider)
	if err != nil {
		fmt.Println("register decider:", err)

		return
	}

	err = cqrs.RegisterCommand[*command.BasicCommand, taskState](es, "task.create",
		func(ctx context.Context, cmd *command.BasicCommand) system.Op[taskState] {
			return system.Execute(ctx, cmd.StreamID(), "Tasks",
				func(_ taskState, ver event.Version) ([]event.Event, error) {
					evt, evtErr := event.New("task.created", cmd.StreamID(), "Tasks", ver+1,
						taskCreated{ID: "task-1", Title: "Stream tasks", Status: "active", Priority: 1})
					if evtErr != nil {
						return nil, evtErr //nolint:wrapcheck // example boundary
					}

					return []event.Event{evt}, nil
				})
		})
	if err != nil {
		fmt.Println("register command:", err)

		return
	}

	err = es.StartProjections(context.Background())
	if err != nil {
		fmt.Println("start:", err)

		return
	}

	watcher := metaengine.NewWatcher[taskView](es.System().MetaEngine(), "tasks")

	defer watcher.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /events/tasks", func(w http.ResponseWriter, r *http.Request) {
		_ = metaengine.ServeSSE(w, r, watcher, // stream ends with the request
			metaengine.WithSSEHeartbeat(30*time.Second))
	})

	server := httptest.NewServer(mux)

	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/events/tasks", nil)
	if err != nil {
		fmt.Println("request:", err)

		return
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		fmt.Println("connect:", err)

		return
	}

	defer func() { _ = resp.Body.Close() }()

	cmd, err := command.New("task.create", id.NewStreamID())
	if err != nil {
		fmt.Println("command:", err)

		return
	}

	err = es.Dispatch(context.Background(), cmd)
	if err != nil {
		fmt.Println("dispatch:", err)

		return
	}

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		if data, ok := strings.CutPrefix(scanner.Text(), "data:"); ok {
			fmt.Println(strings.TrimSpace(data))

			break
		}
	}

	// Output:
	// {"ID":"task-1","Title":"Stream tasks","Status":"active","Priority":1}
}
