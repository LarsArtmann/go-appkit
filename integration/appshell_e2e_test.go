// appshell × core composition E2E through PUBLISHED tags (appshell v0.1.0 on
// core v0.14.0): a shell mounted straight on a core *appkit.Service through
// Shell.Mount(svc) answers through the service's full default middleware chain.
// It is the integration leg of design note
// docs/planning/2026-12-03_ui-composition-shell-design-note.md, section 11.6
// row p. Pinned in one service: the document carries the frame, the sidebar
// link and Server-Timing; a partial carries the content alone; a locked page
// shows the lock view and the banner; a member gets the page; a locked partial gets no banner.

package integration_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	appkit "github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/appshell/appshelltest"
	"github.com/larsartmann/go-appkit/testkit"
)

// The request headers and the body markers the assertions below are written
// in. Both lock markers come from the Config hooks the test installs, so the
// lock verdicts never depend on library copy.
const (
	// htmxPartialHeader is the header the shell's default partial detector
	// reads (wire.HeaderHXRequest, through wire.IsHTMX): any non-empty value
	// marks an htmx request.
	htmxPartialHeader = "Hx-Request"
	htmxPartialValue  = "true"
	memberHeader      = "X-Member"
	memberValue       = "1"

	homeBody       = "<p>shell home</p>"
	reportsBody    = "<p>reports body</p>"
	reportsHref    = `href="/reports"`
	lockViewMark   = "lock-view-marker"
	lockBannerMark = "lock-banner-marker"
)

// appshellGet GETs url with the given request headers (none when headers is
// nil) through a client with a timeout. It reads the whole body before it
// closes it, and returns the status, the response headers and the body.
func appshellGet(t *testing.T, url string, headers map[string]string) (int, http.Header, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("GET %s with headers %v: %v", url, headers, err)
	}

	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("GET %s with headers %v: read body: %v", url, headers, err)
	}

	return resp.StatusCode, resp.Header, string(body)
}

// appshellRequireAnswer fails the test unless status is 200 and body carries
// every marker in want and none in refuse. label names the request, so each
// failure says what was asked for and what came back.
func appshellRequireAnswer(t *testing.T, label string, status int, body string, want, refuse []string) {
	t.Helper()

	if status != http.StatusOK {
		t.Errorf("%s: status = %d, want 200; received body:\n%s", label, status, body)
	}

	for _, marker := range want {
		if !strings.Contains(body, marker) {
			t.Errorf("%s: body lacks %q; received body:\n%s", label, marker, body)
		}
	}

	for _, marker := range refuse {
		if strings.Contains(body, marker) {
			t.Errorf("%s: body carries %q; received body:\n%s", label, marker, body)
		}
	}
}

// TestAppshellMountsOnCoreServiceThroughPublishedTags builds one service with
// two listed pages, one of them behind a gate, mounts the shell on the service
// before the service starts, and pins the answer each kind of request gets.
func TestAppshellMountsOnCoreServiceThroughPublishedTags(t *testing.T) {
	t.Parallel()

	svc := testkit.NewService(t, appkit.ServiceConfig{
		Addr:       testkit.FreeAddr(t),
		DrainDelay: appkit.NoDrainDelay,
	})

	var router appshell.Router = svc // core's Service.Handle is the Router shape

	builder := appshell.New(appshell.Config{
		Title: "Integration",
		LockView: func(_ appshell.PageMeta, _ *http.Request) templ.Component {
			return templ.Raw(`<p id="lock-view-marker">sign in</p>`)
		},
		LockBanner: func(_ *http.Request) templ.Component {
			return templ.Raw(`<p id="lock-banner-marker">locked</p>`)
		},
	})

	builder.Gate("member", func(r *http.Request) appshell.Access {
		if r.Header.Get(memberHeader) == memberValue {
			return appshell.AccessAllow
		}

		return appshell.AccessLock
	})

	builder.Page(appshell.Page{
		ID:      "home",
		Pattern: "GET /{$}",
		Title:   "Home",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw(homeBody), nil
		},
	})

	builder.Page(appshell.Page{
		ID:       "reports",
		Pattern:  "GET /reports",
		Title:    "Reports",
		Nav:      &appshell.NavEntry{},
		Requires: "member",
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw(reportsBody), nil
		},
	})

	shell, err := builder.Build()
	if err != nil {
		t.Fatalf("builder.Build: %v", err)
	}

	// Mount before the service starts, so the mux is never serving live.
	if err := shell.Mount(router); err != nil {
		t.Fatalf("shell.Mount: %v", err)
	}

	testkit.Serve(t, svc)

	// Capture the base URL now: Service.Addr is nil once shutdown begins.
	base := "http://" + svc.Addr().String()

	// a. Document: the home page inside the frame, through the whole stack.
	status, header, body := appshellGet(t, base+"/", nil)
	appshellRequireAnswer(t, "GET / as a document", status, body,
		[]string{homeBody, "<title", "Home", "Integration", reportsHref},
		[]string{lockBannerMark, lockViewMark})

	if got := header.Get("Server-Timing"); got == "" {
		t.Errorf("GET / as a document: Server-Timing header = %q, want the default stack's stamp", got)
	}

	// b. Partial: the same URL with the htmx header gets the content alone.
	status, _, body = appshellGet(t, base+"/", map[string]string{htmxPartialHeader: htmxPartialValue})
	appshellRequireAnswer(t, "GET / with Hx-Request: true (htmx partial)", status, body,
		[]string{homeBody},
		[]string{"<title", reportsHref, "<script"})

	// c. Locked: a visitor without the member header gets the lock view, the
	// document carries the banner, and the page's Render never runs.
	status, _, body = appshellGet(t, base+"/reports", nil)
	appshellRequireAnswer(t, "GET /reports without X-Member (locked document)", status, body,
		[]string{lockViewMark, lockBannerMark},
		[]string{reportsBody})

	// d. Unlocked: a member gets the page itself and no lock marker.
	status, _, body = appshellGet(t, base+"/reports", map[string]string{memberHeader: memberValue})
	appshellRequireAnswer(t, "GET /reports with X-Member: 1 (member document)", status, body,
		[]string{reportsBody},
		[]string{lockViewMark, lockBannerMark})

	// e. A locked partial gets the lock view, never the banner.
	status, _, body = appshellGet(t, base+"/reports", map[string]string{htmxPartialHeader: htmxPartialValue})
	appshellRequireAnswer(t, "GET /reports with Hx-Request: true and no X-Member (locked partial)", status, body,
		[]string{lockViewMark},
		[]string{lockBannerMark, reportsBody})

	// f. No partial of the shell carries a script element.
	appshelltest.TestPartialsScriptFree(t, shell)
}
