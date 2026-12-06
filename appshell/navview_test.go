package appshell

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

const (
	navviewBadgeMarker = "data-navview-badge"
	navviewSidebarTag  = `<aside id="appshell-content-sidebar"`
	navviewDialogTag   = `<dialog id="appshell-content-mobile-nav"`
	navviewMobileNav   = `<nav aria-label="Mobile navigation"`
	navviewBoostAttr   = "hx-boost"
)

func navviewNoop(http.ResponseWriter, *http.Request) (templ.Component, error) {
	return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
}

func navviewBuild(
	t *testing.T,
	cfg Config,
	badge func(*http.Request) templ.Component,
	slots map[Slot][]SlotContribution,
) *Shell {
	t.Helper()

	b := New(cfg)
	navs := []NavEntry{{Label: "Start", Badge: badge}, {Label: "Items"}}
	for i, nav := range navs {
		b.Page(
			Page{
				ID:      PageID(nav.Label),
				Pattern: "GET /" + nav.Label,
				Title:   nav.Label,
				Nav:     &navs[i],
				Render:  navviewNoop,
			},
		)
	}
	for id, contributions := range slots {
		for _, contribution := range contributions {
			b.Slot(id, contribution)
		}
	}
	shell, err := b.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	return shell
}

func navviewRender(t *testing.T, component templ.Component) string {
	t.Helper()

	var buf bytes.Buffer
	if err := component.Render(context.Background(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}

	return buf.String()
}

func navviewCheck(t *testing.T, out, subject string, want, notWant []string) {
	t.Helper()

	for _, fragment := range want {
		if !strings.Contains(out, fragment) {
			t.Errorf("%s lacks %q:\n%s", subject, fragment, out)
		}
	}
	for _, fragment := range notWant {
		if strings.Contains(out, fragment) {
			t.Errorf("%s has %q:\n%s", subject, fragment, out)
		}
	}
}

func navviewBadge(*http.Request) templ.Component {
	return templ.Raw(`<span ` + navviewBadgeMarker + `></span>`)
}

func navviewSidebarCase(
	t *testing.T,
	cfg Config,
	badge func(*http.Request) templ.Component,
	want, notWant []string,
) string {
	t.Helper()

	shell := navviewBuild(t, cfg, badge, nil)
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	view := shell.navigation(r, shell.plan(r))
	if view.trigger == nil || view.mobile == nil {
		t.Errorf("default mobile shape: trigger = %v, mobile = %v", view.trigger, view.mobile == nil)
	}
	out := navviewRender(t, view.sidebar)
	navviewCheck(t, out, "sidebar", want, notWant)

	return out
}

func TestNavviewSidebar(t *testing.T) {
	t.Parallel()

	const (
		boosted   = `hx-boost="true"`
		target    = `hx-target="#appshell-content"`
		swap      = `hx-swap="outerHTML"`
		primary   = `aria-label="Primary"`
		perRowHxG = 2
	)
	knobs := NavSurfaces{SidebarAriaLabel: "Main menu", SidebarClass: "w-72"}

	t.Run("library list under NavPlain", func(t *testing.T) {
		t.Parallel()
		navviewSidebarCase(t, Config{NavSurfaces: knobs}, nil,
			[]string{navviewSidebarTag, `aria-label="Main menu"`, "w-72", "Start"}, []string{navviewBoostAttr})
	})
	t.Run("boost attributes", func(t *testing.T) {
		t.Parallel()
		navviewSidebarCase(t, Config{NavWiring: NavBoost}, nil,
			[]string{navviewSidebarTag, boosted, target, swap}, []string{"hx-get"})
	})
	t.Run("badge forces the own list", func(t *testing.T) {
		t.Parallel()
		navviewSidebarCase(t, Config{}, navviewBadge, []string{navviewBadgeMarker, navviewSidebarTag, primary}, nil)
	})
	t.Run("partial swap wires every row", func(t *testing.T) {
		t.Parallel()
		out := navviewSidebarCase(t, Config{NavWiring: NavPartialSwap}, nil, []string{navviewSidebarTag}, nil)
		if got := strings.Count(out, `hx-get=`); got != perRowHxG {
			t.Errorf("hx-get count = %d, want %d:\n%s", got, perRowHxG, out)
		}
	})
}

func navviewMobileCase(
	t *testing.T,
	mobile MobileNav,
	place DrawerTriggerPlacement,
	title string,
	trigger bool,
	want []string,
) {
	t.Helper()

	surfaces := NavSurfaces{DrawerTrigger: place, MobileTitle: title}
	shell := navviewBuild(t, Config{MobileNav: mobile, NavSurfaces: surfaces}, nil, nil)
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	view := shell.navigation(r, shell.plan(r))
	navviewCheck(t, navviewRender(t, view.mobile), "mobile", want, []string{navviewBoostAttr})
	if (view.trigger != nil) != trigger {
		t.Errorf("trigger set = %v, want %v", view.trigger != nil, trigger)
	}
	if inHeader := place == DrawerTriggerInHeader; view.triggerInHeader != inHeader {
		t.Errorf("triggerInHeader = %v, want %v", view.triggerInHeader, inHeader)
	}
}

func TestNavviewMobile(t *testing.T) {
	t.Parallel()

	const (
		above    = DrawerTriggerAboveHeader
		inHeader = DrawerTriggerInHeader
	)
	t.Run("drawer default title", func(t *testing.T) {
		t.Parallel()
		navviewMobileCase(t, MobileDrawer, above, "", true, []string{navviewDialogTag, "Navigation"})
	})
	t.Run("drawer custom title", func(t *testing.T) {
		t.Parallel()
		navviewMobileCase(t, MobileDrawer, above, "Menu", true, []string{"Menu"})
	})
	t.Run("drawer trigger in header", func(t *testing.T) {
		t.Parallel()
		navviewMobileCase(t, MobileDrawer, inHeader, "", false, []string{navviewDialogTag})
	})
	t.Run("rail", func(t *testing.T) {
		t.Parallel()
		navviewMobileCase(t, MobileRail, above, "", false, []string{navviewMobileNav})
	})
	t.Run("strip", func(t *testing.T) {
		t.Parallel()
		navviewMobileCase(t, MobileStrip, above, "", false, []string{navviewMobileNav})
	})
}

func TestNavviewPolicyClearsSurfaces(t *testing.T) {
	t.Parallel()

	withoutSurfaces := func(NavProjection) NavSelection { return NavSelection{} }
	shell := navviewBuild(t, Config{NavigationPolicy: withoutSurfaces, NavWiring: NavBoost}, nil, nil)
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	view := shell.navigation(r, shell.plan(r))
	if view.sidebar != nil || view.mobile != nil || view.trigger != nil {
		t.Errorf("cleared surfaces must be nil: %+v", view)
	}
	if shell.sidebarOutOfBand(r) != nil {
		t.Error("out-of-band sidebar must be nil without a sidebar")
	}
}

func TestNavviewSidebarOutOfBand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		wiring  NavWiring
		boosted bool
	}{{NavPlain, false}, {NavBoost, true}} {
		t.Run(fmt.Sprintf("wiring %d", tc.wiring), func(t *testing.T) {
			t.Parallel()

			shell := navviewBuild(t, Config{NavWiring: tc.wiring}, navviewBadge, nil)
			out := navviewRender(
				t,
				shell.sidebarOutOfBand(httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)),
			)
			want := []string{navviewSidebarTag, `hx-swap-oob="true"`, navviewBadgeMarker}
			notWant := []string{navviewBoostAttr}
			if tc.boosted {
				want, notWant = append(want, navviewBoostAttr), nil
			}
			navviewCheck(t, out, "out-of-band sidebar", want, notWant)
		})
	}
}
