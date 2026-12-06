package health

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-health"
)

func TestMount_RejectsNilArguments(t *testing.T) {
	t.Parallel()

	_, err := Mount(nil, nil)
	if err == nil {
		t.Error("nil mux must be rejected")
	}

	_, err = Mount(http.NewServeMux(), nil)
	if err == nil {
		t.Error("nil probe must be rejected")
	}

	_, err = New(nil)
	if err == nil {
		t.Error("nil probe must be rejected by New")
	}
}

func TestNew_RegisterRoutesIsThePrimaryAppkitFlow(t *testing.T) {
	t.Parallel()

	mounted, err := New(NewProbe(healthyChecks()))
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	mux := http.NewServeMux()
	mounted.RegisterRoutes(mux)

	server := httptest.NewServer(mux)
	defer server.Close()

	err = mounted.Start(t.Context())
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	code, _, _ := getBody(t, server.URL+"/readyz", nil)
	if code != http.StatusOK {
		t.Errorf("GET /readyz = %d, want 200", code)
	}
}

func TestMount_ProbeOnlyRegistersKubeletRoutes(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()

	mounted, err := Mount(mux, NewProbe(healthyChecks()))
	if err != nil {
		t.Fatalf("mount: %v", err)
	}

	if mounted.Dashboard() != nil {
		t.Error("dashboard must be nil when mounted without WithDashboard")
	}

	server := httptest.NewServer(mux)
	defer server.Close()

	err = mounted.Start(t.Context())
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	for _, route := range []string{"/healthz", "/readyz", "/startupz"} {
		code, _, _ := getBody(t, server.URL+route, nil)
		if code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", route, code)
		}
	}

	code, _, _ := getBody(t, server.URL+"/health", nil)
	if code != http.StatusNotFound {
		t.Errorf("GET /health without dashboard = %d, want 404 (must not collide with appkit's route)", code)
	}

	// The probe carries no build stamp, so the dashboard-less default must
	// not ask go-health for a version endpoint (it panics on that pair since
	// v0.9) — and does not mount one either way.
	code, _, _ = getBody(t, server.URL+"/version", nil)
	if code != http.StatusNotFound {
		t.Errorf("GET /version without dashboard = %d, want 404 (no build-version endpoint by default)", code)
	}

	mounted.Drain()

	code, _, body := getBody(t, server.URL+"/readyz", nil)
	if code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz after drain = %d, want 503", code)
	}

	if !strings.Contains(body, `"shutting_down":true`) {
		t.Errorf("readyz body = %s, want shutting_down flag", body)
	}

	err = mounted.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestMount_ExplicitVersionRouteKeepsGoHealthContract pins both halves of
// the opt-in: a Routes.Version set through WithProbeRoutes is served when the
// probe carries a build stamp, and go-health's boot-time panic survives when
// it does not. The dashboard-less default never sets the route, so only a
// consumer who asked for the endpoint can meet the panic.
func TestMount_ExplicitVersionRouteKeepsGoHealthContract(t *testing.T) {
	t.Parallel()

	versionRoutes := func() health.Routes {
		return health.Routes{Version: "GET /build-info"}
	}

	t.Run("unstamped probe panics at registration", func(t *testing.T) {
		t.Parallel()

		mounted, err := New(NewProbe(nil), WithProbeRoutes(versionRoutes()))
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		defer func() {
			if recover() == nil {
				t.Error("RegisterRoutes must panic on an explicit Version route over an unstamped probe")
			}
		}()

		mounted.RegisterRoutes(http.NewServeMux())
	})

	t.Run("stamped probe serves the stamp", func(t *testing.T) {
		t.Parallel()

		mounted, err := New(
			NewProbe(healthyChecks(), health.WithVersion("v-stamped")),
			WithProbeRoutes(versionRoutes()),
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

		code, _, body := getBody(t, server.URL+"/build-info", nil)
		if code != http.StatusOK {
			t.Errorf("GET /build-info = %d, want 200", code)
		}

		if !strings.Contains(body, "v-stamped") {
			t.Errorf("build-info body = %s, want the build stamp", body)
		}

		if err := mounted.Shutdown(t.Context()); err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	})
}

func TestMount_CustomProbeRoutes(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()

	mounted, err := Mount(mux, NewProbe(healthyChecks()), WithProbeRoutes(health.Routes{
		Liveness:  "/live",
		Readiness: "/ready",
		Startup:   "/boot",
	}))
	if err != nil {
		t.Fatalf("mount: %v", err)
	}

	server := httptest.NewServer(mux)
	defer server.Close()

	err = mounted.Start(t.Context())
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	for _, route := range []string{"/live", "/ready", "/boot"} {
		code, _, _ := getBody(t, server.URL+route, nil)
		if code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", route, code)
		}
	}
}
