package preset

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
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
// Config: a service that never starts, so its registry holds appkit's routes,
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

	misses := lo.Filter(wants, func(want string, _ int) bool { return !strings.Contains(body, want) })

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
