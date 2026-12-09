// The core v0.14.0 route-registry leg through a live appkit Service against
// the PUBLISHED tag: `Service.HandleFunc` mounts AND records, the opt-in
// `GET /endpoints` listing answers the registry, and the listing is
// authenticated by default. Wire contract pinned at the composition level:
//
//   - no credentials -> 401 with the Basic challenge
//   - Basic Auth -> 200 JSON listing the consumer route AND the framework
//     routes, and an HTML table for a browser's Accept header
//   - a route registered directly on Service.Mux is served but not listed
//   - an unprotected EndpointsConfig fails NewService with a Rejection
//
// Bodies are drained before close everywhere (the 2026-11-06 house rule).

package integration_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	appkit "github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/testkit"
)

// listingClient times out: a wedged listing must fail the test, not hang it.
var listingClient = &http.Client{Timeout: 10 * time.Second} //nolint:gochecknoglobals // test fixture

const (
	endpointsUser = "ops"
	endpointsPass = "listing-pass"
)

type routeListing struct {
	Endpoints []struct {
		Pattern string `json:"pattern"`
	} `json:"endpoints"`
}

func newEndpointsService(t *testing.T) *testkit.TestServer {
	t.Helper()

	svc, err := appkit.NewService(appkit.ServiceConfig{
		Addr:       testkit.FreeAddr(t),
		DrainDelay: time.Millisecond,
		Endpoints: &appkit.EndpointsConfig{
			BasicAuthUser: endpointsUser,
			BasicAuthPass: endpointsPass,
		},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	err = svc.HandleFunc("GET /orders", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}, "Orders: the consumer's own route")
	if err != nil {
		t.Fatalf("record route: %v", err)
	}

	svc.Mux.HandleFunc("GET /raw", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return testkit.Serve(t, svc)
}

// getListing issues GET /path with the optional request decorator and
// returns the status, the header and the drained body.
func getListing(t *testing.T, server *testkit.TestServer, decorate func(*http.Request)) (int, http.Header, string) {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, server.FullChainURL+"/endpoints", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if decorate != nil {
		decorate(req)
	}

	resp, err := listingClient.Do(req)
	if err != nil {
		t.Fatalf("GET /endpoints: %v", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return resp.StatusCode, resp.Header, string(body)
}

func listingPatterns(t *testing.T, body string) []string {
	t.Helper()

	var listing routeListing
	if err := json.Unmarshal([]byte(strings.TrimSpace(body)), &listing); err != nil {
		t.Fatalf("decode listing: %v; body: %s", err, body)
	}
	patterns := make([]string, 0, len(listing.Endpoints))
	for _, route := range listing.Endpoints {
		patterns = append(patterns, route.Pattern)
	}
	slices.Sort(patterns)

	return patterns
}

func TestEndpoints_ListingRequiresCredentials(t *testing.T) {
	t.Parallel()

	server := newEndpointsService(t)

	status, header, _ := getListing(t, server, nil)

	if status != http.StatusUnauthorized {
		t.Errorf("GET /endpoints without credentials: status = %d, want 401", status)
	}
	if want := `Basic realm="endpoints"`; header.Get("WWW-Authenticate") != want {
		t.Errorf("WWW-Authenticate = %q, want %q", header.Get("WWW-Authenticate"), want)
	}
}

func TestEndpoints_ListingCarriesConsumerAndFrameworkRoutes(t *testing.T) {
	t.Parallel()

	server := newEndpointsService(t)

	status, header, body := getListing(t, server, func(req *http.Request) {
		req.SetBasicAuth(endpointsUser, endpointsPass)
	})

	if status != http.StatusOK {
		t.Fatalf("GET /endpoints with credentials: status = %d, want 200; body: %s", status, body)
	}
	if contentType := header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	patterns := listingPatterns(t, body)
	for _, want := range []string{"GET /orders", "GET /endpoints", "GET /health", "GET /health/live", "GET /health/ready"} {
		if !slices.Contains(patterns, want) {
			t.Errorf("listing lacks %q; listing: %v", want, patterns)
		}
	}
	if slices.Contains(patterns, "GET /raw") {
		t.Errorf("a route registered directly on Service.Mux must not be listed; listing: %v", patterns)
	}
}

// TestEndpoints_MuxOnlyRouteIsServed pins the other half of the contract:
// the unlisted route still answers.
func TestEndpoints_MuxOnlyRouteIsServed(t *testing.T) {
	t.Parallel()

	server := newEndpointsService(t)

	resp := testkit.HTTPGetURL(t, server.FullChainURL+"/raw")
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /raw: status = %d, want 200", resp.StatusCode)
	}
}

func TestEndpoints_ListingNegotiatesHTML(t *testing.T) {
	t.Parallel()

	server := newEndpointsService(t)

	status, header, body := getListing(t, server, func(req *http.Request) {
		req.SetBasicAuth(endpointsUser, endpointsPass)
		req.Header.Set("Accept", "text/html,application/xhtml+xml")
	})

	if status != http.StatusOK {
		t.Fatalf("GET /endpoints (html): status = %d, want 200; body: %s", status, body)
	}
	if contentType := header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", contentType)
	}
	for _, want := range []string{"<table", "GET /orders"} {
		if !strings.Contains(body, want) {
			t.Errorf("HTML listing lacks %q; body: %.400s", want, body)
		}
	}
}

func TestEndpoints_UnprotectedConfigRejectedAtConstruction(t *testing.T) {
	t.Parallel()

	_, err := appkit.NewService(appkit.ServiceConfig{
		Addr:       testkit.FreeAddr(t),
		DrainDelay: time.Millisecond,
		Endpoints:  &appkit.EndpointsConfig{},
	})
	if err == nil {
		t.Fatal("an EndpointsConfig without protection must fail NewService")
	}
	if !strings.Contains(err.Error(), "appkit.endpoints_config_invalid") {
		t.Errorf("error = %v, want code appkit.endpoints_config_invalid", err)
	}
}
