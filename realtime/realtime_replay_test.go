package realtime_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-sse"
	"github.com/larsartmann/go-sse/ssetest"
	"github.com/samber/lo"
)

// blockingStore delays EventsAfter until released, simulating a slow store
// read during which live events race the replay snapshot.
type blockingStore struct {
	inner   sse.EventStore
	release chan struct{}
}

func (s *blockingStore) EventsAfter(lastID sse.EventID) ([]sse.Event, error) {
	<-s.release

	return s.inner.EventsAfter(lastID) //nolint:wrapcheck // store pass-through
}

// TestHandler_SubscribeBeforeReplay_ClosesGap proves the handler subscribes
// before reading the replay store: an event broadcast while the store read is
// blocked (and therefore NOT in the replay snapshot) still reaches the client
// after the replayed events. The old replay-then-subscribe order lost it.
// connectReplayClient starts a realtime hub over a blockingStore preloaded
// with three replay events, mounts it, and connects an SSE client resuming
// from Last-Event-ID 1. The returned release channel unblocks the store
// read; broadcasts issued before release are buffered, not lost.
func connectReplayClient(t *testing.T) (*realtime.Hub, *http.Response, chan struct{}) {
	t.Helper()

	store := &blockingStore{
		inner: &memStore{events: []sse.Event{
			{Event: "old", Data: "1", ID: mustParseID("1")},
			{Event: "old", Data: "2", ID: mustParseID("2")},
			{Event: "old", Data: "3", ID: mustParseID("3")},
		}},
		release: make(chan struct{}),
	}

	hub := realtime.NewHub(realtime.WithStore(store))
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub, realtime.WithHeartbeat(0))

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	req, err := http.NewRequestWithContext(
		context.Background(), http.MethodGet, server.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Last-Event-ID", "1")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	t.Cleanup(func() { _ = resp.Body.Close() }) // respdrain:ignore SSE stream — Close IS the disconnect

	return hub, resp, store.release
}

func TestHandler_SubscribeBeforeReplay_ClosesGap(t *testing.T) {
	t.Parallel()

	hub, resp, release := connectReplayClient(t) //nolint:bodyclose // resp closed via t.Cleanup in the helper

	// The handler subscribes before reading the store: once the subscriber
	// count is 1 while the store read is still blocked, any broadcast is
	// buffered by the channel, not lost.
	waitForSubscriber(t, hub, 1)

	hub.Broadcast(sse.Event{Event: "live", Data: "gap", ID: mustParseID("5")})

	close(release)

	events := ssetest.MustReadNEvents(t, resp.Body, 3)
	if events[0].Data() != "2" {
		t.Fatalf("first replayed event should be data: 2, got:\n%s", events[0].Data())
	}

	if events[1].Data() != "3" {
		t.Fatalf("second replayed event should be data: 3, got:\n%s", events[1].Data())
	}

	if events[2].Data() != "gap" {
		t.Fatalf("event broadcast during store read should be forwarded, got:\n%s", events[2].Data())
	}
}

// TestHandler_ReplayLiveDedup proves events that are both replayed and
// buffered (appended after subscribe, snapshot-read before) are delivered
// exactly once: the ID sent during replay is skipped in the live loop.
func TestHandler_ReplayLiveDedup(t *testing.T) {
	t.Parallel()

	hub, resp, release := connectReplayClient(t) //nolint:bodyclose // resp closed via t.Cleanup in the helper

	waitForSubscriber(t, hub, 1)

	// ID 2 is in the store (will be replayed) AND broadcast now (buffers in
	// the live channel) — the overlap case. ID 7 is live-only.
	hub.Broadcast(sse.Event{Event: "old", Data: "2", ID: mustParseID("2")})
	hub.Broadcast(sse.Event{Event: "live", Data: "7", ID: mustParseID("7")})

	close(release)

	events := ssetest.MustReadNEvents(t, resp.Body, 3)

	ids := lo.Map(events, func(evt ssetest.Event, _ int) string { return evt.ID })

	joined := strings.Join(ids, " ")
	if got := strings.Count(joined, "2"); got != 1 {
		t.Fatalf("replayed+buffered event should be delivered exactly once, got %d:\n%s", got, joined)
	}

	for _, want := range []string{"2", "3", "7"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %s among delivered events:\n%s", want, joined)
		}
	}
}

// --- Reverse-proxy and failure-path behavior (2026-09-16) ---

// failingStore is an sse.EventStore whose read always fails, simulating a
// dead replay backend (database offline, journal unavailable).
type failingStore struct{}

func (failingStore) EventsAfter(sse.EventID) ([]sse.Event, error) {
	return nil, errors.New("store offline")
}

func TestHandler_AccelBufferingHeader(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	resp, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}

	t.Cleanup(func() { _ = resp.Body.Close() }) // respdrain:ignore SSE stream — Close IS the disconnect

	if got := resp.Header.Get("X-Accel-Buffering"); got != "no" {
		t.Errorf("X-Accel-Buffering = %q, want %q (nginx buffers SSE without it)", got, "no")
	}
}

func TestHandler_StoreFailure_SendsErrorEventBeforeAbort(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub(realtime.WithStore(failingStore{}))
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/events", nil)
	if err != nil {
		t.Fatalf("build GET: %v", err)
	}

	req.Header.Set("Last-Event-ID", "01J000000000000000000000001")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET with Last-Event-ID: %v", err)
	}

	t.Cleanup(func() { _ = resp.Body.Close() })

	body, err := io.ReadAll(resp.Body)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("read body: %v", err)
	}

	// The failure must be OBSERVABLE: a named error event carrying the
	// reconnect-backoff hint, not a silent connection drop (which a browser
	// cannot distinguish from a network blip and answers with an immediate
	// reconnect against the same dead store — a reconnect storm).
	if !strings.Contains(string(body), "event: error") {
		t.Errorf("expected `event: error` frame before abort, got:\n%s", body)
	}

	if !strings.Contains(string(body), "retry: 30000") {
		t.Errorf("expected `retry: 30000` backoff hint on the error event, got:\n%s", body)
	}
}
