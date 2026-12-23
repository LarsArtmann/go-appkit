package preset

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit"
)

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
