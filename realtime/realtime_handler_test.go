package realtime_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-sse"
	"github.com/larsartmann/go-sse/ssetest"
)

// --- Handler / Mount tests ---

func TestHandler_ServesEvents(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub, realtime.WithHeartbeat(0))

	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	waitForSubscriber(t, hub, 1)

	hub.Broadcast(sse.Event{Event: "greeting", Data: "hello world"})

	evt := ssetest.MustReadNEvents(t, resp.Body, 1)[0]

	if evt.Type != "greeting" {
		t.Fatalf("missing event type, got %q", evt.Type)
	}

	if evt.Data() != "hello world" {
		t.Fatalf("missing data, got %q", evt.Data())
	}
}

func TestHandler_CORSHeader(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub, realtime.WithHeartbeat(0))

	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}

	defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("CORS: want *, got %q", got)
	}
}

func TestHandler_CustomCORS(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub,
		realtime.WithCORSOrigin("https://app.example.com"),
		realtime.WithHeartbeat(0),
	)

	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}

	defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("CORS: want https://app.example.com, got %q", got)
	}
}

func TestHandler_FanOut_MultipleClients(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub, realtime.WithHeartbeat(0))

	server := httptest.NewServer(mux)
	defer server.Close()

	resp1, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("client 1 connect: %v", err)
	}

	defer func() { _ = resp1.Body.Close() }()

	resp2, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("client 2 connect: %v", err)
	}

	defer func() { _ = resp2.Body.Close() }()

	waitForSubscriber(t, hub, 2)

	hub.Broadcast(sse.Event{Event: "broadcast", Data: "both"})

	evt1 := ssetest.MustReadNEvents(t, resp1.Body, 1)[0]
	evt2 := ssetest.MustReadNEvents(t, resp2.Body, 1)[0]

	if evt1.Data() != "both" {
		t.Fatalf("client 1 missing data:\n%s", evt1.Data())
	}

	if evt2.Data() != "both" {
		t.Fatalf("client 2 missing data:\n%s", evt2.Data())
	}
}

func TestHandler_Filter_OnlyMatchingEvents(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub,
		realtime.WithFilter(func(evt sse.Event) bool {
			return evt.Event == "important"
		}),
		realtime.WithHeartbeat(0),
	)

	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	waitForSubscriber(t, hub, 1)

	hub.Broadcast(sse.Event{Event: "noise", Data: "ignored"})
	hub.Broadcast(sse.Event{Event: "important", Data: "delivered"})

	evt := ssetest.MustReadNEvents(t, resp.Body, 1)[0]

	if evt.Data() == "ignored" {
		t.Fatalf("filtered event leaked through:\n%s", evt.Data())
	}

	if evt.Data() != "delivered" {
		t.Fatalf("matching event missing, got:\n%s", evt.Data())
	}
}

func TestHandler_Replay_OnReconnect(t *testing.T) {
	t.Parallel()

	store := &memStore{
		events: []sse.Event{
			{Event: "old", Data: "1", ID: mustParseID("1")},
			{Event: "old", Data: "2", ID: mustParseID("2")},
			{Event: "old", Data: "3", ID: mustParseID("3")},
		},
	}

	hub := realtime.NewHub(realtime.WithStore(store))
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub, realtime.WithHeartbeat(0))

	server := httptest.NewServer(mux)
	defer server.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Last-Event-ID", "1")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	events := ssetest.MustReadNEvents(t, resp.Body, 2)
	if events[0].Data() != "2" {
		t.Fatalf("first replayed event should be data: 2, got:\n%s", events[0].Data())
	}

	if events[1].Data() != "3" {
		t.Fatalf("second replayed event should be data: 3, got:\n%s", events[1].Data())
	}
}

func TestHandler_NoReplay_WithoutStore(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub, realtime.WithHeartbeat(0))

	server := httptest.NewServer(mux)
	defer server.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Last-Event-ID", "42")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	waitForSubscriber(t, hub, 1)

	hub.Broadcast(sse.Event{Event: "live", Data: "now"})

	evt := ssetest.MustReadNEvents(t, resp.Body, 1)[0]
	if evt.Data() != "now" {
		t.Fatalf("live event should arrive, got:\n%s", evt.Data())
	}
}

func TestHandler_Heartbeat_Sent(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	mux := http.NewServeMux()
	realtime.Mount(mux, "GET /events", hub,
		realtime.WithHeartbeat(50*time.Millisecond),
	)

	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := httpGetURL(t, server.URL+"/events")
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	// Read raw bytes — heartbeat is a comment frame that the parser skips.
	// We read directly to detect it.
	buf := make([]byte, 0, 64)
	var tmp [1]byte

	for {
		n, err := resp.Body.Read(tmp[:])
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if len(buf) >= 2 && buf[len(buf)-1] == '\n' && buf[len(buf)-2] == '\n' {
				break
			}
		}

		if err != nil {
			t.Fatalf("read error before heartbeat: %v", err)
		}
	}

	if got := string(buf); !strings.Contains(got, "heartbeat") {
		t.Fatalf("expected heartbeat frame, got: %q", got)
	}
}

func TestHandler_ReturnsHTTPHandler(t *testing.T) {
	t.Parallel()

	hub := realtime.NewHub()
	h := realtime.Handler(hub, realtime.WithHeartbeat(0))

	if h == nil {
		t.Fatal("Handler returned nil")
	}

	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := httpGetURL(t, server.URL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	if ct := resp.Header.Get("Content-Type"); ct != sse.ContentType {
		t.Fatalf("Content-Type: want %q, got %q", sse.ContentType, ct)
	}
}
