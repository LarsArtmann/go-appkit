package preset_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/health"
	"github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
	gohealth "github.com/larsartmann/go-health"
	dashboard "github.com/larsartmann/go-health-dashboard"
)

// TestHealthOptions_ReachEveryReadinessSurface pins that Config.HealthOptions
// reach the probe after the preset's version stamp: a check named in
// gohealth.WithCriticalServices turns its failure into a 503 on /readyz and,
// under NoDashboard where core serves /health/ready itself, on that surface
// too, while without the option the same failure stays warn-only on both.
func TestHealthOptions_ReachEveryReadinessSurface(t *testing.T) {
	tests := []struct {
		name            string
		noDashboard     bool
		critical        bool
		wantReadyz      int
		wantHealthReady int
	}{
		{
			name:            "dashboard, critical service fails: readyz is 503",
			wantReadyz:      http.StatusServiceUnavailable,
			wantHealthReady: http.StatusOK,
		},
		{
			name:            "dashboard, warn-only failure: readyz is 200",
			wantReadyz:      http.StatusOK,
			wantHealthReady: http.StatusOK,
		},
		{
			name:            "no dashboard, critical service fails: every readiness surface is 503",
			noDashboard:     true,
			critical:        true,
			wantReadyz:      http.StatusServiceUnavailable,
			wantHealthReady: http.StatusServiceUnavailable,
		},
		{
			name:            "no dashboard, warn-only failure: every readiness surface is 200",
			noDashboard:     true,
			wantReadyz:      http.StatusOK,
			wantHealthReady: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.NoDashboard = tc.noDashboard
			cfg.HealthChecks = map[string]health.CheckFunc{
				"db": func(context.Context) error {
					return errors.New("db is down")
				},
			}
			if tc.critical {
				cfg.HealthOptions = []gohealth.Option{gohealth.WithCriticalServices("db")}
			}

			svc, err := preset.New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			ts := testkit.Serve(t, svc)

			status, readyzBody := getURL(t, ts.FullChainURL+"/readyz")
			t.Logf("DEBUG readyz body: %s", readyzBody)
			if status != tc.wantReadyz {
				t.Errorf("/readyz = %d, want %d", status, tc.wantReadyz)
			}

			if tc.noDashboard {
				if status, _ := getURL(t, ts.FullChainURL+"/health/ready"); status != tc.wantHealthReady {
					t.Errorf("/health/ready = %d, want %d", status, tc.wantHealthReady)
				}
			}
		})
	}
}

// TestHealthOptions_UnknownCriticalServiceFailsStart pins that a critical
// service name no check runs under lets New succeed but fails Start with an
// error that matches gohealth.ErrUnknownCriticalService.
func TestHealthOptions_UnknownCriticalServiceFailsStart(t *testing.T) {
	cfg := testConfig()
	cfg.HealthChecks = map[string]health.CheckFunc{
		"cache": func(context.Context) error {
			return nil
		},
	}
	cfg.HealthOptions = []gohealth.Option{gohealth.WithCriticalServices("db")}

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, startErr := svc.Start()
	if startErr == nil {
		t.Fatal("Start with unknown critical service: got nil error, want gohealth.ErrUnknownCriticalService")
	}

	if !errors.Is(startErr, gohealth.ErrUnknownCriticalService) {
		t.Fatalf("Start error %q does not match gohealth.ErrUnknownCriticalService: full chain: %#v", startErr, startErr)
	}
}

// TestDashboardOptions_ReachTheDashboard pins that Config.DashboardOptions
// reach the mounted dashboard: the title shows in the /health HTML, the
// embedded Datastar SDK replaces the CDN reference with the same-origin
// route, and that route serves the SDK.
func TestDashboardOptions_ReachTheDashboard(t *testing.T) {
	cfg := testConfig()
	cfg.DashboardOptions = []dashboard.Option{
		dashboard.WithTitle("Ops Deck"),
		dashboard.WithEmbeddedDatastarSDK(),
	}

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ts := testkit.Serve(t, svc)

	status, body := getURL(t, ts.FullChainURL+"/health")
	if status != http.StatusOK {
		t.Errorf("/health = %d, want 200", status)
	}

	if !strings.Contains(body, "Ops Deck") {
		t.Error("/health body does not contain the dashboard title \"Ops Deck\"")
	}

	if !strings.Contains(body, "/health/datastar.js") {
		t.Error("/health body does not reference the same-origin SDK route /health/datastar.js")
	}

	if strings.Contains(body, "cdn.jsdelivr") {
		t.Error("/health body still references the jsdelivr CDN despite the embedded SDK")
	}

	status, body = getURL(t, ts.FullChainURL+"/health/datastar.js")
	if status != http.StatusOK {
		t.Errorf("/health/datastar.js = %d, want 200", status)
	}

	if strings.TrimSpace(body) == "" {
		t.Error("/health/datastar.js served an empty body")
	}
}

// TestDashboardOptions_AreInertWithoutDashboard pins that Config.DashboardOptions
// are inert under NoDashboard: New succeeds and nothing from the options
// appears on the served surfaces.
func TestDashboardOptions_AreInertWithoutDashboard(t *testing.T) {
	cfg := testConfig()
	cfg.NoDashboard = true
	cfg.DashboardOptions = []dashboard.Option{dashboard.WithTitle("Ops Deck")}

	svc, err := preset.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ts := testkit.Serve(t, svc)

	status, body := getURL(t, ts.FullChainURL+"/health")
	if status != http.StatusOK {
		t.Errorf("/health = %d, want 200", status)
	}

	if strings.Contains(body, "Ops Deck") {
		t.Error("/health body contains the dashboard title despite NoDashboard")
	}

	if status, _ := getURL(t, ts.FullChainURL+"/readyz"); status != http.StatusOK {
		t.Errorf("/readyz = %d, want 200", status)
	}
}
