package appkit_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/testkit"
	errorfamily "github.com/larsartmann/go-error-family"
)

// getURL issues a ctx-aware GET (delegates to testkit; the request uses
// the test's own context).
func getURL(t *testing.T, url string) *http.Response {
	t.Helper()

	return testkit.HTTPGetContext(t, t.Context(), url)
}

func newMetricsService(t *testing.T, mutate func(*appkit.ServiceConfig)) *appkit.Service {
	t.Helper()

	registerHealthOff := false
	cfg := appkit.DefaultServiceConfig()
	cfg.RegisterHealth = &registerHealthOff
	cfg.DrainDelay = appkit.NoDrainDelay
	cfg.Metrics = &appkit.MetricsConfig{
		BasicAuthUser: "metrics",
		BasicAuthPass: "secret",
	}
	cfg.Addr = "127.0.0.1:0"

	if mutate != nil {
		mutate(&cfg)
	}

	svc, err := appkit.NewService(cfg)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	return svc
}

func startTestService(t *testing.T, svc *appkit.Service) string {
	t.Helper()

	errCh, err := svc.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := svc.Shutdown(ctx); err != nil {
			t.Errorf("shutdown: %v", err)
		}

		select {
		case err := <-errCh:
			if err != nil {
				t.Errorf("server error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("server did not stop after shutdown")
		}
	})

	deadline := time.Now().Add(2 * time.Second)
	for !svc.Running() {
		if time.Now().After(deadline) {
			t.Fatal("service did not start within timeout")
		}

		time.Sleep(time.Millisecond)
	}

	return "http://" + svc.Addr().String()
}

func scrapeMetrics(t *testing.T, baseURL string) string {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, baseURL+"/metrics", nil)
	if err != nil {
		t.Fatalf("build scrape request: %v", err)
	}

	req.SetBasicAuth("metrics", "secret")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read exposition: %v", err)
	}

	return string(body)
}

func TestMetrics_UnauthenticatedConstructionRejected(t *testing.T) {
	t.Parallel()

	cfg := appkit.DefaultServiceConfig()
	cfg.Metrics = &appkit.MetricsConfig{}

	_, err := appkit.NewService(cfg)
	if err == nil {
		t.Fatal("unauthenticated metrics must be rejected at construction")
	}
}

// TestMetrics_MalformedPathRejectedAtConstruction: a Metrics.Path that is
// not a valid ServeMux pattern used to panic inside NewService; the route
// registry turns the mux's panic into a Rejection naming the pattern.
func TestMetrics_MalformedPathRejectedAtConstruction(t *testing.T) {
	t.Parallel()

	cfg := appkit.DefaultServiceConfig()
	cfg.Metrics = &appkit.MetricsConfig{
		Path:          "/{x", // starts with '/', so it passes the config check; not a valid ServeMux pattern
		BasicAuthUser: "metrics",
		BasicAuthPass: "secret",
	}

	_, err := appkit.NewService(cfg)
	if err == nil {
		t.Fatal("a malformed metrics path must be rejected at construction")
	}

	if code := errorfamily.Code(err); code != "appkit.route_rejected" {
		t.Errorf("error code = %q, want appkit.route_rejected; err: %v", code, err)
	}
}

func TestMetrics_BasicAuthEnforced(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, nil)
	svc.Mux.HandleFunc("GET /hello", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	baseURL := startTestService(t, svc)

	resp := getURL(t, baseURL+"/metrics")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("no credentials: status = %d, want 401", resp.StatusCode)
	}

	if ch := resp.Header.Get("WWW-Authenticate"); ch == "" {
		t.Error("401 must carry WWW-Authenticate")
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, baseURL+"/metrics", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	req.SetBasicAuth("metrics", "wrong")

	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET with wrong creds: %v", err)
	}

	_, _ = io.Copy(io.Discard, resp2.Body)
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusUnauthorized {
		t.Errorf("wrong credentials: status = %d, want 401", resp2.StatusCode)
	}

	if body := scrapeMetrics(t, baseURL); !strings.Contains(body, "appkit_build_info") {
		t.Errorf("correct credentials: expected exposition, got:\n%s", body)
	}
}

// TestMetrics_ExpositionContract pins the stable metric-name contract and
// the route-pattern label (cardinality-safe: raw paths stay out).
func TestMetrics_ExpositionContract(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, nil)
	svc.Mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	baseURL := startTestService(t, svc)

	resp := getURL(t, baseURL+"/users/42")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer resp.Body.Close()

	body := scrapeMetrics(t, baseURL)

	for _, want := range []string{
		"# TYPE appkit_http_request_duration_seconds histogram",
		"# TYPE appkit_http_responses_total counter",
		"# TYPE appkit_http_requests_in_flight gauge",
		"# TYPE appkit_build_info gauge",
		`appkit_http_responses_total{method="GET",route="GET /users/{id}",status="200"}`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("exposition missing %q", want)
		}
	}

	if strings.Contains(body, "/users/42") {
		t.Error("raw path leaked into labels — cardinality blow-up; want the route pattern only")
	}
}

func TestMetrics_BuildInfoCarriesVersion(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, func(cfg *appkit.ServiceConfig) {
		cfg.Version = "v9.9.9-test"
	})

	baseURL := startTestService(t, svc)

	if body := scrapeMetrics(t, baseURL); !strings.Contains(body, `appkit_build_info{version="v9.9.9-test"} 1`) {
		t.Errorf("build info missing version label")
	}
}

func TestMetrics_UnmatchedPathBounded(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, nil)
	baseURL := startTestService(t, svc)

	resp := getURL(t, baseURL+"/no/such/path")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer resp.Body.Close()

	if body := scrapeMetrics(t, baseURL); !strings.Contains(body, `route="unmatched"`) {
		t.Error("unmatched requests must fall back to the bounded 'unmatched' label")
	}
}

// TestMetrics_SSEStillFlushes guards the statusRecorder passthrough: an SSE
// stream behind the metrics middleware must still flush (headers before the
// first event).
func TestMetrics_SSEStillFlushes(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, nil)
	svc.Mux.HandleFunc("GET /stream", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	})

	baseURL := startTestService(t, svc)

	resp := getURL(t, baseURL+"/stream")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("SSE through metrics middleware: status = %d, want 200", resp.StatusCode)
	}
}

// TestMetrics_VersionEndpoint pins the F5 battery: Version → /version.
func TestMetrics_VersionEndpoint(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, func(cfg *appkit.ServiceConfig) {
		cfg.Version = "v1.2.3"
		cfg.Metrics.AllowUnauthenticated = true
		cfg.Metrics.BasicAuthUser = ""
		cfg.Metrics.BasicAuthPass = ""
	})

	baseURL := startTestService(t, svc)

	resp := getURL(t, baseURL+"/version")

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read /version: %v", err)
	}

	if !strings.Contains(string(body), `"version":"v1.2.3"`) {
		t.Errorf("/version = %q, want the configured version", string(body))
	}
}

// TestMetrics_AggregatesOnly pins the privacy posture: the stable series
// names stay, the method/route labels go, and the status folds into a
// class — nothing in the exposition names a route (go-appkit#60).
func TestMetrics_AggregatesOnly(t *testing.T) {
	t.Parallel()

	svc := newMetricsService(t, func(cfg *appkit.ServiceConfig) {
		cfg.Metrics.AggregatesOnly = true
	})
	svc.Mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	svc.Mux.HandleFunc("POST /tokens", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	baseURL := startTestService(t, svc)

	for _, path := range []string{"/users/42", "/tokens"} {
		resp := getURL(t, baseURL+path)
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	body := scrapeMetrics(t, baseURL)

	for _, want := range []string{
		`appkit_http_responses_total{status_class="2xx"} 1`,
		`appkit_http_request_duration_seconds_bucket{status_class="2xx",le="+Inf"} 1`,
		`appkit_http_request_duration_seconds_count{status_class="2xx"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("aggregates exposition missing %q", want)
		}
	}

	// Two classes (the 200 and the 405 of the GET against the POST route),
	// each rendered as one responses_total line and one histogram.
	for _, want := range []string{`appkit_http_responses_total{status_class="4xx"} 1`, `appkit_http_request_duration_seconds_count{status_class="4xx"} 1`} {
		if !strings.Contains(body, want) {
			t.Errorf("aggregates exposition missing %q", want)
		}
	}

	if strings.Count(body, "appkit_http_responses_total{") != 2 ||
		strings.Count(body, "appkit_http_request_duration_seconds_count{") != 2 {
		t.Errorf("want exactly one series per status class, got:\n%s", body)
	}

	for _, leak := range []string{`method=`, `route=`, "/users/", "/tokens", "status=\""} {
		if strings.Contains(body, leak) {
			t.Errorf("aggregates exposition leaks %q", leak)
		}
	}
}
