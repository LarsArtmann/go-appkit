package realtime_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-sse"
)

// memStore is a minimal in-memory sse.EventStore for testing replay.
type memStore struct {
	events []sse.Event
}

func (s *memStore) EventsAfter(lastID sse.EventID) ([]sse.Event, error) {
	var result []sse.Event

	found := lastID.IsZero()

	for _, evt := range s.events {
		if found {
			result = append(result, evt)

			continue
		}

		if evt.ID.Get() == lastID.Get() {
			found = true
		}
	}

	return result, nil
}

func mustParseID(s string) sse.EventID {
	id, err := sse.ParseEventID(s)
	if err != nil {
		panic(err)
	}

	return id
}

// httpGetURL issues a context-aware GET (noctx-compliant test helper).
func httpGetURL(t *testing.T, url string) (*http.Response, error) {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}

	return http.DefaultClient.Do(req) //nolint:wrapcheck // test helper
}

// waitForSubscriber polls SubscriberCount until it reaches want or timeout.
func waitForSubscriber(t *testing.T, hub *realtime.Hub, want int) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		if hub.SubscriberCount() >= want {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatalf("timed out waiting for %d subscribers (got %d)", want, hub.SubscriberCount())
}

// --- Hub tests ---

func TestHub_NewHub_CreatesBroadcaster(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	if hub.Broadcaster == nil {
		t.Fatal("Broadcaster is nil")
	}

	if hub.Store != nil {
		t.Fatal("Store should be nil by default")
	}
}

func TestHub_WithStore(t *testing.T) {
	t.Parallel()

	store := &memStore{}
	hub := realtime.NewHub(realtime.WithStore(store))

	if hub.Store != store {
		t.Fatal("Store not set")
	}
}

func TestHub_Broadcast_DeliversToSubscriber(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	ch := hub.Broadcaster.Subscribe()
	defer hub.Broadcaster.Unsubscribe(ch)

	evt := sse.Event{Event: "test", Data: "hello"}
	hub.Broadcast(evt)

	select {
	case got := <-ch:
		if got.Event != "test" || got.Data != "hello" {
			t.Fatalf("unexpected event: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestHub_BroadcastMany_DeliversBatch(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	ch := hub.Broadcaster.Subscribe()
	defer hub.Broadcaster.Unsubscribe(ch)

	hub.BroadcastMany(
		sse.Event{Event: "a", Data: "1"},
		sse.Event{Event: "b", Data: "2"},
	)

	for i := range 2 {
		select {
		case got := <-ch:
			want := []string{"1", "2"}[i]
			if got.Data != want {
				t.Fatalf("event %d: want data %q, got %q", i, want, got.Data)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for event %d", i)
		}
	}
}

func TestHub_BroadcastPatch(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	ch := hub.Broadcaster.Subscribe()
	defer hub.Broadcaster.Unsubscribe(ch)

	hub.BroadcastPatch(stubPatch{sse.Event{Event: "patch", Data: "<div/>"}})

	select {
	case got := <-ch:
		if got.Event != "patch" || got.Data != "<div/>" {
			t.Fatalf("unexpected event: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for patch event")
	}
}

type stubPatch struct{ evt sse.Event }

func (s stubPatch) Event() sse.Event { return s.evt }

func TestHub_SubscriberCount(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	if got := hub.SubscriberCount(); got != 0 {
		t.Fatalf("initial count: want 0, got %d", got)
	}

	ch := hub.Broadcaster.Subscribe()
	defer hub.Broadcaster.Unsubscribe(ch)

	if got := hub.SubscriberCount(); got != 1 {
		t.Fatalf("after subscribe: want 1, got %d", got)
	}
}

func TestHub_Health_ReturnsSnapshot(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	h := hub.Health()
	if h.Closed {
		t.Fatal("new hub should not be closed")
	}

	if h.SubscriberCount != 0 {
		t.Fatalf("want 0 subscribers, got %d", h.SubscriberCount)
	}

	if h.BufferSize != 64 {
		t.Fatalf("want default buffer 64, got %d", h.BufferSize)
	}
}

func TestHub_WithBufferSize(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub(realtime.WithBufferSize(128))

	h := hub.Health()
	if h.BufferSize != 128 {
		t.Fatalf("want buffer 128, got %d", h.BufferSize)
	}
}

func TestHub_Shutdown_DrainsGracefully(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := hub.Shutdown(ctx)
	if err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	h := hub.Health()
	if !h.Closed {
		t.Fatal("hub should be closed after shutdown")
	}
}

func TestHub_Close_InstantShutdown(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	hub.Close()

	h := hub.Health()
	if !h.Closed {
		t.Fatal("hub should be closed after Close()")
	}
}

func TestHub_OnSubscribe_OnUnsubscribe(t *testing.T) {
	t.Parallel()

	var subCount, unsubCount atomic.Int32

	hub := realtime.NewHub(
		realtime.WithOnSubscribe(func() { subCount.Add(1) }),
		realtime.WithOnUnsubscribe(func() { unsubCount.Add(1) }),
	)

	ch := hub.Broadcaster.Subscribe()
	hub.Broadcaster.Unsubscribe(ch)

	if got := subCount.Load(); got != 1 {
		t.Fatalf("OnSubscribe: want 1, got %d", got)
	}

	if got := unsubCount.Load(); got != 1 {
		t.Fatalf("OnUnsubscribe: want 1, got %d", got)
	}
}
