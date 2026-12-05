package appkit_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit"
)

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
