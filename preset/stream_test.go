package preset_test

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-appkit/testkit"
	dashboard "github.com/larsartmann/go-health-dashboard"
	"github.com/larsartmann/go-sse"
	"github.com/larsartmann/go-sse/ssetest"
)

// TestStreams_OutliveWriteTimeout pins the go-appkit#109 fix: the two SSE
// streams the preset mounts itself, the dashboard's GET /health/sse and the
// realtime GET /events, keep delivering events after Timeouts.WriteTimeout
// has passed, where the connection's write deadline and the timeout
// middleware's context deadline used to cut them. Once the wait is over the
// dashboard subtest reads maxBeforeDeadline events: that is one more than
// the pusher can have sent after the initial patch and before the deadline
// passed (one tick per push interval that fits in the write timeout, plus
// one for a tick the scheduler delayed), so the last of them was written
// after the deadline.
func TestStreams_OutliveWriteTimeout(t *testing.T) {
	const (
		writeTimeout = 200 * time.Millisecond
		pushInterval = 100 * time.Millisecond

		maxBeforeDeadline = 1 + int(writeTimeout/pushInterval) + 1
	)

	t.Run("dashboard sse", func(t *testing.T) {
		cfg := testConfig()
		cfg.Timeouts.WriteTimeout = writeTimeout
		cfg.DashboardOptions = []dashboard.Option{
			dashboard.WithPushMode(dashboard.PushAlways),
			dashboard.WithPushInterval(pushInterval),
		}

		svc, err := preset.New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ts := testkit.Serve(t, svc)

		resp := openStream(t, ts.FullChainURL+"/health/sse")
		defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

		ssetest.MustReadNEvents(t, resp.Body, 1)

		letWriteTimeoutPass(t, writeTimeout)

		requireStreamEvents(t, resp.Body, maxBeforeDeadline, "dashboard stream")
	})

	t.Run("realtime", func(t *testing.T) {
		var hub *realtime.Hub

		cfg := testConfig()
		cfg.Timeouts.WriteTimeout = writeTimeout
		cfg.Realtime = &preset.RealtimeConfig{Enabled: true, Hub: &hub}

		svc, err := preset.New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ts := testkit.Serve(t, svc)

		resp := openStream(t, ts.FullChainURL+"/events")
		defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

		deadline := time.Now().Add(5 * time.Second)
		for hub.SubscriberCount() != 1 {
			if time.Now().After(deadline) {
				t.Fatal("handler never subscribed to the hub")
			}

			time.Sleep(5 * time.Millisecond)
		}

		letWriteTimeoutPass(t, writeTimeout)

		hub.Broadcast(sse.Event{Event: "preset", Data: `{"after":"write-timeout"}`})

		events := requireStreamEvents(t, resp.Body, 1, "realtime stream")

		ssetest.RequireEventType(t, events[0], "preset")
	})
}

// TestWriteTimeout_StillCutsPlainRoutes pins the other half of the
// go-appkit#109 fix: the exemption is stream-only. A plain route still runs
// under the timeout middleware's context deadline, so the service's
// Timeouts.WriteTimeout still ends it. The request goes out through a client
// without a timeout and with a request context bounded at five seconds,
// because the service's deadline is what ends the request; whether the
// client then sees an error or a response is timing-dependent, so only the
// handler's report is asserted.
func TestWriteTimeout_StillCutsPlainRoutes(t *testing.T) {
	const writeTimeout = 200 * time.Millisecond

	cfg := testConfig()
	cfg.Timeouts.WriteTimeout = writeTimeout

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	deadlineSeen := make(chan bool, 1)

	svc.Mux.HandleFunc("GET /plain", func(_ http.ResponseWriter, r *http.Request) {
		_, hasDeadline := r.Context().Deadline()
		deadlineSeen <- hasDeadline

		<-r.Context().Done()
	})

	ts := testkit.Serve(t, svc)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.FullChainURL+"/plain", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	client := &http.Client{}

	resp, _ := client.Do(req)
	if resp != nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	select {
	case hasDeadline := <-deadlineSeen:
		if !hasDeadline {
			t.Fatal("a plain route lost the timeout middleware's deadline: the stream exemption leaked")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("handler never ran")
	}
}

// TestDashboardStream_ConsumerMiddlewareIsComposed pins that the preset's
// dashboard stream exemption is composed with a consumer's
// dashboard.WithMiddleware option instead of replacing it: without the
// token the consumer's middleware still forbids both the dashboard page and
// its SSE route, and with the token the SSE route delivers more events than
// the pusher could have sent before the write timeout passed, as in
// TestStreams_OutliveWriteTimeout.
func TestDashboardStream_ConsumerMiddlewareIsComposed(t *testing.T) {
	const (
		writeTimeout = 200 * time.Millisecond
		pushInterval = 100 * time.Millisecond

		maxBeforeDeadline = 1 + int(writeTimeout/pushInterval) + 1

		token = "preset-test-token"
	)

	cfg := testConfig()
	cfg.Timeouts.WriteTimeout = writeTimeout
	cfg.DashboardOptions = []dashboard.Option{
		dashboard.WithMiddleware(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Token") != token {
					http.Error(w, "forbidden", http.StatusForbidden)

					return
				}

				next.ServeHTTP(w, r)
			})
		}),
		dashboard.WithPushMode(dashboard.PushAlways),
		dashboard.WithPushInterval(pushInterval),
	}

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ts := testkit.Serve(t, svc)

	for _, path := range []string{"/health", "/health/sse"} {
		status := getWithToken(t, ts.FullChainURL+path, "")
		if status != http.StatusForbidden {
			t.Errorf("GET %s without the token = %d, want 403: the consumer's middleware was replaced", path, status)
		}
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.FullChainURL+"/health/sse", nil)
	if err != nil {
		t.Fatalf("build subscribe request: %v", err)
	}

	req.Header.Set("X-Token", token)

	resp := doStream(t, req)
	defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

	ssetest.MustReadNEvents(t, resp.Body, 1)

	letWriteTimeoutPass(t, writeTimeout)

	requireStreamEvents(t, resp.Body, maxBeforeDeadline, "dashboard stream behind the consumer's middleware")
}

// openStream subscribes to the SSE route at url and returns the live
// response; the caller closes the body, which is the disconnect.
func openStream(t *testing.T, url string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build subscribe request: %v", err)
	}

	return doStream(t, req)
}

// doStream sends the subscribe request req and returns the live response;
// the caller closes the body, which is the disconnect.
func doStream(t *testing.T, req *http.Request) *http.Response {
	t.Helper()

	resp, err := (&http.Client{Timeout: httpTimeout}).Do(req)
	if err != nil {
		t.Fatalf("subscribe %s: %v", req.URL, err)
	}

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()

		t.Fatalf("GET %s = %d, want 200 streaming", req.URL, resp.StatusCode)
	}

	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("GET %s Content-Type = %q, want text/event-stream", req.URL, ct)
	}

	return resp
}

// getWithToken GETs url with the X-Token header set to token (an empty
// token sends no header), drains and closes the body, and returns the
// status.
func getWithToken(t *testing.T, url, token string) int {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	if token != "" {
		req.Header.Set("X-Token", token)
	}

	resp, err := (&http.Client{Timeout: httpTimeout}).Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	return resp.StatusCode
}

// requireStreamEvents reads exactly count events from the open stream body
// and fails the test otherwise, naming the stream in the message. It is the
// survival proof: ReadNEvents reports a stream that was cut as the few
// events it delivered and no error, so the count is what fails.
func requireStreamEvents(t *testing.T, body io.Reader, count int, stream string) []ssetest.Event {
	t.Helper()

	events, err := ssetest.ReadNEvents(body, count)
	if err != nil {
		t.Fatalf("%s did not survive the write timeout: %v", stream, err)
	}

	if len(events) != count {
		t.Fatalf("%s did not survive the write timeout: %d of %d events arrived", stream, len(events), count)
	}

	return events
}

// letWriteTimeoutPass waits past the service's write timeout, so the event
// read afterwards proves the stream survived the deadline that used to cut
// it.
func letWriteTimeoutPass(t *testing.T, writeTimeout time.Duration) {
	t.Helper()

	time.Sleep(3 * writeTimeout)
}
