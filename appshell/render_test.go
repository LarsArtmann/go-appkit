package appshell

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/layout"
)

const (
	datastarSrc = `src="/datastar.js"`
	assetSrc    = `src="/asset.js"`
	extraMarker = "[[extra]]"
	csrfJSON    = `{"X-CSRF":"1"}`
)

// renderToString renders a component into a string.
func renderToString(tb testing.TB, component templ.Component) string {
	tb.Helper()
	buffer := &bytes.Buffer{}
	if err := component.Render(context.Background(), buffer); err != nil {
		tb.Fatalf("render failed: %v", err)
	}

	return buffer.String()
}

// historyShell builds a shell with one listed history page and returns it with the page meta.
func historyShell(tb testing.TB, cfg Config) (*Shell, PageMeta) {
	tb.Helper()
	builder := New(cfg)
	builder.Page(Page{
		ID: "history", Pattern: "GET /history", Title: "History", Description: "Past",
		Nav: &NavEntry{}, Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
		},
	})
	shell, err := builder.Build()
	if err != nil {
		tb.Fatalf("build failed: %v", err)
	}
	meta, err := shell.PageMeta("history")
	if err != nil {
		tb.Fatalf("page meta failed: %v", err)
	}

	return shell, meta
}

func TestDocumentTitle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		title string
		want  string
	}{{"no suffix", "", "History"}, {"suffix", "App", "History · App"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			shell, page := historyShell(t, Config{Title: tt.title})
			if got := shell.documentTitle(page); got != tt.want {
				t.Errorf("document title %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPageProps(t *testing.T) {
	t.Parallel()
	fixed := func(value string) func(*http.Request) string { return func(*http.Request) string { return value } }
	tests := []struct {
		name  string
		cfg   Config
		check func(*testing.T, layout.PageProps)
	}{
		{"none", Config{Runtimes: RuntimesNone}, func(t *testing.T, p layout.PageProps) {
			t.Helper()
			if p.HTMXSrc != layout.HTMXNone || p.HTMXVersion != "" || p.HTMXUseSRI || p.HTMXResponseTargets {
				t.Errorf("htmx not off: %+v", p)
			}
		}},
		{"htmx default", Config{Runtimes: RuntimesHTMX}, func(t *testing.T, p layout.PageProps) {
			t.Helper()
			if p.HTMXSrc != layout.HTMXSelfHost {
				t.Errorf("HTMXSrc %q, want self", p.HTMXSrc)
			}
		}},
		{
			"htmx own url",
			Config{Runtimes: RuntimesHTMX, HTMXSrc: "/static/htmx.js"},
			func(t *testing.T, p layout.PageProps) {
				t.Helper()
				if p.HTMXSrc != "/static/htmx.js" {
					t.Errorf("HTMXSrc %q, want the app url", p.HTMXSrc)
				}
			},
		},
		{"both", Config{Runtimes: RuntimesBoth, DatastarSrc: "/datastar.js"}, func(t *testing.T, p layout.PageProps) {
			t.Helper()
			if p.HTMXSrc != layout.HTMXSelfHost {
				t.Errorf("HTMXSrc %q, want self", p.HTMXSrc)
			}
		}},
		{"cookie theme", Config{Runtimes: RuntimesNone, Theme: ThemeCookie}, func(t *testing.T, p layout.PageProps) {
			t.Helper()
			if !p.NoThemeScript {
				t.Error("NoThemeScript false under ThemeCookie")
			}
		}},
		{"preload theme", Config{Runtimes: RuntimesNone, Theme: ThemePreload}, func(t *testing.T, p layout.PageProps) {
			t.Helper()
			if !p.NoThemeScript {
				t.Error("NoThemeScript false under ThemePreload")
			}
		}},
		{"script theme", Config{Runtimes: RuntimesNone, Theme: ThemeScript}, func(t *testing.T, p layout.PageProps) {
			t.Helper()
			if p.NoThemeScript {
				t.Error("NoThemeScript true under ThemeScript")
			}
		}},
		{
			"body class hook",
			Config{Runtimes: RuntimesNone, BodyClass: fixed("kiosk")},
			func(t *testing.T, p layout.PageProps) {
				t.Helper()
				if p.BodyClass != "kiosk" {
					t.Errorf("BodyClass %q, want kiosk", p.BodyClass)
				}
			},
		},
		{
			"nonce and csrf",
			Config{Runtimes: RuntimesNone, Nonce: fixed("n0nce"), CSRFHeaders: fixed(csrfJSON)},
			func(t *testing.T, p layout.PageProps) {
				t.Helper()
				if p.Nonce != "n0nce" || p.BodyDataAttrs["hx-headers"] != csrfJSON {
					t.Errorf("nonce %q attrs %v", p.Nonce, p.BodyDataAttrs)
				}
			},
		},
		{
			"page props hook last",
			Config{Runtimes: RuntimesNone, PageProps: func(_ *http.Request, p layout.PageProps) layout.PageProps {
				p.Favicon = "/mine.svg"

				return p
			}},
			func(t *testing.T, p layout.PageProps) {
				t.Helper()
				if p.Favicon != "/mine.svg" || p.Title != "History" {
					t.Errorf("hook not applied last: %q %q", p.Favicon, p.Title)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			shell, page := historyShell(t, tt.cfg)
			props := shell.pageProps(
				page,
				httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil),
			)
			if props.Title != "History" || props.Description != "Past" || props.HeadContent == nil {
				t.Errorf("title %q description %q head %v", props.Title, props.Description, props.HeadContent)
			}
			tt.check(t, props)
		})
	}
}

func TestThemeCookieAppendsDark(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		theme ThemePolicy
		value string
		want  string
	}{
		{"cookie dark", ThemeCookie, "dark", "kiosk dark"},
		{"cookie light", ThemeCookie, "light", "kiosk"},
		{"cookie none", ThemeCookie, "", "kiosk"},
		{"script dark", ThemeScript, "dark", "kiosk"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			shell, page := historyShell(
				t,
				Config{
					Runtimes:  RuntimesNone,
					Theme:     tt.theme,
					BodyClass: func(*http.Request) string { return "kiosk" },
				},
			)
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil)
			if tt.value != "" {
				req.AddCookie(&http.Cookie{
					Name:     "theme",
					Value:    tt.value,
					Path:     "/",
					Secure:   true,
					HttpOnly: true,
					SameSite: http.SameSiteLaxMode,
				})
			}
			if got := shell.pageProps(page, req).BodyClass; got != tt.want {
				t.Errorf("BodyClass %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHeadAssetsOrder(t *testing.T) {
	t.Parallel()
	newShell := func(tb testing.TB, runtimes Runtimes) *Shell {
		tb.Helper()
		builder := New(
			Config{Runtimes: runtimes, DatastarSrc: "/datastar.js", HeadExtra: func(*http.Request) templ.Component {
				return marker(extraMarker)
			}},
		)
		builder.Page(Page{
			ID: "history", Pattern: "GET /history", Title: "History", Nav: &NavEntry{},
			Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
				return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
			},
		})
		builder.Slot(SlotTail, SlotContribution{
			Assets: []Asset{{URL: "/asset.js", Kind: AssetScript}},
			Render: func(*http.Request) (templ.Component, error) { return marker("[[tail]]"), nil },
		})
		shell, err := builder.Build()
		if err != nil {
			tb.Fatalf("build failed: %v", err)
		}

		return shell
	}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil)
	for _, runtimes := range []Runtimes{RuntimesDatastar, RuntimesBoth} {
		out := renderToString(t, newShell(t, runtimes).headAssets(req))
		datastarAt, assetAt, extraAt := strings.Index(
			out,
			datastarSrc,
		), strings.Index(
			out,
			assetSrc,
		), strings.Index(
			out,
			extraMarker,
		)
		if datastarAt < 0 || assetAt < 0 || extraAt < 0 || datastarAt > assetAt || assetAt > extraAt {
			t.Errorf("runtime %d order wrong: %s", runtimes, out)
		}
	}
	for _, runtimes := range []Runtimes{RuntimesNone, RuntimesHTMX} {
		out := renderToString(t, newShell(t, runtimes).headAssets(req))
		if strings.Contains(out, "datastar.js") || !strings.Contains(out, assetSrc) ||
			!strings.Contains(out, extraMarker) {
			t.Errorf("runtime %d head: %s", runtimes, out)
		}
	}
}
