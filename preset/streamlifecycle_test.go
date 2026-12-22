package preset_test

import (
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
	gohealth "github.com/larsartmann/go-health"
	"github.com/larsartmann/go-sse/ssetest"
)

// openDashboardStream subscribes to the dashboard's SSE route and returns
// the live response; the caller closes the body, which is the disconnect.
func openDashboardStream(t *testing.T, url string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build subscribe request: %v", err)
	}

	resp, err := (&http.Client{Timeout: httpTimeout}).Do(req)
	if err != nil {
		t.Fatalf("subscribe %s: %v", url, err)
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()

		t.Fatalf("GET %s = %d, want 200 streaming", url, resp.StatusCode)
	}

	return resp
}

// TestDashboardStream_EndsAtDrain pins the drain-phase half of the
// lifecycle fix (go-appkit#109): a graceful shutdown with an open dashboard
// SSE stream ends that stream during the drain phase, so the shutdown
// returns nil well inside its ShutdownTimeout budget instead of waiting the
// budget out and failing with server.shutdown_failed.
func TestDashboardStream_EndsAtDrain(t *testing.T) {
	cfg := testConfig()
	cfg.Timeouts.ShutdownTimeout = 3 * time.Second

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ts := testkit.Serve(t, svc)

	resp := openDashboardStream(t, ts.FullChainURL+"/health/sse")
	defer func() { _ = resp.Body.Close() }() // respdrain:ignore SSE stream — Close IS the disconnect

	// The initial state patch proves the server-side stream handler runs.
	ssetest.MustReadNEvents(t, resp.Body, 1)

	started := time.Now()

	if err := ts.Shutdown(t.Context()); err != nil {
		t.Fatalf("graceful shutdown with an open dashboard stream: %v", err)
	}

	if _, err := io.ReadAll(resp.Body); err != nil {
		t.Fatalf("read the drained stream to its end: %v", err)
	}

	if elapsed := time.Since(started); elapsed >= cfg.Timeouts.ShutdownTimeout {
		t.Errorf("shutdown took %v: the dashboard stream was not ended at drain", elapsed)
	}
}

// TestProbeLoop_StopsAtShutdown pins the shutdown-hook half of the
// lifecycle fix (go-appkit#109): the health probe's refresh loop stops with
// the service, so the evaluation count settles once a graceful shutdown has
// returned instead of growing for the rest of the process.
func TestProbeLoop_StopsAtShutdown(t *testing.T) {
	var evaluations atomic.Int64

	cfg := testConfig()
	cfg.HealthOptions = []gohealth.Option{
		gohealth.WithRefreshInterval(50 * time.Millisecond),
		gohealth.WithEvaluationHook(func(gohealth.Response) { evaluations.Add(1) }),
	}

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ts := testkit.Serve(t, svc)

	if err := ts.Shutdown(t.Context()); err != nil {
		t.Fatalf("graceful shutdown: %v", err)
	}

	// An evaluation in flight at shutdown may still land; give it a moment.
	time.Sleep(250 * time.Millisecond)

	settled := evaluations.Load()
	time.Sleep(500 * time.Millisecond)

	if got := evaluations.Load(); got != settled {
		t.Errorf("probe kept evaluating after shutdown: %d evaluations at settle, %d half a second later", settled, got)
	}
}
