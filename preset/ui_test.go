package preset

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	appkitotel "github.com/larsartmann/go-appkit/otel"
	"github.com/larsartmann/go-appkit/security"
	"github.com/larsartmann/go-appkit/testkit"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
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

// uiProbe is what the innermost handler of a probed guard chain saw.
type uiProbe struct {
	reached bool
	nonce   string
	token   string
}

// uiSpanRecorder is a SpanExporter that keeps the name of every span it
// exported. It keeps them across Shutdown, which tracetest.InMemoryExporter
// does not: the preset flushes its provider only when the service shuts down.
type uiSpanRecorder struct {
	mu    sync.Mutex
	names []string
}

func (c uiTestContributor) Name() string { return c.owner }

func (c uiTestContributor) Mount(b *appshell.Builder) { b.Page(c.page) }

func (e *uiSpanRecorder) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, span := range spans {
		e.names = append(e.names, span.Name())
	}

	return nil
}

func (e *uiSpanRecorder) Shutdown(context.Context) error { return nil }

func (e *uiSpanRecorder) exported() []string {
	e.mu.Lock()
	defer e.mu.Unlock()

	return slices.Clone(e.names)
}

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

// uiServe answers one request through handler from the loopback address, the
// appshell README's choice: httputil then marks the request same-origin, as a
// browser's headers do, so a refusal is the token check's, not the origin's.
func uiServe(t *testing.T, handler http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, target, nil)
	if err != nil {
		t.Fatalf("build %s %s: %v", method, target, err)
	}

	req.RemoteAddr = "127.0.0.1:1234"

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	return recorder
}

// uiProbeHandler is the innermost handler of a probed chain: it records what
// the middlewares above put into the request and answers 204.
func uiProbeHandler(seen *uiProbe) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.reached = true
		seen.nonce = security.NonceFromContext(r.Context())
		seen.token = httputil.CSRFTokenFromRequest(r)

		w.WriteHeader(http.StatusNoContent)
	})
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

// TestUI_ReservedPatternRejects: the spine registers first, so a page on a
// taken pattern fails New with preset.ui_mount_failed around appshell's
// route_rejected, naming the pattern. The error-pages catch-all owns "/".
func TestUI_ReservedPatternRejects(t *testing.T) {
	home := func(c *Config) {
		c.UI = &UIConfig{
			Enabled: true,
			Contributors: []appshell.Contributor{
				uiTestContributor{owner: "home", page: uiTestPage("home", "/")},
			},
		}
	}

	t.Run("page on the catch-all", func(t *testing.T) {
		cfg := uiTestConfig()
		home(&cfg)

		_, err := New(cfg)
		if err == nil {
			t.Fatal(`New succeeded with a page on "/", want a Rejection`)
		}

		if code := errorfamily.Code(err); code != "preset.ui_mount_failed" {
			t.Errorf("error %v carries code %q, want preset.ui_mount_failed", err, code)
		}

		if errorfamily.Classify(err) != errorfamily.Rejection {
			t.Errorf("error %v classifies as %v, want Rejection", err, errorfamily.Classify(err))
		}

		if !strings.Contains(err.Error(), "appshell.route_rejected") || !strings.Contains(err.Error(), `"/"`) {
			t.Errorf("error %q does not carry appshell.route_rejected naming the pattern", err)
		}
	})

	t.Run("the same page mounts once the catch-all is off", func(t *testing.T) {
		ts := uiBoot(t, func(c *Config) {
			home(c)
			c.ErrorPages = &ErrorPagesConfig{Enabled: false}
		}, nil)

		if page := uiGet(t, ts.FullChainURL+"/", ""); page.status != http.StatusOK {
			t.Errorf(`GET / = %d with the catch-all off, want 200 from the page`, page.status)
		}
	})
}

// TestUI_GuardChainOrder: the chain uiGuardChain returns runs outer to inner
// and takes the posture of the resolved security profile. The nonce and policy
// join under standard and strict only, the CSRF guard under every profile
// unless NoCSRF is set, and nothing joins when the leg is off.
type guardChainRow struct {
	name       string
	cfg        *Config
	profile    SecurityProfile
	wantPolicy bool
	wantGuard  bool
}

func TestUI_GuardChainOrder(t *testing.T) {
	on := &Config{UI: &UIConfig{}}
	bare := &Config{UI: &UIConfig{NoCSRF: true}}

	rows := []guardChainRow{
		{name: "nil Config", profile: SecurityStandard},
		{name: "leg off", cfg: &Config{}, profile: SecurityStandard},
		{name: "none", cfg: on, profile: SecurityNone, wantGuard: true},
		{name: "unknown profile composes like none", cfg: on, profile: SecurityProfile("bogus"), wantGuard: true},
		{name: "standard", cfg: on, profile: SecurityStandard, wantPolicy: true, wantGuard: true},
		{name: "strict", cfg: on, profile: SecurityStrict, wantPolicy: true, wantGuard: true},
		{name: "none with NoCSRF", cfg: bare, profile: SecurityNone},
		{name: "standard with NoCSRF", cfg: bare, profile: SecurityStandard, wantPolicy: true},
		{name: "strict with NoCSRF", cfg: bare, profile: SecurityStrict, wantPolicy: true},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			runGuardChainRow(t, row)
		})
	}

	t.Run("the policy is outermost and the guard second", func(t *testing.T) {
		assertPolicyOutermost(t, uiGuardChain(on, SecurityStandard))
	})
}

// runGuardChainRow boots one row: the chain carries exactly the wanted
// middlewares, a GET reaches the page under the wanted header and cookie
// state, and a token-less POST is 403 exactly when the guard joined.
func runGuardChainRow(t *testing.T, row guardChainRow) {
	t.Helper()

	chain := uiGuardChain(row.cfg, row.profile)

	wantLen := 0
	if row.wantPolicy {
		wantLen++
	}

	if row.wantGuard {
		wantLen++
	}

	if len(chain) != wantLen {
		t.Fatalf("chain holds %d middlewares, want %d", len(chain), wantLen)
	}

	var seen uiProbe

	handler := httputil.Chain(uiProbeHandler(&seen), chain...)

	page := uiServe(t, handler, http.MethodGet, "/ui-test/page")
	if !seen.reached {
		t.Fatal("GET did not reach the page")
	}

	if got := page.Header().Get("Content-Security-Policy") != ""; got != row.wantPolicy {
		t.Errorf("GET: policy header present = %t, want %t", got, row.wantPolicy)
	}

	if got := uiSetCSRF(page.Result().Cookies()); got != row.wantGuard {
		t.Errorf("GET: CSRF cookie set = %t, want %t", got, row.wantGuard)
	}

	if (seen.nonce != "") != row.wantPolicy || (seen.token != "") != row.wantGuard {
		t.Errorf("GET: the page saw a nonce %t and a token %t, want %t and %t",
			seen.nonce != "", seen.token != "", row.wantPolicy, row.wantGuard)
	}

	wantStatus := http.StatusNoContent
	if row.wantGuard {
		wantStatus = http.StatusForbidden
	}

	post := uiServe(t, handler, http.MethodPost, "/ui-test/echo")
	if post.Code != wantStatus {
		t.Errorf("token-less POST = %d, want %d", post.Code, wantStatus)
	}

	// The policy is the outer middleware: a request the guard refuses
	// still carries the header it wrote before delegating.
	if got := post.Header().Get("Content-Security-Policy") != ""; got != row.wantPolicy {
		t.Errorf("POST: policy header present = %t, want %t", got, row.wantPolicy)
	}
}

// assertPolicyOutermost pins the chain order: chain[0] is the nonce and
// policy middleware, chain[1] the CSRF guard.
func assertPolicyOutermost(t *testing.T, chain []httputil.Middleware) {
	t.Helper()

	if len(chain) != 2 {
		t.Fatalf("standard chain holds %d middlewares, want the policy and the guard", len(chain))
	}

	var policy, guard uiProbe

	outer := uiServe(t, chain[0](uiProbeHandler(&policy)), http.MethodGet, "/ui-test/page")
	if outer.Header().Get("Content-Security-Policy") == "" || policy.nonce == "" {
		t.Error("chain[0] sends no policy and mints no nonce: want the nonce and policy middleware")
	}

	if uiSetCSRF(outer.Result().Cookies()) || policy.token != "" {
		t.Error("chain[0] sets a CSRF cookie or a token: the guard is not second")
	}

	inner := uiServe(t, chain[1](uiProbeHandler(&guard)), http.MethodGet, "/ui-test/page")
	if !uiSetCSRF(inner.Result().Cookies()) || guard.token == "" {
		t.Error("chain[1] sets no CSRF cookie and no token: want the CSRF guard")
	}

	if inner.Header().Get("Content-Security-Policy") != "" || guard.nonce != "" {
		t.Error("chain[1] sends a policy or mints a nonce: the nonce and policy middleware is not outermost")
	}
}

// TestUI_PolicyFollowsSecurity: the nonce and policy follow the resolved
// security profile — none sends no policy, standard and strict send one —
// while the CSRF guard joins under each. The chain sits inside the profile,
// so an origin the strict profile refuses gets neither a policy header nor a
// CSRF cookie.
func TestUI_PolicyFollowsSecurity(t *testing.T) {
	strict := &SecurityConfig{
		Enabled: true,
		Profile: SecurityStrict,
		Origins: []string{"https://app.example"},
	}

	rows := []struct {
		name       string
		env        string
		security   *SecurityConfig
		wantPolicy bool
	}{
		{name: "none", env: "none"},
		{name: "standard in code", security: &SecurityConfig{Enabled: true}, wantPolicy: true},
		{name: "strict in code", security: strict, wantPolicy: true},
		{name: "standard through the env switch", env: "standard", wantPolicy: true},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Setenv("APPKIT_SECURITY", row.env)

			ts := uiBoot(t, func(c *Config) {
				c.UI = uiTestLeg()
				c.Security = row.security
			}, nil)

			page := uiGet(t, ts.FullChainURL+"/ui-test/page", "")
			if page.status != http.StatusOK {
				t.Fatalf("GET /ui-test/page = %d, want 200", page.status)
			}

			if page.hasPolicy() != row.wantPolicy {
				t.Errorf("policy header present = %t, want %t", page.hasPolicy(), row.wantPolicy)
			}

			if row.wantPolicy && !strings.Contains(page.header.Get("Content-Security-Policy"), "'nonce-") {
				t.Error("the policy header names no nonce")
			}

			if !page.hasCSRFCookie() {
				t.Error("no CSRF cookie: the guard must join under every profile")
			}
		})
	}

	t.Run("a refused origin gets neither", func(t *testing.T) {
		ts := uiBoot(t, func(c *Config) {
			c.UI = uiTestLeg()
			c.Security = strict
		}, nil)

		refused := uiGet(t, ts.FullChainURL+"/ui-test/page", "https://evil.example")
		if refused.status != http.StatusForbidden {
			t.Fatalf("GET /ui-test/page from a foreign origin = %d, want 403", refused.status)
		}

		if refused.hasPolicy() {
			t.Error("a refused origin got a policy header: the leg ran before the profile refused")
		}

		if refused.hasCSRFCookie() {
			t.Error("a refused origin got a CSRF cookie: the guard ran before the profile refused")
		}

		friend := uiGet(t, ts.FullChainURL+"/ui-test/page", "https://app.example")
		if friend.status != http.StatusOK || !friend.hasPolicy() || !friend.hasCSRFCookie() {
			t.Errorf("GET /ui-test/page from an allowlisted origin = %d, policy %t, cookie %t, want 200 with both",
				friend.status, friend.hasPolicy(), friend.hasCSRFCookie())
		}
	})
}

// TestUI_NoCSRF: with the guard on, a POST without a token is 403 and the
// token httputil.CSRFTestToken mints passes. With NoCSRF the guard leaves the
// chain, so the same POST needs no token. The guard sits in the chain, so the
// POST it guards here is the consumer's own route.
func TestUI_NoCSRF(t *testing.T) {
	noGuard := uiTestLeg()
	noGuard.NoCSRF = true

	rows := []struct {
		name   string
		ui     *UIConfig
		signed bool
		want   int
	}{
		{name: "guard on: a token-less POST is 403", ui: uiTestLeg(), want: http.StatusForbidden},
		{name: "guard on: the test token passes", ui: uiTestLeg(), signed: true, want: http.StatusNoContent},
		{name: "NoCSRF: the token-less POST passes", ui: noGuard, want: http.StatusNoContent},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			ts := uiBoot(t, func(c *Config) { c.UI = row.ui }, uiRegisterEcho)

			var (
				cookie *http.Cookie
				token  string
			)

			if row.signed {
				// The token mechanism is the appshell README's; the guard it
				// is minted from is the one New installs for a nil UIConfig.CSRF.
				token, cookie = httputil.CSRFTestToken(uiCSRFGuard(nil))
				if token == "" || cookie == nil {
					t.Fatal("httputil.CSRFTestToken returned no token or no cookie")
				}
			}

			answer := uiPost(t, ts.FullChainURL+"/ui-test/echo", cookie, token)
			if answer.status != row.want {
				t.Errorf("POST /ui-test/echo = %d, want %d", answer.status, row.want)
			}
		})
	}
}

// TestUI_OtelSpanKeepsPattern: with the otel leg and the UI leg on, the span
// of a page request keeps its pattern. Both of the leg's middlewares fork the
// request; without the copy-back otelhttp, outermost, would name the span by
// the bare method.
func TestUI_OtelSpanKeepsPattern(t *testing.T) {
	exporter := &uiSpanRecorder{}

	ts := uiBoot(t, func(c *Config) {
		c.UI = uiTestLeg()
		c.Security = &SecurityConfig{Enabled: true}
		c.OTEL = &OTELConfig{
			Enabled: true,
			Options: []appkitotel.SetupOption{appkitotel.WithSpanExporter(exporter)},
		}
	}, nil)

	page := uiGet(t, ts.FullChainURL+"/ui-test/page", "")
	if page.status != http.StatusOK {
		t.Fatalf("GET /ui-test/page = %d, want 200", page.status)
	}

	// The provider is flushed by the ShutdownHooks, so the spans land here.
	if err := ts.Shutdown(t.Context()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	names := exporter.exported()
	if len(names) != 1 {
		t.Fatalf("exported the spans %q, want only the page request's", names)
	}

	if names[0] != "GET /ui-test/page" {
		t.Errorf("the page span is named %q, want its pattern %q: the bare method means the chain dropped it",
			names[0], "GET /ui-test/page")
	}
}
