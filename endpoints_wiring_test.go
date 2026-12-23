package appkit_test

import (
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/testkit"
	errorfamily "github.com/larsartmann/go-error-family"
)

func TestEndpoints_BasicAuthEnforced(t *testing.T) {
	t.Parallel()

	svc := newEndpointsService(t, func(cfg *appkit.ServiceConfig) {
		cfg.Endpoints = &appkit.EndpointsConfig{
			BasicAuthUser: endpointsBasicAuthUser,
			BasicAuthPass: endpointsBasicAuthPass,
		}
	})
	server := testkit.Serve(t, svc)

	status, header, _ := getListing(t, server, "/endpoints", nil)

	if status != http.StatusUnauthorized {
		t.Errorf("without credentials: status = %d, want 401", status)
	}

	if want := `Basic realm="endpoints"`; header.Get("WWW-Authenticate") != want {
		t.Errorf("WWW-Authenticate = %q, want %q", header.Get("WWW-Authenticate"), want)
	}

	status, _, body := getListing(t, server, "/endpoints", func(req *http.Request) {
		req.SetBasicAuth(endpointsBasicAuthUser, endpointsBasicAuthPass)
	})

	if status != http.StatusOK {
		t.Fatalf("with credentials: status = %d, want 200; body: %s", status, body)
	}
}

func TestEndpoints_GuardProtectsListing(t *testing.T) {
	t.Parallel()

	// A service with its own auth middleware hands it to the listing; the
	// built-in Basic Auth is not required then.
	svc := newEndpointsService(t, func(cfg *appkit.ServiceConfig) {
		cfg.Endpoints = &appkit.EndpointsConfig{
			Guard: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("X-Admin") != "yes" {
						w.WriteHeader(http.StatusForbidden)

						return
					}

					next.ServeHTTP(w, r)
				})
			},
		}
	})
	server := testkit.Serve(t, svc)

	status, _, _ := getListing(t, server, "/endpoints", nil)

	if status != http.StatusForbidden {
		t.Errorf("without the guard's credential: status = %d, want 403", status)
	}

	status, _, _ = getListing(t, server, "/endpoints", func(req *http.Request) {
		req.Header.Set("X-Admin", "yes")
	})

	if status != http.StatusOK {
		t.Errorf("with the guard's credential: status = %d, want 200", status)
	}
}

func TestEndpoints_CustomPath(t *testing.T) {
	t.Parallel()

	svc := newEndpointsService(t, func(cfg *appkit.ServiceConfig) {
		cfg.Endpoints.Path = "GET /routes"
	})
	server := testkit.Serve(t, svc)

	status, _, body := getListing(t, server, "/routes", nil)

	if status != http.StatusOK {
		t.Fatalf("GET /routes: status = %d, want 200; body: %s", status, body)
	}

	if !slices.Contains(decodeListing(t, body), "GET /routes") {
		t.Error("the listing must list itself at its custom path")
	}

	status, _, _ = getListing(t, server, "/endpoints", nil)

	if status != http.StatusNotFound {
		t.Errorf("GET /endpoints with a custom listing path: status = %d, want 404", status)
	}
}

func TestEndpoints_RejectsUnauthenticatedConstruction(t *testing.T) {
	t.Parallel()

	cfg := appkit.DefaultServiceConfig()
	cfg.Endpoints = &appkit.EndpointsConfig{}

	_, err := appkit.NewService(cfg)
	if err == nil {
		t.Fatal("an unauthenticated listing must be rejected at construction")
	}

	if code := errorfamily.Code(err); code != "appkit.endpoints_config_invalid" {
		t.Errorf("error code = %q, want appkit.endpoints_config_invalid; err: %v", code, err)
	}
}

func TestEndpoints_RejectsInvalidPathAtConstruction(t *testing.T) {
	t.Parallel()

	// Before the registry seam this pattern panicked inside http.ServeMux
	// during NewService; it is a construction error now.
	cfg := appkit.DefaultServiceConfig()
	cfg.Endpoints = &appkit.EndpointsConfig{
		Path:                 "not-a-serve-mux-pattern",
		AllowUnauthenticated: true,
	}

	_, err := appkit.NewService(cfg)
	if err == nil {
		t.Fatal("an invalid listing pattern must be rejected at construction")
	}

	if !strings.Contains(err.Error(), "not-a-serve-mux-pattern") {
		t.Errorf("error must name the rejected pattern; err: %v", err)
	}
}

func TestService_HandleRejectsDuplicateRoute(t *testing.T) {
	t.Parallel()

	svc := testkit.NewService(t, appkit.DefaultServiceConfig())

	err := svc.HandleFunc("GET /health", func(http.ResponseWriter, *http.Request) {},
		"a duplicate of the framework route")
	if err == nil {
		t.Fatal("registering a pattern twice must be rejected")
	}

	if code := errorfamily.Code(err); code != "appkit.route_rejected" {
		t.Errorf("error code = %q, want appkit.route_rejected; err: %v", code, err)
	}

	if !strings.Contains(err.Error(), `"GET /health"`) {
		t.Errorf("error must name the rejected route; err: %v", err)
	}

	// The rejected route left nothing behind: the framework's own row is
	// the only one for that pattern.
	count := 0

	for _, route := range svc.Routes.Routes() {
		if route.Pattern == "GET /health" {
			count++
		}
	}

	if count != 1 {
		t.Errorf("GET /health is recorded %d times, want 1", count)
	}
}

func TestService_HandleRejectsEmptyPattern(t *testing.T) {
	t.Parallel()

	svc := testkit.NewService(t, appkit.DefaultServiceConfig())

	err := svc.HandleFunc("", func(http.ResponseWriter, *http.Request) {}, "")
	if err == nil {
		t.Fatal("an empty pattern must be rejected")
	}

	if code := errorfamily.Code(err); code != "appkit.route_rejected" {
		t.Errorf("error code = %q, want appkit.route_rejected; err: %v", code, err)
	}
}

// rawMuxRegistration matches a direct registration on a ServeMux value
// (mux.Handle, svc.Mux.HandleFunc, ...). The lifecycle module owns exactly one
// place that may talk to the service mux: the registry seam in routes.go.
var rawMuxRegistration = regexp.MustCompile(`\b(?:[A-Za-z_]\w*\.)*(?:m|mux|\w*[mM]ux)\.(?:Handle|HandleFunc)\(`)

// TestCoreModule_RegistersOnlyThroughTheRegistry pins the property the
// listing relies on: no framework route bypasses [appkit.Service.Handle].
func TestCoreModule_RegistersOnlyThroughTheRegistry(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}

		for lineNo, line := range strings.Split(string(source), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue
			}

			if rawMuxRegistration.MatchString(trimmed) {
				t.Errorf(
					"%s:%d registers directly on the mux (%s) — framework routes go through Service.Handle/HandleFunc",
					name,
					lineNo+1,
					trimmed,
				)
			}
		}
	}
}
