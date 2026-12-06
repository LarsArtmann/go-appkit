package appshell

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

const regionElement = `id="appshell-content"`

func TestHeaderBar(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		cfg        Config
		wantCustom bool
		wantToggle bool
	}{
		{"cookie theme", Config{Runtimes: RuntimesNone, Theme: ThemeCookie}, false, false},
		{"preload theme", Config{Runtimes: RuntimesNone, Theme: ThemePreload}, false, false},
		{"script theme", Config{Runtimes: RuntimesNone, Theme: ThemeScript}, false, true},
		{
			"hook",
			Config{
				Runtimes:  RuntimesNone,
				HeaderBar: func(PageMeta, *http.Request) templ.Component { return marker("[[custom]]") },
			},
			true,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			shell, page := historyShell(t, tt.cfg)
			out := renderToString(
				t,
				shell.headerBar(
					page,
					httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil),
					navigationView{},
				),
			)
			if got := strings.Contains(out, "[[custom]]"); got != tt.wantCustom {
				t.Errorf("custom header %v, want %v: %s", got, tt.wantCustom, out)
			}
			if !tt.wantCustom && strings.Count(out, "<h1") != 1 {
				t.Errorf("want exactly one h1: %s", out)
			}
			if got := strings.Contains(out, "data-theme-toggle"); got != tt.wantToggle {
				t.Errorf("theme toggle %v, want %v", got, tt.wantToggle)
			}
		})
	}
}

func TestFrameAndRegion(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil)
	shell, page := historyShell(t, Config{
		Title: "App", Runtimes: RuntimesNone,
		LockBanner: func(*http.Request) templ.Component { return marker("[[banner]]") },
	})
	out := renderToString(t, shell.Frame(page, marker("[[content]]"), req))
	for _, want := range []string{`<div id="appshell-content" tabindex="-1" data-page="history"`, "<title>History · App</title>", "[[content]]"} {
		if !strings.Contains(out, want) {
			t.Errorf("frame lacks %q", want)
		}
	}
	if strings.Contains(out, "[[banner]]") {
		t.Error("banner rendered for an unlocked page")
	}
	page.Locked = true
	if locked := renderToString(
		t,
		shell.Frame(page, marker("[[content]]"), req),
	); !strings.Contains(
		locked,
		"[[banner]]",
	) {
		t.Error("banner missing for a locked page")
	}
	if plain := renderToString(
		t,
		shell.Region(page, marker("[[content]]"), req),
	); strings.TrimSpace(
		plain,
	) != "[[content]]" {
		t.Errorf("plain region %q", plain)
	}
	datastarReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil)
	datastarReq.Header.Set("Datastar-Request", "true")
	if got := renderToString(
		t,
		shell.Region(page, marker("[[content]]"), datastarReq),
	); !strings.Contains(
		got,
		regionElement,
	) {
		t.Errorf("datastar region lacks the element: %s", got)
	}
	boosted, _ := historyShell(t, Config{Runtimes: RuntimesNone, NavWiring: NavBoost})
	boostedReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/history", nil)
	boostedReq.Header.Set("Hx-Request", "true")
	if got := renderToString(
		t,
		boosted.Region(page, marker("[[content]]"), boostedReq),
	); !strings.Contains(
		got,
		regionElement,
	) {
		t.Errorf("boosted region lacks the element: %s", got)
	}
}
