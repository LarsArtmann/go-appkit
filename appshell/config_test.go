package appshell

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/layout"
)

func TestConfigDetector(t *testing.T) {
	t.Parallel()

	t.Run("zero Config yields ByRuntimeHeader", func(t *testing.T) {
		t.Parallel()
		got := Config{}.detector()
		if reflect.ValueOf(got).Pointer() != reflect.ValueOf(PartialDetector(ByRuntimeHeader)).Pointer() {
			t.Fatal("a zero Config must yield ByRuntimeHeader")
		}
	})

	t.Run("configured detector is returned as is", func(t *testing.T) {
		t.Parallel()
		custom := ByQueryParam("partial")
		withCustom := Config{Partial: custom}
		if reflect.ValueOf(withCustom.detector()).Pointer() != reflect.ValueOf(custom).Pointer() {
			t.Fatal("a configured detector must be returned unchanged")
		}
	})
}

func TestConfigContentID(t *testing.T) {
	t.Parallel()

	t.Run("zero Config yields appshell-content", func(t *testing.T) {
		t.Parallel()
		zero := Config{}
		if got := zero.contentID(); got != defaultContentRegion {
			t.Fatalf("a zero Config must yield %q, got %q", defaultContentRegion, got)
		}
	})

	t.Run("configured region is returned as is", func(t *testing.T) {
		t.Parallel()
		withRegion := Config{ContentRegion: "main"}
		if got := withRegion.contentID(); got != "main" {
			t.Fatalf("a configured region must be returned unchanged, got %q", got)
		}
	})
}

func TestConfigFieldsExist(t *testing.T) {
	t.Parallel()

	t.Run("every Config field with its documented type", func(t *testing.T) {
		t.Parallel()
		configCheckConfigFields(t)
	})

	t.Run("NavProjection and NavSelection fields", func(t *testing.T) {
		t.Parallel()
		configCheckNavProjectionFields(t)
		configCheckNavSelectionFields(t)
	})

	t.Run("NavSurfaces and drawer constants", func(t *testing.T) {
		t.Parallel()
		configCheckNavSurfacesFields(t)
	})

	t.Run("wiring, theme, CSP and mobile constants", func(t *testing.T) {
		t.Parallel()
		configCheckEnumConstants(t)
	})
}

func configCheckConfigFields(t *testing.T) {
	t.Helper()

	cfg := Config{
		Title:         "App",
		ContentRegion: "main",
		Runtimes:      RuntimesDatastar,
		NavWiring:     NavBoost,
		Partial:       ByQueryParam("partial"),
		Theme:         ThemeCookie,
		CSP:           CSPNonce,
		MobileNav:     MobileStrip,
		Brand:         templ.NopComponent,
		NavSurfaces: NavSurfaces{
			SidebarAriaLabel: "Primary",
			SidebarClass:     "sidebar-wide",
			MobileBrand:      templ.NopComponent,
			MobileTitle:      "Menu",
			MobileFooter:     templ.NopComponent,
			DrawerTrigger:    DrawerTriggerInHeader,
		},
		Nonce:            func(*http.Request) string { return "n" },
		CSRFHeaders:      func(*http.Request) string { return "{}" },
		HeadExtra:        func(*http.Request) templ.Component { return templ.NopComponent },
		BodyClass:        func(*http.Request) string { return "kiosk" },
		HeaderBar:        func(PageMeta, *http.Request) templ.Component { return templ.NopComponent },
		NavigationPolicy: func(NavProjection) NavSelection { return NavSelection{} },
		PageProps:        func(*http.Request, layout.PageProps) layout.PageProps { return layout.PageProps{} },
		HTMXSrc:          "/static/htmx.js",
		DatastarSrc:      "/static/datastar.js",
		Wrap:             func(PageMeta, http.Handler) http.Handler { return nil },
		ErrorView:        func(http.ResponseWriter, *http.Request, error) {},
		LockView:         func(PageMeta, *http.Request) templ.Component { return templ.NopComponent },
		LockBanner:       func(*http.Request) templ.Component { return templ.NopComponent },
	}
	configCheckConfigStrings(t, cfg)
	configCheckConfigEnums(t, cfg)
	configCheckConfigHooks(t, cfg)
	configCheckConfigSurfaces(t, cfg)
}

func configCheckConfigStrings(t *testing.T, cfg Config) {
	t.Helper()

	if cfg.Title != "App" || cfg.ContentRegion != "main" || cfg.HTMXSrc == "" || cfg.DatastarSrc == "" {
		t.Fatal("string fields must round-trip")
	}
}

func configCheckConfigEnums(t *testing.T, cfg Config) {
	t.Helper()

	if cfg.Runtimes != RuntimesDatastar || cfg.NavWiring != NavBoost || cfg.Theme != ThemeCookie ||
		cfg.CSP != CSPNonce || cfg.MobileNav != MobileStrip {
		t.Fatal("enum fields must round-trip")
	}
}

func configCheckConfigHooks(t *testing.T, cfg Config) {
	t.Helper()

	if cfg.Partial == nil || cfg.Brand == nil || cfg.Nonce == nil || cfg.CSRFHeaders == nil ||
		cfg.HeadExtra == nil || cfg.BodyClass == nil || cfg.HeaderBar == nil ||
		cfg.NavigationPolicy == nil || cfg.PageProps == nil || cfg.Wrap == nil ||
		cfg.ErrorView == nil || cfg.LockView == nil || cfg.LockBanner == nil {
		t.Fatal("hook fields must be settable")
	}
}

func configCheckConfigSurfaces(t *testing.T, cfg Config) {
	t.Helper()

	if cfg.NavSurfaces.SidebarAriaLabel != "Primary" || cfg.NavSurfaces.SidebarClass != "sidebar-wide" ||
		cfg.NavSurfaces.MobileTitle != "Menu" || cfg.NavSurfaces.DrawerTrigger != DrawerTriggerInHeader {
		t.Fatal("the NavSurfaces field must round-trip")
	}
	if cfg.NavSurfaces.MobileBrand == nil || cfg.NavSurfaces.MobileFooter == nil {
		t.Fatal("the NavSurfaces component knobs must be settable")
	}
}

func configCheckNavProjectionFields(t *testing.T) {
	t.Helper()

	projection := NavProjection{
		Request: httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/rows", nil),
		Rows:    []PageMeta{{}},
		Sidebar: true,
		Mobile:  true,
		Palette: true,
	}
	if projection.Request == nil || projection.Request.URL.Path != "/rows" {
		t.Fatal("the Request field must round-trip")
	}
	if len(projection.Rows) != 1 {
		t.Fatal("row fields must round-trip")
	}
	if !projection.Sidebar || !projection.Mobile || !projection.Palette {
		t.Fatal("NavProjection surface flags must round-trip")
	}
}

func configCheckNavSelectionFields(t *testing.T) {
	t.Helper()

	selection := NavSelection{
		Rows:    []PageID{"home"},
		Sidebar: true,
		Mobile:  false,
		Palette: true,
	}
	if len(selection.Rows) != 1 || selection.Rows[0] != "home" {
		t.Fatal("row fields must round-trip")
	}
	if !selection.Sidebar || selection.Mobile || !selection.Palette {
		t.Fatal("NavSelection surface flags must round-trip")
	}
}

func configCheckNavSurfacesFields(t *testing.T) {
	t.Helper()

	surfaces := NavSurfaces{
		SidebarAriaLabel: "Nav",
		SidebarClass:     "cls",
		MobileBrand:      templ.NopComponent,
		MobileTitle:      "Title",
		MobileFooter:     templ.NopComponent,
		DrawerTrigger:    DrawerTriggerAboveHeader,
	}
	if surfaces.SidebarAriaLabel != "Nav" || surfaces.SidebarClass != "cls" || surfaces.MobileTitle != "Title" {
		t.Fatal("NavSurfaces string knobs must round-trip")
	}
	if surfaces.MobileBrand == nil || surfaces.MobileFooter == nil {
		t.Fatal("NavSurfaces component knobs must be settable")
	}
	if surfaces.DrawerTrigger != DrawerTriggerAboveHeader {
		t.Fatal("DrawerTrigger must round-trip")
	}
	if DrawerTriggerInHeader != DrawerTriggerPlacement(1) {
		t.Fatal("DrawerTriggerInHeader must be the second placement")
	}
}

func configCheckEnumConstants(t *testing.T) {
	t.Helper()

	wiring := []NavWiring{NavPlain, NavBoost, NavPartialSwap}
	theme := []ThemePolicy{ThemeScript, ThemeCookie, ThemePreload}
	csp := []CSPPosture{CSPNonce, CSPNoInline}
	mobile := []MobileNav{MobileDrawer, MobileRail, MobileStrip}
	if len(wiring) != 3 || len(theme) != 3 || len(csp) != 2 || len(mobile) != 3 {
		t.Fatal("all constants of every enum must be usable")
	}
}
