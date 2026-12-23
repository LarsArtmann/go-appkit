package preset

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/testkit"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
)

// The UI leg's unit tests (design note section 5): the Rejections New answers
// with, the order of the guard chain, and the two request-path promises of
// that chain — the policy follows the security profile, and a page span keeps
// its pattern. Every test is serial: some rows read the process environment.

// uiTestContributor records one page on the builder under a fixed owner, the
// way a consumer's feature package plugs into UIConfig.Contributors.
type uiTestContributor struct {
	owner string
	page  appshell.Page
}

// uiResponse is one answered request through the full chain.
type uiResponse struct {
	status  int
	header  http.Header
	cookies []*http.Cookie
}

func (c uiTestContributor) Name() string { return c.owner }

func (c uiTestContributor) Mount(b *appshell.Builder) { b.Page(c.page) }

// hasPolicy reports whether the answer carries a Content-Security-Policy header.
func (r uiResponse) hasPolicy() bool {
	return r.header.Get("Content-Security-Policy") != ""
}

// hasCSRFCookie reports whether the answer set the CSRF cookie.
func (r uiResponse) hasCSRFCookie() bool { return uiSetCSRF(r.cookies) }

// uiSetCSRF reports whether the cookies hold the CSRF cookie.
func uiSetCSRF(cookies []*http.Cookie) bool {
	return slices.ContainsFunc(cookies, func(c *http.Cookie) bool {
		return c.Name == httputil.DefaultCSRFCookieName
	})
}

// uiTestPage returns one public detail page: it renders a line of text and is
// listed nowhere, so a test needs no section, href or gate to mount it.
func uiTestPage(id, pattern string) appshell.Page {
	return appshell.Page{
		ID:      appshell.PageID(id),
		Pattern: pattern,
		Title:   id,
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>" + id + "</p>"), nil
		},
	}
}

// uiTestLeg is the UI leg with one page at GET /ui-test/page.
func uiTestLeg() *UIConfig {
	return &UIConfig{
		Enabled: true,
		Contributors: []appshell.Contributor{
			uiTestContributor{owner: "ui-test", page: uiTestPage("ui-test", "GET /ui-test/page")},
		},
	}
}

// uiTestConfig is the house test Config: an ephemeral loopback address and no
// drain wait, as the external test package's testConfig builds it.
func uiTestConfig() Config {
	return Config{
		Addr:     "127.0.0.1:0",
		Timeouts: TimeoutsConfig{DrainDelay: appkit.NoDrainDelay},
	}
}

// uiBoot builds a service through New after mutate shaped its Config, lets
// register add the consumer's routes when set, and serves it through the full
// chain. Shutdown is testkit's cleanup unless a test stops the server itself.
func uiBoot(t *testing.T, mutate func(*Config), register func(*appkit.Service)) *testkit.TestServer {
	t.Helper()

	cfg := uiTestConfig()
	mutate(&cfg)

	svc, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if register != nil {
		register(svc)
	}

	return testkit.Serve(t, svc)
}

// uiRegisterEcho mounts the consumer's mutating route. It answers 204 when a
// request reaches it, so a refusal upstream reads as its status.
func uiRegisterEcho(svc *appkit.Service) {
	svc.Mux.HandleFunc("POST /ui-test/echo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}

// uiGet answers one GET through the full chain, with the given Origin when
// origin is set.
func uiGet(t *testing.T, url, origin string) uiResponse {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}

	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	return uiDo(t, req)
}

// uiPost answers one POST through the full chain, carrying the CSRF cookie and
// the header token it is given; either may be absent.
func uiPost(t *testing.T, url string, cookie *http.Cookie, token string) uiResponse {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, nil)
	if err != nil {
		t.Fatalf("build POST %s: %v", url, err)
	}

	if cookie != nil {
		req.AddCookie(cookie)
	}

	if token != "" {
		req.Header.Set(httputil.DefaultCSRFHeaderName, token)
	}

	return uiDo(t, req)
}

// uiDo sends req through the full chain and returns the answer with its body
// read and closed, so no response crosses the helper.
func uiDo(t *testing.T, req *http.Request) uiResponse {
	t.Helper()

	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	_, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", req.URL, err)
	}

	return uiResponse{status: resp.StatusCode, header: resp.Header, cookies: resp.Cookies()}
}

// uiAssertNoPages fails the test unless err is the leg's no-pages Rejection.
func uiAssertNoPages(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("New succeeded with the UI leg on and no page, want a Rejection")
	}

	if code := errorfamily.Code(err); code != "preset.ui_no_pages" {
		t.Errorf("error %v carries code %q, want preset.ui_no_pages", err, code)
	}

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("error %v classifies as %v, want Rejection", err, errorfamily.Classify(err))
	}

	if !strings.Contains(err.Error(), "Config.UI.Contributors") {
		t.Errorf("error %q does not name the Config.UI.Contributors remedy", err)
	}
}

// TestUI_NoContributorsRejects: the leg on with no page is a Rejection at
// New, also when Config.UI is nil and only APPKIT_UI is on. appkit's pages are
// an operations surface, not the app.
func TestUI_NoContributorsRejects(t *testing.T) {
	t.Run("code on without a page", func(t *testing.T) {
		cfg := uiTestConfig()
		cfg.UI = &UIConfig{Enabled: true}

		_, err := New(cfg)
		uiAssertNoPages(t, err)
	})

	t.Run("env on with a nil Config.UI", func(t *testing.T) {
		t.Setenv("APPKIT_UI", "on")

		_, err := New(uiTestConfig())
		uiAssertNoPages(t, err)
	})
}

// TestUI_BuildRejectionFailsNew: a Build Rejection fails New unchanged — its
// code is still appshell.invalid — and the planted duplicate page ID is
// reported under the contributor that recorded the second page.
func TestUI_BuildRejectionFailsNew(t *testing.T) {
	cfg := uiTestConfig()
	cfg.UI = &UIConfig{
		Enabled: true,
		Contributors: []appshell.Contributor{
			uiTestContributor{owner: "billing", page: uiTestPage("billing", "GET /billing")},
			uiTestContributor{owner: "archive", page: uiTestPage("billing", "GET /billing/archive")},
		},
	}

	_, err := New(cfg)
	if err == nil {
		t.Fatal("New succeeded with a duplicate page ID, want the Build Rejection")
	}

	if code := errorfamily.Code(err); code != "appshell.invalid" {
		t.Errorf("error %v carries code %q, want appshell.invalid unchanged from Build", err, code)
	}

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("error %v classifies as %v, want Rejection", err, errorfamily.Classify(err))
	}

	if want := "archive: page: billing: duplicate ID"; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not report the duplicate page under its contributor %q", err, want)
	}
}
