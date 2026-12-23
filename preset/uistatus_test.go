package preset

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/health"
	gohealth "github.com/larsartmann/go-health"
)

// uiContribRow is the markup of one row of the routes table, as
// uicontributors.templ writes it.
func uiContribRow(method, pattern, summary string) string {
	return `<td class="py-1 pe-4 font-mono">` + method + `</td><td class="py-1 pe-4 font-mono">` +
		pattern + `</td><td class="py-1">` + summary + `</td>`
}

func TestUIContributors_HealthThroughNew(t *testing.T) {
	failing := map[string]health.CheckFunc{
		"ui-contrib": func(context.Context) error { return errors.New("planted failure") },
	}

	rows := []struct {
		name        string
		noDashboard bool
		checks      map[string]health.CheckFunc
		verdict     gohealth.Status
		tone        string
		link        string
	}{
		{
			name:    "no check: pass links to the dashboard",
			verdict: gohealth.StatusPass,
			tone:    pillPassTone,
			link:    dashboardLinkText,
		},
		{
			name:        "NoDashboard: pass links to the probe",
			noDashboard: true,
			verdict:     gohealth.StatusPass,
			tone:        pillPassTone,
			link:        probeLinkText,
		},
		{
			name:    "a failing check turns the pill to warn",
			checks:  failing,
			verdict: gohealth.StatusWarn,
			tone:    pillWarnTone,
			link:    dashboardLinkText,
		},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			ts := uiBoot(t, func(c *Config) {
				c.UI = uiTestLeg()
				c.NoDashboard = row.noDashboard
				c.HealthChecks = row.checks
			}, nil)

			status, body := uiContribGet(t, ts.FullChainURL+statusHref)
			if status != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", statusHref, status)
			}

			uiContribAssertStatusPage(t, body, row.verdict, row.tone, row.link)
		})
	}
}

// TestUIContributors_EndpointsAlone: the endpoints contributor alone, over a
// planted route table. The Guard answers for the page, AllowUnauthenticated
// leaves it public, and Basic Auth without a Guard records a link to the
// listing instead of a page, in appkit's precedence: the Guard wins.

func TestUIContributors_VersionPill(t *testing.T) {
	rows := []struct {
		name    string
		version string
		want    bool
	}{
		{name: "Config.Version set", version: uiContribVersion, want: true},
		{name: "Config.Version empty", want: false},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			ts := uiBoot(t, func(c *Config) {
				c.UI = uiTestLeg()
				c.Version = row.version
			}, nil)

			status, body := uiContribGet(t, ts.FullChainURL+uiContribFramePath)
			if status != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", uiContribFramePath, status)
			}

			if got := strings.Contains(body, versionPillTitle); got != row.want {
				t.Errorf("the document holds the version pill = %t, want %t", got, row.want)
			}

			if got := strings.Contains(body, ">"+uiContribVersion+"</span>"); got != row.want {
				t.Errorf("the document holds the version text = %t, want %t", got, row.want)
			}
		})
	}
}

// TestUIContributors_Together: every contributor and a consumer's own rows
// through New. The consumer's rows come first in the navigation, however
// large its section's order, and appkit's rows close it under Operations,
// while the status page, the routes page and the version pill all serve.
