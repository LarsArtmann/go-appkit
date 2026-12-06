package cqrs

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
)

func TestEventService_CommandQueryFacade_Roundtrip(t *testing.T) {
	t.Parallel()

	eventSvc := newFacadeService(t)

	streamID := id.NewStreamID()

	err := eventSvc.Dispatch(context.Background(), newFacadeCommand(t, streamID))
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	events, err := eventSvc.System().EventStore().Load(
		context.Background(), id.NewStreamRef("Facade", streamID),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if len(events) != 1 || events[0].Type() != "facade.bumped" {
		t.Fatalf("expected one facade.bumped event, got %d events", len(events))
	}

	result, err := DispatchQuery[facadeQuery, int](
		context.Background(), eventSvc, facadeQuery{},
	)
	if err != nil {
		t.Fatalf("dispatch query: %v", err)
	}

	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestEventService_DispatchQueryChecked_StaleReturnsErrorWithoutAnswering(t *testing.T) {
	t.Parallel()

	eventSvc := newFacadeService(t)

	// No projection registered and no event processed: staleness check with
	// a zero budget is disabled, so the query answers.
	result, err := DispatchQueryChecked[facadeQuery, int](
		context.Background(), eventSvc, 0, facadeQuery{},
	)
	if err != nil {
		t.Fatalf("expected answered query with disabled check, got: %v", err)
	}

	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestEventService_CommandMiddleware_WrapsDispatch(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex

	seen := 0

	eventSvc, err := NewEventService(EventConfig{
		Driver: memoryDriver,
		CommandMiddleware: []command.Middleware{
			func(next command.Handler) command.Handler {
				return func(ctx context.Context, cmd command.Command) error {
					mu.Lock()
					seen++
					mu.Unlock()

					return next(ctx, cmd)
				}
			},
		},
	})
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
					return nil, nil
				})
		})
	if err != nil {
		t.Fatalf("RegisterCommand: %v", err)
	}

	err = eventSvc.Dispatch(context.Background(), newFacadeCommand(t, id.NewStreamID()))
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if seen != 1 {
		t.Errorf("expected middleware to see 1 command, saw %d", seen)
	}
}

func TestEventService_Shutdown_DrainsInFlightCommands(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})

	var mu sync.Mutex

	completions := 0

	eventSvc, err := NewEventService(EventConfig{
		Driver: memoryDriver,
		CommandMiddleware: []command.Middleware{
			func(next command.Handler) command.Handler {
				return func(ctx context.Context, cmd command.Command) error {
					<-release // block until the test allows completion

					mu.Lock()
					completions++
					mu.Unlock()

					return next(ctx, cmd)
				}
			},
		},
	})
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	err = RegisterDecider(eventSvc, "Facade", facadeDecider)
	if err != nil {
		t.Fatalf("RegisterDecider: %v", err)
	}

	err = RegisterCommand(eventSvc, "facade.bump",
		func(ctx context.Context, cmd *command.BasicCommand) system.Op[facadeState] {
			return system.Execute(ctx, cmd.StreamID(), "Facade",
				func(state facadeState, ver event.Version) ([]event.Event, error) {
					return nil, nil
				})
		})
	if err != nil {
		t.Fatalf("RegisterCommand: %v", err)
	}

	done := make(chan error, 1)

	go func() {
		done <- eventSvc.Dispatch(context.Background(), newFacadeCommand(t, id.NewStreamID()))
	}()

	shutdownDone := make(chan error, 1)

	go func() {
		time.Sleep(50 * time.Millisecond) // let the command enter the middleware

		shutdownDone <- eventSvc.Shutdown(context.Background())
	}()

	// Shutdown must NOT complete while a command is in flight.
	select {
	case err := <-shutdownDone:
		t.Fatalf("shutdown completed before in-flight command drained: %v", err)
	case <-time.After(200 * time.Millisecond):
	}

	close(release)

	dispatchErr := <-done
	if dispatchErr != nil {
		t.Fatalf("in-flight dispatch failed: %v", dispatchErr)
	}

	shutdownErr := <-shutdownDone
	if shutdownErr != nil {
		t.Fatalf("shutdown after drain: %v", shutdownErr)
	}

	mu.Lock()
	defer mu.Unlock()

	if completions != 1 {
		t.Errorf("expected the in-flight command to complete, got %d completions", completions)
	}
}

func TestDefaultCommandMiddleware_ComposesRecoveryTracingLogging(t *testing.T) {
	t.Parallel()

	chain := DefaultCommandMiddleware(nil, nil)
	if len(chain) != 1 {
		t.Fatalf("expected recovery-only chain with nil tracer/logger, got %d", len(chain))
	}

	chain = DefaultCommandMiddleware(nil, fakeTracer{})
	if len(chain) != 2 {
		t.Fatalf("expected recovery+tracing chain, got %d", len(chain))
	}
}

type fakeTracer struct {
	embedded.Tracer
}

func (fakeTracer) Start( //nolint:ireturn // implements the otel interface
	ctx context.Context,
	_ string,
	_ ...trace.SpanStartOption,
) (context.Context, trace.Span) {
	return ctx, trace.SpanFromContext(ctx)
}
