package flightrecorder_test

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appkitfr "github.com/larsartmann/go-appkit/flightrecorder"
	"github.com/larsartmann/go-appkit/testkit"
	fr "github.com/larsartmann/go-flightrecorder"
)

// --- Handler tests ---

func TestSnapshotHandler_Success(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	handler := appkitfr.SnapshotHandler(rec)

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/debug/snapshot", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	assertTraceWritten(t, tracePath)

	var resp struct {
		Status string `json:"status"`
	}

	err := json.UnmarshalRead(rr.Body, &resp)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "snapshot captured" {
		t.Fatalf("expected status 'snapshot captured', got %q", resp.Status)
	}
}

func TestSnapshotHandler_WorksWithJsonContentType(t *testing.T) {
	rec, _ := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	handler := appkitfr.SnapshotHandler(rec)

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/debug/snapshot", nil)
	handler.ServeHTTP(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", ct)
	}
}

// TestSnapshotHandler_DownloadMode pins the F2 fix: `?download=1` streams
// the trace itself as an octet-stream attachment (buffer-before-write, so
// failures keep the JSON error contract), honoring a custom filename.
func TestSnapshotHandler_DownloadMode(t *testing.T) {
	rec, _ := newStartedRecorder(t)

	handler := appkitfr.SnapshotHandler(rec, appkitfr.WithSnapshotFilename("custom.trace"))

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/debug/snapshot?download=1", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	if ct := rr.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("expected Content-Type application/octet-stream, got %q", ct)
	}

	if cd := rr.Header().Get("Content-Disposition"); !strings.Contains(cd, "custom.trace") {
		t.Fatalf("expected Content-Disposition to honor custom filename, got %q", cd)
	}

	if cl := rr.Header().Get("Content-Length"); cl == "" || cl == "0" {
		t.Fatalf("expected non-zero Content-Length, got %q", cl)
	}

	if rr.Body.Len() == 0 {
		t.Fatal("expected non-empty download body")
	}
}

func TestSnapshotHandler_DownloadMode_DefaultFilename(t *testing.T) {
	rec, _ := newStartedRecorder(t)

	handler := appkitfr.SnapshotHandler(rec)

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/debug/snapshot?download=1", nil)
	handler.ServeHTTP(rr, req)

	if cd := rr.Header().Get("Content-Disposition"); !strings.Contains(cd, "trace.trace") {
		t.Fatalf("expected default filename trace.trace, got %q", cd)
	}
}

func TestSnapshotHandler_DownloadMode_DisabledIsJSON503(t *testing.T) {
	rec := mustRecorder(t)

	handler := appkitfr.SnapshotHandler(rec)

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/debug/snapshot?download=1", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for disabled recorder, got %d", rr.Code)
	}

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected JSON error contract, got %q", ct)
	}
}

func TestSnapshotHandler_ResetBeforeSnapshot(t *testing.T) {
	rec, buf := newBufferRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	// First, consume the once-latch via a direct Snapshot
	// (simulating middleware already captured)
	err := rec.Snapshot(t.Context())
	if err != nil {
		t.Fatalf("first snapshot error: %v", err)
	}

	firstSize := buf.Len()
	if firstSize == 0 {
		t.Fatal("expected first snapshot to write trace data, got 0 bytes")
	}

	// Now use the handler — it should Reset first, then capture again
	handler := appkitfr.SnapshotHandler(rec)

	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/debug/snapshot", nil)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	// The handler's Reset should allow a second capture
	secondSize := buf.Len()
	if secondSize <= firstSize {
		t.Fatalf("expected second capture to grow buffer: first=%d, second=%d", firstSize, secondSize)
	}
}

// --- Mount tests ---

func TestMount_RegistersHandler(t *testing.T) {
	rec, tracePath := newStartedRecorder(t)

	mux := http.NewServeMux()
	appkitfr.Mount(mux, "POST /debug/snapshot", rec)

	ts := httptest.NewServer(mux)
	defer ts.Close()

	resp := httpPostJSON(t, ts.URL+"/debug/snapshot")
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body error: %v", err)
	}

	var result struct {
		Status string `json:"status"`
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if result.Status != "snapshot captured" {
		t.Fatalf("expected 'snapshot captured', got %q", result.Status)
	}

	assertTraceWritten(t, tracePath)
}

// --- Integration: middleware + handler together ---

func TestMiddleware_ThenHandler_ManualSnapshotAfterAutoCapture(t *testing.T) {
	cw := &countingWriter{}

	rec, err := fr.New(fr.WithWriter(cw))
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	cleanup := startRecorder(t, rec)
	defer cleanup()

	mw := appkitfr.Middleware(rec, fr.OnError())

	mux := http.NewServeMux()

	// Register an endpoint that returns 500, wrapped with the middleware
	mux.Handle("GET /api/fail", mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})))

	// Register manual snapshot endpoint
	appkitfr.Mount(mux, "POST /debug/snapshot", rec)

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Trigger automatic capture via middleware
	resp1 := testkit.HTTPGetURL(t, ts.URL+"/api/fail")

	_, _ = io.Copy(io.Discard, resp1.Body)
	_ = resp1.Body.Close()

	// The async capture must land BEFORE the manual snapshot: the handler
	// resets the once-latch, and if the latch still carries the middleware's
	// arm the manual write is silently skipped.
	waitForBytes(t, cw, 1)

	firstSize := cw.totalBytes()

	// Now manually snapshot — handler resets the latch, should capture again
	resp2 := httpPostJSON(t, ts.URL+"/debug/snapshot")
	_, _ = io.Copy(io.Discard, resp2.Body)
	defer func() { _ = resp2.Body.Close() }()

	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp2.StatusCode)
	}

	if secondSize := cw.totalBytes(); secondSize <= firstSize {
		t.Fatalf("expected manual capture to grow writer: first=%d, second=%d", firstSize, secondSize)
	}
}
