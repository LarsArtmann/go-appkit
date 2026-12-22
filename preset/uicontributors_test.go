package preset

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/appshell/appshelltest"
	"github.com/larsartmann/go-appkit/health"
	gohealth "github.com/larsartmann/go-health"
	"github.com/larsartmann/httputil/endpoints"
	"github.com/samber/lo"
)

// The tests of appkit's own UI contributors (design note section 5): each
// contributor alone on a shell nothing else records on, with the probe's
// verdict and the registry's routes planted, then all together through New.
// Every test is serial: the booted rows go through testkit.Serve, whose
// goroutine check compares a process-wide count.

const (
	// uiContribTimeout bounds the HTTP client of the full-chain probes.
	uiContribTimeout = 15 * time.Second

	// uiContribFramePath is the consumer page of the rows that boot through
	// New with no page of their own.
	uiContribFramePath = "/ui-test/page"

	// uiContribRoutesPath is the path of the routes page.
	uiContribRoutesPath = "/routes"

	// uiContribListingPath is the default path of the route listing: the
	// target of the navigation row under Basic Auth.
	uiContribListingPath = "/endpoints"

	// uiContribCustomListing is a listing pattern with its own path, which
	// the Basic Auth row must link to.
	uiContribCustomListing = "GET /ops/routes-listing"
	uiContribCustomPath    = "/ops/routes-listing"

	// The planted route table: one route with a method, and one that matches
	// every method.
	uiContribPlantedPattern = "GET /planted"
	uiContribPlantedSummary = "Planted route: one method"
	uiContribAnyPattern     = "/planted/any"
	uiContribAnySummary     = "Planted route: every method"

	// uiContribGuardedBody is the answer of the planted denying guard.
	uiContribGuardedBody = "refused by the planted guard"

	// uiContribVersion is the build version the rows stamp.
	uiContribVersion = "ui-contrib-9.9.9"

	// uiContribThings is the consumer route the together rows register.
	uiContribThingsPattern = "GET /things"
	uiContribThingsSummary = "List all things"

	// uiContribSectionID, uiContribSectionLabel and uiContribSectionOrder are
	// the consumer's own navigation section: a large order, and still ahead
	// of appkit's closing section.
	uiContribSectionID    = appshell.SectionID("money")
	uiContribSectionLabel = "Money"
	uiContribSectionOrder = 1 << 30

	// uiContribDetailPattern is the consumer's unlisted detail page.
	uiContribDetailPattern = "/billing/detail"

	// uiContribNoteTail is the second sentence of the status page's note:
	// templ escapes the apostrophe its first sentence carries.
	uiContribNoteTail = "No check runs for this page."

	// uiContribOperationsSummary opens appkit's section in the navigation
	// markup; uiContribGroupClosing closes a section's group.
	uiContribOperationsSummary = "<span>" + appkitSectionLabel + "</span>"
	uiContribGroupClosing      = "</details>"
)

// uiContribConsumer is the consumer's contributor of the together rows: a
// feature package's shape, a section and the pages listed under it, plugged
// into UIConfig.Contributors.
type uiContribConsumer struct {
	section appshell.Section
	pages   []appshell.Page
}

// uiContribEndpointsRow is one row of the endpoints table: the listing's
// config, the answer GET /routes must give, and the href its row carries.
type uiContribEndpointsRow struct {
	name      string
	endpoints *appkit.EndpointsConfig
	want      int
	table     bool
	guarded   bool
	href      string
}

// Name is the owner Build attributes the records to.
func (c uiContribConsumer) Name() string { return "ui-contrib" }

// Mount records the section and the pages on the builder.
func (c uiContribConsumer) Mount(b *appshell.Builder) {
	b.Section(c.section)

	for _, page := range c.pages {
		b.Page(page)
	}
}

// uiContribVerdict is the planted status closure of a health contributor: it
// answers the given roll-up verdict instead of reading a probe's cache.
func uiContribVerdict(verdict gohealth.Status) func() gohealth.Status {
	return func() gohealth.Status { return verdict }
}

// uiContribRoutes is the planted routes closure of an endpoints contributor:
// the registry's snapshot it reads, a fresh one on every call.
func uiContribRoutes() []endpoints.Route {
	return []endpoints.Route{
		{Method: http.MethodGet, Pattern: uiContribPlantedPattern, Summary: uiContribPlantedSummary},
		{Pattern: uiContribAnyPattern, Summary: uiContribAnySummary},
	}
}

// uiContribDeny is a planted listing guard that refuses every request with
// its own answer: the page behind it never renders.
func uiContribDeny(_ http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, uiContribGuardedBody, http.StatusForbidden)
	})
}

// uiContribAdmit is a planted listing guard that lets every request through.
func uiContribAdmit(next http.Handler) http.Handler {
	return next
}

// uiContribEndpoints returns an Endpoints config that leaves the listing
// public: the shape the rows read the routes page under.
func uiContribEndpoints() *appkit.EndpointsConfig {
	return &appkit.EndpointsConfig{AllowUnauthenticated: true}
}

// uiContribApp is the consumer's contributor of the together rows: the
// billing row ungrouped, the reports row in the consumer's own section,
// whose order is large, and one unlisted detail page.
func uiContribApp() uiContribConsumer {
	billing := uiTestPage("billing", "GET /billing")
	billing.Nav = &appshell.NavEntry{}

	reports := uiTestPage("reports", "GET /reports")
	reports.Nav = &appshell.NavEntry{Section: uiContribSectionID, Order: 1}

	return uiContribConsumer{
		section: appshell.Section{ID: uiContribSectionID, Label: uiContribSectionLabel, Order: uiContribSectionOrder},
		pages: []appshell.Page{
			billing,
			reports,
			uiTestPage("billing-detail", "GET "+uiContribDetailPattern),
		},
	}
}

// uiContribLegInputs returns what AppkitContributors reads besides the
// Config: a service that never starts, so its registry holds core's routes,
// and a probe that never starts, which reports pass.
func uiContribLegInputs(t *testing.T) (*appkit.Service, *health.Mounted) {
	t.Helper()

	svc, err := appkit.NewService(appkit.ServiceConfig{Addr: "127.0.0.1:0", DrainDelay: appkit.NoDrainDelay})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	mounted, err := health.New(health.NewProbe(nil))
	if err != nil {
		t.Fatalf("health.New: %v", err)
	}

	return svc, mounted
}

// uiContribShell builds the shell from the contributors alone, on the Config
// the leg builds, mounts it on a fresh mux and returns both: the mux serves
// the shell's pages and nothing else, so a path the shell did not register
// is the mux's own 404.
func uiContribShell(t *testing.T, contributors ...appshell.Contributor) (*appshell.Shell, *http.ServeMux) {
	t.Helper()

	builder := appshell.New(uiShellConfig(&UIConfig{Enabled: true}))
	for _, contributor := range contributors {
		builder.Contribute(contributor)
	}

	shell, err := builder.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	mux := http.NewServeMux()
	if err := shell.Mount(appshell.MuxRouter(mux)); err != nil {
		t.Fatalf("Mount: %v", err)
	}

	return shell, mux
}

// uiContribGet answers one GET through the full chain and returns its status
// and body, read and closed inside the helper, so no response crosses it.
func uiContribGet(t *testing.T, url string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}

	resp, err := (&http.Client{Timeout: uiContribTimeout}).Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}

	return resp.StatusCode, string(body)
}

// uiContribOnlyNavRow reports whether the shell's navigation for a plain
// document request holds exactly one row: the href, labeled as the title,
// under appkit's section.
func uiContribOnlyNavRow(t *testing.T, shell *appshell.Shell, href, title string) bool {
	t.Helper()

	document := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	items := shell.Nav(document)

	return len(items) == 1 && items[0].Href == href && items[0].Label == title &&
		items[0].Section == appkitSectionLabel
}

// uiContribAssertStatusPage fails the test unless body is the status page's
// document for the verdict: the page's pill and the header's pill carry the
// verdict's text and tone, and the page links to the surface the dashboard
// flag names, and to no other.
func uiContribAssertStatusPage(t *testing.T, body string, verdict gohealth.Status, tone, link string) {
	t.Helper()

	text := string(verdict)

	wants := []string{
		statusLeadText,
		uiContribNoteTail,
		tone,
		statusPillTitle,
		">" + text + "</span>",
		">" + text + "</a>",
		`href="` + healthPath + `">` + link + "</a>",
	}

	misses := make([]string, 0, len(wants))

	misses = lo.Filter(wants, func(want string, _ int) bool { return !strings.Contains(body, want) })

	if len(misses) > 0 {
		t.Errorf("the status document lacks %q; body: %s", misses, body)
	}

	strays := []string{pillPassTone, pillWarnTone, pillFailTone, dashboardLinkText, probeLinkText}

	for _, stray := range strays {
		if stray != tone && stray != link && strings.Contains(body, stray) {
			t.Errorf("the status document also holds %q; body: %s", stray, body)
		}
	}
}

// uiContribRow is the markup of one row of the routes table, as
// uicontributors.templ writes it.
func uiContribRow(method, pattern, summary string) string {
	return `<td class="py-1 pe-4 font-mono">` + method + `</td><td class="py-1 pe-4 font-mono">` +
		pattern + `</td><td class="py-1">` + summary + `</td>`
}

// uiContribAssertRouteTable fails the test unless the answer is the routes
// table over the planted routes, under the listing's own cache policy.
func uiContribAssertRouteTable(t *testing.T, page *httptest.ResponseRecorder) {
	t.Helper()

	body := page.Body.String()

	wants := []string{
		`<th scope="col" class="py-1 pe-4 text-left font-medium">Method</th>`,
		uiContribRow(http.MethodGet, uiContribPlantedPattern, uiContribPlantedSummary),
		uiContribRow(anyMethodLabel, uiContribAnyPattern, uiContribAnySummary),
	}

	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("the routes table does not hold %q; body: %s", want, body)
		}
	}

	if got := page.Header().Get("Cache-Control"); got != noStoreCacheControl {
		t.Errorf("Cache-Control = %q, want %q", got, noStoreCacheControl)
	}
}

// uiContribAssertOrder fails the test unless body holds every marker, each
// after the one before it.
func uiContribAssertOrder(t *testing.T, body string, markers ...string) {
	t.Helper()

	offset := 0
	previous := "the start of the document"

	for _, marker := range markers {
		at := strings.Index(body[offset:], marker)
		if at < 0 {
			t.Fatalf("the document does not hold %q after %q; body: %s", marker, previous, body)
		}

		offset += at
		previous = marker
	}
}

// uiContribOperationsGroup returns the navigation markup of appkit's section
// in body: from its summary label to the element that closes the group.
func uiContribOperationsGroup(t *testing.T, body string) string {
	t.Helper()

	_, operations, found := strings.Cut(body, uiContribOperationsSummary)
	if !found {
		t.Fatalf("the navigation lists no %q section; body: %s", appkitSectionLabel, body)
	}

	operations, _, found = strings.Cut(operations, uiContribGroupClosing)
	if !found {
		t.Fatalf("the %q section never closes; body: %s", appkitSectionLabel, body)
	}

	return operations
}

// runUIContribEndpointsRow builds the shell of one endpoints row on the
// contributor alone, then checks the page's answer and its navigation entry.
func runUIContribEndpointsRow(t *testing.T, row uiContribEndpointsRow) {
	t.Helper()

	routes := newEndpointsContributor(row.endpoints, uiContribRoutes, new(appkitSection))

	shell, mux := uiContribShell(t, routes)

	page := uiServe(t, mux, http.MethodGet, uiContribRoutesPath)
	if page.Code != row.want {
		t.Fatalf("GET %s = %d, want %d; body: %s", uiContribRoutesPath, page.Code, row.want, page.Body.String())
	}

	body := page.Body.String()

	if row.guarded {
		if got := strings.TrimSpace(body); got != uiContribGuardedBody {
			t.Errorf("GET %s answers %q, want the guard's %q", uiContribRoutesPath, got, uiContribGuardedBody)
		}
	} else if row.table {
		uiContribAssertRouteTable(t, page)
	} else if strings.Contains(body, uiContribPlantedPattern) {
		t.Errorf("GET %s lists the routes with nothing admitting the request; body: %s", uiContribRoutesPath, body)
	}

	meta, err := shell.PageMeta(routesPageID)
	if err != nil {
		t.Fatalf("PageMeta(%s): %v", routesPageID, err)
	}

	if meta.Href != row.href || meta.Title != routesTitle || meta.Section != appkitSectionID {
		t.Errorf("the routes entry is href %q, title %q, section %q; want %q, %q, %q",
			meta.Href, meta.Title, meta.Section, row.href, routesTitle, appkitSectionID)
	}

	if !uiContribOnlyNavRow(t, shell, row.href, routesTitle) {
		t.Errorf("the navigation does not list the routes row alone at %q", row.href)
	}
}

// TestUIContributors_HealthAlone: the health contributor alone, with the
// probe's verdict planted. The status page carries the verdict as a pill in
// its content and in the header, links to the dashboard when one serves and
// to the probe otherwise, and is listed in appkit's section.
func TestUIContributors_HealthAlone(t *testing.T) {
	rows := []struct {
		name      string
		verdict   gohealth.Status
		dashboard bool
		tone      string
		link      string
	}{
		{
			name:      "dashboard on: pass links to the dashboard",
			verdict:   gohealth.StatusPass,
			dashboard: true,
			tone:      pillPassTone,
			link:      dashboardLinkText,
		},
		{
			name:    "NoDashboard: fail links to the probe",
			verdict: gohealth.StatusFail,
			tone:    pillFailTone,
			link:    probeLinkText,
		},
		{
			name:      "dashboard on: warn",
			verdict:   gohealth.StatusWarn,
			dashboard: true,
			tone:      pillWarnTone,
			link:      dashboardLinkText,
		},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			healthOnly := healthContributor{
				status:    uiContribVerdict(row.verdict),
				dashboard: row.dashboard,
				section:   new(appkitSection),
			}

			shell, mux := uiContribShell(t, healthOnly)

			page := uiServe(t, mux, http.MethodGet, statusHref)
			if page.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", statusHref, page.Code)
			}

			uiContribAssertStatusPage(t, page.Body.String(), row.verdict, row.tone, row.link)

			if !uiContribOnlyNavRow(t, shell, statusHref, statusTitle) {
				t.Errorf("the navigation does not list the status page alone at %q", statusHref)
			}
		})
	}
}

// TestUIContributors_HealthThroughNew: the same page through New, where the
// verdict is the probe's own. A nil check map boots green; NoDashboard moves
// the link to the probe; a failing check turns the pill to warn, since the
// preset names no critical service.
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
// listing instead of a page, in core's precedence: the Guard wins.
func TestUIContributors_EndpointsAlone(t *testing.T) {
	rows := []uiContribEndpointsRow{
		{
			name:      "AllowUnauthenticated: the page lists the routes",
			endpoints: uiContribEndpoints(),
			want:      http.StatusOK,
			table:     true,
			href:      uiContribRoutesPath,
		},
		{
			name:      "a denying Guard answers for the page",
			endpoints: &appkit.EndpointsConfig{Guard: uiContribDeny},
			want:      http.StatusForbidden,
			guarded:   true,
			href:      uiContribRoutesPath,
		},
		{
			name:      "an admitting Guard lets the page render",
			endpoints: &appkit.EndpointsConfig{Guard: uiContribAdmit},
			want:      http.StatusOK,
			table:     true,
			href:      uiContribRoutesPath,
		},
		{
			name: "the Guard wins over Basic Auth: the page, not the link",
			endpoints: &appkit.EndpointsConfig{
				Guard:         uiContribDeny,
				BasicAuthUser: "ops",
				BasicAuthPass: "listing-secret",
			},
			want:    http.StatusForbidden,
			guarded: true,
			href:    uiContribRoutesPath,
		},
		{
			name: "Basic Auth without a Guard: a link, no page",
			endpoints: &appkit.EndpointsConfig{
				BasicAuthUser: "ops",
				BasicAuthPass: "listing-secret",
				Path:          uiContribCustomListing,
			},
			want: http.StatusNotFound,
			href: uiContribCustomPath,
		},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			runUIContribEndpointsRow(t, row)
		})
	}
}

// TestUIContributors_BasicAuthLinkThroughNew: under Basic Auth with no Guard
// the leg registers the link to the listing, never the page. The navigation
// row is in the served document, and GET /routes is the catch-all's 404.
func TestUIContributors_BasicAuthLinkThroughNew(t *testing.T) {
	ts := uiBoot(t, func(c *Config) {
		c.UI = uiTestLeg()
		c.Endpoints = &appkit.EndpointsConfig{BasicAuthUser: "ops", BasicAuthPass: "listing-secret"}
	}, nil)

	status, body := uiContribGet(t, ts.FullChainURL+uiContribFramePath)
	if status != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", uiContribFramePath, status)
	}

	if !strings.Contains(body, `href="`+uiContribListingPath+`"`) || !strings.Contains(body, routesTitle) {
		t.Errorf("the document does not list the routes row pointing at the listing; body: %s", body)
	}

	if strings.Contains(body, `href="`+uiContribRoutesPath+`"`) {
		t.Errorf("the document lists a routes page under Basic Auth; body: %s", body)
	}

	status, body = uiContribGet(t, ts.FullChainURL+uiContribRoutesPath)
	if status != http.StatusNotFound {
		t.Errorf("GET %s = %d, want 404: the leg registered the link, not the page", uiContribRoutesPath, status)
	}

	if strings.Contains(body, routesDescription) {
		t.Errorf("GET %s served the routes page; body: %s", uiContribRoutesPath, body)
	}
}

// TestUIContributors_VersionPill: the version pill is in the document only
// when Config.Version is set, and then carries the version as given.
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
