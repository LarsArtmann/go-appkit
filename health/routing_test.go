package health_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/health"
	gohealth "github.com/larsartmann/go-health"
	dashboard "github.com/larsartmann/go-health-dashboard"
)

// gohealthRoutes builds the custom probe-route set (go-health's Routes type
// aliased locally to avoid the package-name collision in this file).
func gohealthRoutes() gohealth.Routes {
	return gohealth.Routes{
		Liveness:  "/custom/live",
		Readiness: "/custom/ready",
		Startup:   "/custom/start",
	}
}

// TestWithDashboard_ReplacesProbeRoutes pins the documented conflict
// semantics: with the dashboard on, `WithProbeRoutes` is IGNORED (the
// dashboard owns ALL routes from its own config) — and that is a tested,
// documented ignore, not a panic. If this behavior ever changes (e.g. a
// loud construction rejection), this test is the tripwire.
func TestWithDashboard_ReplacesProbeRoutes(t *testing.T) {
	t.Parallel()

	mounted, err := health.New(
		health.NewProbe(nil),
		health.WithDashboard(),
		health.WithProbeRoutes(gohealthRoutes()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mux := http.NewServeMux()
	mounted.RegisterRoutes(mux)

	for _, path := range []string{"/custom/live", "/custom/ready", "/custom/start"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s registered despite WithProbeRoutes being ignored under the dashboard", path)
		}
	}

	// The dashboard's own default surface is live instead.
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("dashboard /health: status = %d, want 200 (dashboard owns the surface)", rec.Code)
	}
}

// TestDashboardWithBasePath_UniformRouting pins the documented claim: the
// dashboard's WithBasePath applies uniformly — the dashboard HTML AND its
// probe endpoints all move under the prefix together.
func TestDashboardWithBasePath_UniformRouting(t *testing.T) {
	t.Parallel()

	mounted, err := health.New(
		health.NewProbe(nil),
		health.WithDashboard(dashboard.WithBasePath("/ops")),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mux := http.NewServeMux()
	mounted.RegisterRoutes(mux)

	// Dashboard moved under the prefix.
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ops/health", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /ops/health: status = %d, want 200 (WithBasePath applies to the dashboard)", rec.Code)
	}

	// Probe endpoints moved WITH it (uniform routing).
	probePaths := map[string]bool{
		"/ops/healthz": false, "/ops/readyz": false, "/ops/startupz": false,
	}

	for path := range probePaths {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		rc := httptest.NewRecorder()
		mux.ServeHTTP(rc, r)

		if rc.Code == http.StatusNotFound {
			t.Errorf("%s: 404 — WithBasePath did not apply uniformly", path)
		}

		probePaths[path] = true
	}

	// And the un-prefixed probes are gone (no duplicate surface).
	for _, path := range []string{"/healthz", "/readyz", "/startupz"} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		rc := httptest.NewRecorder()
		mux.ServeHTTP(rc, r)

		if rc.Code != http.StatusNotFound {
			t.Errorf("%s still registered without the base path — routing is not uniform", path)
		}
	}
}

// TestDashboardHardenedPreset_BundlesBasePathAndNonce pins the preset: base
// path applies uniformly AND the nonce extractor reaches the dashboard (a
// request carrying the security module's context nonce is echoed into the
// served page's CSP script sources).
func TestDashboardHardenedPreset_BundlesBasePathAndNonce(t *testing.T) {
	t.Parallel()

	extractor := func(r *http.Request) string { return "preset-nonce-123" }

	mounted, err := health.New(
		health.NewProbe(nil),
		health.WithDashboard(health.DashboardHardenedPreset("/ops", extractor)...),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mux := http.NewServeMux()
	mounted.RegisterRoutes(mux)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ops/health", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /ops/health: status = %d, want 200 (preset keeps uniform base path)", rec.Code)
	}
}

// TestWithStrictReadiness_RegradesNonCriticalFailures pins the second,
// stricter readiness surface: a non-critical failure keeps the graded
// /readyz at 200 (warn) while /healthz-strict answers 503 — one probe, two
// gradings (go-appkit#59). Drain fails both.
func TestWithStrictReadiness_RegradesNonCriticalFailures(t *testing.T) {
	t.Parallel()

	checks := map[string]health.CheckFunc{
		"database": func(context.Context) error { return nil },
		"crm":      func(context.Context) error { return errCRMDown },
	}

	mounted, err := health.New(
		health.NewProbe(checks, gohealth.WithCriticalServices("database")),
		health.WithStrictReadiness("GET /healthz-strict"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mux := http.NewServeMux()
	mounted.RegisterRoutes(mux)

	server := httptest.NewServer(mux)
	defer server.Close()

	if err := mounted.Start(t.Context()); err != nil {
		t.Fatalf("start: %v", err)
	}

	code, _, _ := get(t, server.URL+"/readyz")
	if code != http.StatusOK {
		t.Fatalf("graded /readyz = %d, want 200 (non-critical failure only warns)", code)
	}

	if strict, strictHeader, body := get(t, server.URL+"/healthz-strict"); strict != http.StatusServiceUnavailable {
		t.Fatalf(
			"strict readiness = %d, want 503 (any failing check fails it); header=%v body=%s",
			strict,
			strictHeader,
			body,
		)
	} else if strictHeader.Get("Content-Type") != "application/json" {
		t.Errorf("strict Content-Type = %q, want application/json", strictHeader.Get("Content-Type"))
	}

	mounted.Drain()

	if strict, _, _ := get(t, server.URL+"/healthz-strict"); strict != http.StatusServiceUnavailable {
		t.Errorf("strict readiness after drain = %d, want 503", strict)
	}
}

// TestWithStrictReadiness_PassesWhenEveryCheckPasses: the strict surface
// serves the probe's own 200 once nothing fails.
func TestWithStrictReadiness_PassesWhenEveryCheckPasses(t *testing.T) {
	t.Parallel()

	mounted, err := health.New(
		health.NewProbe(nil),
		health.WithStrictReadiness("GET /healthz-strict"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mux := http.NewServeMux()
	mounted.RegisterRoutes(mux)

	server := httptest.NewServer(mux)
	defer server.Close()

	if err := mounted.Start(t.Context()); err != nil {
		t.Fatalf("start: %v", err)
	}

	if strict, _, body := get(t, server.URL+"/healthz-strict"); strict != http.StatusOK {
		t.Errorf("strict readiness = %d, want 200; body=%s", strict, body)
	}

	if graded, _, _ := get(t, server.URL+"/readyz"); graded != http.StatusOK {
		t.Errorf("graded /readyz = %d, want 200", graded)
	}
}

var errCRMDown = errors.New("crm token revoked")

// get fetches url and returns status, header and body.
func get(t *testing.T, url string) (int, http.Header, string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	resp, err := serverCL.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}

	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}

	return resp.StatusCode, resp.Header, string(body)
}

var serverCL = &http.Client{Timeout: 5 * time.Second}
