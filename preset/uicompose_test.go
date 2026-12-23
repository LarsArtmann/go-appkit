package preset

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/appshell/appshelltest"
	"github.com/larsartmann/go-appkit/health"
	gohealth "github.com/larsartmann/go-health"
)

func TestUIContributors_Together(t *testing.T) {
	register := func(svc *appkit.Service) {
		err := svc.HandleFunc(uiContribThingsPattern, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}, uiContribThingsSummary)
		if err != nil {
			t.Fatalf("register %s: %v", uiContribThingsPattern, err)
		}
	}

	ts := uiBoot(t, func(c *Config) {
		c.UI = &UIConfig{Enabled: true, Contributors: []appshell.Contributor{uiContribApp()}}
		c.Endpoints = uiContribEndpoints()
		c.Version = uiContribVersion
	}, register)

	status, body := uiContribGet(t, ts.FullChainURL+"/billing")
	if status != http.StatusOK {
		t.Fatalf("GET /billing = %d, want 200", status)
	}

	t.Run("the consumer's rows come first", func(t *testing.T) {
		uiContribAssertOrder(t, body,
			`href="/billing"`,
			"<span>"+uiContribSectionLabel+"</span>",
			`href="/reports"`,
			uiContribOperationsSummary,
			`href="`+statusHref+`"`,
			`href="`+uiContribRoutesPath+`"`,
		)
	})

	t.Run("appkit's rows sit in the Operations section", func(t *testing.T) {
		operations := uiContribOperationsGroup(t, body)

		for _, want := range []string{`href="` + statusHref + `"`, `href="` + uiContribRoutesPath + `"`} {
			if !strings.Contains(operations, want) {
				t.Errorf("the Operations section does not hold %q; section: %s", want, operations)
			}
		}

		for _, stray := range []string{`href="/billing"`, `href="/reports"`} {
			if strings.Contains(operations, stray) {
				t.Errorf("the Operations section also holds the consumer's row %q; section: %s", stray, operations)
			}
		}
	})

	t.Run("every contribution serves", func(t *testing.T) {
		if !strings.Contains(body, ">"+uiContribVersion+"</span>") || !strings.Contains(body, versionPillTitle) {
			t.Errorf("the consumer's page does not carry the version pill; body: %s", body)
		}

		code, page := uiContribGet(t, ts.FullChainURL+statusHref)
		if code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", statusHref, code)
		}

		uiContribAssertStatusPage(t, page, gohealth.StatusPass, pillPassTone, dashboardLinkText)

		code, page = uiContribGet(t, ts.FullChainURL+uiContribRoutesPath)
		if code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", uiContribRoutesPath, code)
		}

		if !strings.Contains(page, uiContribRow(http.MethodGet, uiContribThingsPattern, uiContribThingsSummary)) {
			t.Errorf("the routes page does not list the consumer's route; body: %s", page)
		}
	})
}

// TestUIContributors_PartialsScriptFree: the shell the leg builds, with every
// appkit contributor and a consumer's pages, passes the appshell README's own
// check: no destination's partial answer carries a script element.
func TestUIContributors_PartialsScriptFree(t *testing.T) {
	svc, mounted := uiContribLegInputs(t)

	cfg := Config{Endpoints: uiContribEndpoints(), Version: uiContribVersion}

	contributors := append(AppkitContributors(&cfg, svc, mounted), uiContribApp())

	shell, _ := uiContribShell(t, contributors...)

	// The helper's destinations are the navigation hrefs: both appkit pages
	// must be among them for the check to cover them.
	for _, id := range []appshell.PageID{statusPageID, routesPageID} {
		if _, err := shell.PageMeta(id); err != nil {
			t.Errorf("the shell holds no %s page: %v", id, err)
		}
	}

	appshelltest.TestPartialsScriptFree(t, shell, uiContribDetailPattern)
}

// TestUIContributors_AppkitContributorsCompose: the contributors the leg
// mounts, by owner: health only with a mounted probe, the routes only with
// Config.Endpoints, the pill only with Config.Version, in that order.
func TestUIContributors_AppkitContributorsCompose(t *testing.T) {
	svc, mounted := uiContribLegInputs(t)

	rows := []struct {
		name    string
		cfg     Config
		mounted bool
		want    []string
	}{
		{name: "nothing configured contributes nothing"},
		{name: "a mounted probe contributes health", mounted: true, want: []string{"health"}},
		{
			name: "Config.Endpoints contributes the routes",
			cfg:  Config{Endpoints: uiContribEndpoints()},
			want: []string{"endpoints"},
		},
		{
			name: "Config.Version contributes the pill",
			cfg:  Config{Version: uiContribVersion},
			want: []string{"version"},
		},
		{
			name:    "NoDashboard keeps the health contributor",
			cfg:     Config{NoDashboard: true},
			mounted: true,
			want:    []string{"health"},
		},
		{
			name:    "all three, in the leg's order",
			cfg:     Config{Endpoints: uiContribEndpoints(), Version: uiContribVersion},
			mounted: true,
			want:    []string{"health", "endpoints", "version"},
		},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			var handle *health.Mounted

			if row.mounted {
				handle = mounted
			}

			contributors := AppkitContributors(&row.cfg, svc, handle)

			got := make([]string, 0, len(contributors))
			for _, contributor := range contributors {
				got = append(got, contributor.Name())
			}

			if !slices.Equal(got, row.want) {
				t.Errorf("contributors = %q, want %q", got, row.want)
			}
		})
	}
}
