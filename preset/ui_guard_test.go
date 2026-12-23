package preset

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/security"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
)

// uiProbe is what the innermost handler of a probed guard chain saw.
type uiProbe struct {
	reached bool
	nonce   string
	token   string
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
