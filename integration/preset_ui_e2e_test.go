// preset × appshell composition E2E through PUBLISHED tags (preset v0.2.0,
// appshell v0.1.1, core v0.14.0): the framed UI leg through preset.New —
// the status document carries the shell frame, the stylesheet and the CSP
// nonce of the standard security profile; an htmx partial of the same page
// is script-free and frame-free; the navigation lists appkit's own status
// page; the endpoints page renders when Config.Endpoints is on; the leg off
// gives the errorpages 404 for a UI path; an invalid APPKIT_UI value
// rejects at New. It is the integration leg of T20 (plan
// docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md), held as a draft
// until this pin existed.

package integration_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
	appkit "github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
)

// helloPage is one consumer page: the smallest the leg must carry beside
// appkit's own contributors (which New joins on its own).
type helloPage struct{}

func (helloPage) Name() string { return "integration-hello" }

func (helloPage) Mount(b *appshell.Builder) {
	b.Page(appshell.Page{
		ID:      "hello",
		Pattern: "GET /hello-ui",
		Title:   "Hello",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.ComponentFunc(func(_ context.Context, _ io.Writer) error { return nil }), nil
		},
	})
}

func getBody(t *testing.T, url string, headers map[string]string) (int, http.Header, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return resp.StatusCode, resp.Header, string(body)
}

// TestPresetUILegThroughPublishedTags pins the leg-on composition: the
// status document is the framed shell (doctype, stylesheet, the appkit
// nav row) with the standard profile's CSP nonce, and an htmx partial of
// the same page is script-free and frame-free.
func TestPresetUILegThroughPublishedTags(t *testing.T) {
	t.Parallel()

	svc, err := preset.New(preset.Config{
		Addr:     "127.0.0.1:0",
		Timeouts: preset.TimeoutsConfig{DrainDelay: appkit.NoDrainDelay},
		UI:       &preset.UIConfig{Enabled: true, Contributors: []appshell.Contributor{helloPage{}}},
		Security: &preset.SecurityConfig{Enabled: true, Profile: preset.SecurityStandard},
	})
	if err != nil {
		t.Fatalf("preset.New: %v", err)
	}
	ts := testkit.Serve(t, svc)

	code, header, doc := getBody(t, ts.FullChainURL+"/status", nil)
	if code != http.StatusOK {
		t.Fatalf("GET /status: %d", code)
	}
	for _, want := range []string{"<!doctype html", "stylesheet", "appkit-health"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the status document lacks %q", want)
		}
	}
	if csp := header.Get("Content-Security-Policy"); !strings.Contains(csp, "nonce-") {
		t.Errorf("the standard profile's CSP carries no nonce: %q", csp)
	}

	_, _, partial := getBody(t, ts.FullChainURL+"/status", map[string]string{"HX-Request": "true"})
	if strings.Contains(partial, "<script") {
		t.Error("the htmx partial carries a script element")
	}
	if strings.Contains(partial, "<!doctype html") {
		t.Error("the htmx partial carries the document frame")
	}
}

// TestPresetUIEndpointsPageThroughPublishedTags pins the routes page: with
// the listing on, the shell's routes view (GET /routes) renders under the
// listing's own guard precedence.
func TestPresetUIEndpointsPageThroughPublishedTags(t *testing.T) {
	t.Parallel()

	svc, err := preset.New(preset.Config{
		Addr:      "127.0.0.1:0",
		Timeouts:  preset.TimeoutsConfig{DrainDelay: appkit.NoDrainDelay},
		UI:        &preset.UIConfig{Enabled: true, Contributors: []appshell.Contributor{helloPage{}}},
		Endpoints: &appkit.EndpointsConfig{AllowUnauthenticated: true},
	})
	if err != nil {
		t.Fatalf("preset.New: %v", err)
	}
	ts := testkit.Serve(t, svc)

	code, _, doc := getBody(t, ts.FullChainURL+"/routes", nil)
	if code != http.StatusOK {
		t.Fatalf("GET /routes: %d", code)
	}
	if !strings.Contains(doc, "Method") || !strings.Contains(doc, "Pattern") {
		t.Errorf("the endpoints page lacks the route table: %.120q", doc)
	}
}

// TestPresetUILegOffGivesErrorpages pins the negative control: with the leg
// off, a UI path falls through to the error-pages catch-all — the classified
// 404, not the shell.
func TestPresetUILegOffGivesErrorpages(t *testing.T) {
	t.Parallel()

	svc, err := preset.New(preset.Config{
		Addr:     "127.0.0.1:0",
		Timeouts: preset.TimeoutsConfig{DrainDelay: appkit.NoDrainDelay},
	})
	if err != nil {
		t.Fatalf("preset.New: %v", err)
	}
	ts := testkit.Serve(t, svc)

	code, _, doc := getBody(t, ts.FullChainURL+"/status", nil)
	if code != http.StatusNotFound {
		t.Fatalf("GET /status with the leg off: %d, want 404", code)
	}
	if strings.Contains(doc, "sidebar") {
		t.Errorf("the leg-off answer renders the shell: %.120q", doc)
	}
}

// TestPresetUIInvalidEnvRejects pins the env grammar: an invalid APPKIT_UI
// value is a Rejection at New, before any listener binds.
func TestPresetUIInvalidEnvRejects(t *testing.T) {
	t.Setenv("APPKIT_UI", "perhaps")

	_, err := preset.New(preset.Config{
		Addr:     "127.0.0.1:0",
		Timeouts: preset.TimeoutsConfig{DrainDelay: appkit.NoDrainDelay},
	})
	if err == nil {
		t.Fatal("preset.New accepted APPKIT_UI=perhaps")
	}
	if !strings.Contains(err.Error(), "APPKIT_UI") {
		t.Errorf("the rejection does not name the variable: %v", err)
	}
}
