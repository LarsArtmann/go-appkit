package flightrecorder_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	appkitfr "github.com/larsartmann/go-appkit/flightrecorder"
	fr "github.com/larsartmann/go-flightrecorder"
)

// --- Middleware trigger tests ---

func TestMiddleware_CapturesOnError(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, fr.OnError())

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}

	waitForTraceFile(t, tracePath)
}

func TestMiddleware_CapturesOnLatency(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, fr.OnLatency(50*time.Millisecond))

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(80 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/slow", nil)
	handler.ServeHTTP(rr, req)

	waitForTraceFile(t, tracePath)
}

func TestMiddleware_DoesNotCaptureOnSuccess(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, fr.OnErrorOrLatency(1*time.Second))

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ok", nil)
	handler.ServeHTTP(rr, req)

	assertTraceNotWritten(t, tracePath)
}

func TestMiddleware_CapturesOnErrorOrLatency_ErrorCase(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, fr.OnErrorOrLatency(1*time.Second))

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rr.Code)
	}

	waitForTraceFile(t, tracePath)
}

func TestMiddleware_CapturesOnErrorOrLatency_LatencyCase(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, fr.OnErrorOrLatency(50*time.Millisecond))

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(80 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/slow", nil)
	handler.ServeHTTP(rr, req)

	waitForTraceFile(t, tracePath)
}

// --- Middleware option tests ---

func TestMiddleware_WithErrorThreshold(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	// With threshold 400, a 404 should count as error
	mw := appkitfr.Middleware(rec, fr.OnError(),
		appkitfr.WithErrorThreshold(400),
	)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/missing", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}

	waitForTraceFile(t, tracePath)
}

func TestMiddleware_WithErrorThreshold_NotTriggeredBelow(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	// Default threshold is 500, so 404 alone should NOT trigger OnError
	mw := appkitfr.Middleware(rec, fr.OnError())

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/missing", nil)
	handler.ServeHTTP(rr, req)

	assertTraceNotWritten(t, tracePath)
}

func TestMiddleware_WithLogger(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	mw := appkitfr.Middleware(rec, fr.OnError(),
		appkitfr.WithLogger(logger),
	)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/data", nil)
	handler.ServeHTTP(rr, req)

	waitForTraceFile(t, tracePath)

	logOutput := buf.String()
	if logOutput == "" {
		t.Fatal("expected log output, got empty string")
	}

	if !bytes.Contains(buf.Bytes(), []byte("flightrecorder: trace capture initiated")) {
		t.Fatalf("expected log to contain capture-initiation message, got: %s", logOutput)
	}
}

func TestMiddleware_WithAutoResetDisabled(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, fr.OnError(),
		appkitfr.WithAutoReset(false),
	)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	// First request should capture
	rr1 := httptest.NewRecorder()
	req1 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr1, req1)

	waitForTraceFile(t, tracePath)

	// Delete the trace file so we can verify second request does NOT write
	err := os.Remove(tracePath)
	if err != nil {
		t.Fatalf("failed to remove trace file: %v", err)
	}

	// Second request should NOT capture (once-latch not reset)
	rr2 := httptest.NewRecorder()
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr2, req2)

	assertTraceNotWritten(t, tracePath)
}

func TestMiddleware_AutoResetDefault_AllowsMultipleCaptures(t *testing.T) {
	dir := t.TempDir()

	rec, err := fr.New(
		fr.WithSnapshotDir(dir),
		fr.WithSnapshotPrefix("trace"),
	)
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	cleanup := startRecorder(t, rec)
	defer cleanup()

	mw := appkitfr.Middleware(rec, fr.OnError())

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	// First request captures to the first timestamped file (dir sinks are
	// not once-latched — every initiated capture writes a new file).
	rr1 := httptest.NewRecorder()
	req1 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr1, req1)

	waitForTraceCount(t, dir, 1)

	// Second request should also capture (autoReset is default true)
	rr2 := httptest.NewRecorder()
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr2, req2)

	waitForTraceCount(t, dir, 2)
}

func TestMiddleware_NilTriggerNeverCaptures(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mw := appkitfr.Middleware(rec, nil)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)
	handler.ServeHTTP(rr, req)

	assertTraceNotWritten(t, tracePath)
}

// TestMiddleware_CaptureIsNonBlocking pins the async-capture contract: the
// request must never pay trace-write latency. A capture whose Write is stuck
// on a gate must not block the response; releasing the gate must land the
// bytes (Stop/Close drain in-flight async captures, but here the goroutine
// finishes on its own once the gate opens).
func TestMiddleware_CaptureIsNonBlocking(t *testing.T) {
	gw := newGatedWriter()

	rec, err := fr.New(fr.WithWriter(gw))
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	recorderMu.Lock()

	err = rec.Start()
	if err != nil {
		recorderMu.Unlock()
		t.Fatalf("rec.Start() error: %v", err)
	}

	t.Cleanup(func() {
		rec.Stop()
		_ = rec.Close()
		recorderMu.Unlock()
	})
	t.Cleanup(gw.unblock) // runs FIRST (LIFO): the drain must not wait on the gate

	mw := appkitfr.Middleware(rec, fr.OnError())

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fail", nil)

	served := make(chan struct{})
	go func() {
		handler.ServeHTTP(rr, req)
		close(served)
	}()

	select {
	case <-served:
	case <-time.After(5 * time.Second):
		gw.unblock()
		t.Fatal("middleware blocked on the capture write; requests must not pay trace-write latency")
	}

	select {
	case <-gw.writeStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("capture never reached the writer")
	}

	if written := gw.bytesWritten(); written != 0 {
		t.Fatalf("blocked capture already wrote %d bytes before release", written)
	}

	gw.unblock()

	select {
	case <-gw.writeDone:
	case <-time.After(5 * time.Second):
		t.Fatal("capture did not finish after release")
	}

	if gw.bytesWritten() == 0 {
		t.Fatal("expected trace bytes after release, got 0")
	}
}
