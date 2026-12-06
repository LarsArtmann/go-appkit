package appshell

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/templ-components/icons"
	"github.com/larsartmann/templ-components/navigation"
)

func navTestShell(policy func(NavProjection) NavSelection) *Shell {
	fixed := func(verdict Access) Gate { return func(*http.Request) Access { return verdict } }
	metas := map[PageID]PageMeta{
		"home": {
			ID:           "home",
			Title:        "Home",
			Href:         "/",
			Icon:         icons.Name("home"),
			Section:      "main",
			SectionLabel: "Main",
		},
		"items": {
			ID:           "items",
			Title:        "Items",
			Href:         "/items",
			Icon:         icons.Name("list"),
			Section:      "main",
			SectionLabel: "Main",
		},
		"secret": {ID: "secret", Title: "Secret", Href: "/secret", SectionLabel: "Hidden"},
		"admin":  {ID: "admin", Title: "Admin", Href: "/admin", Icon: icons.Name("shield")},
		"login":  {ID: "login", Title: "Login", Href: "/login"},
	}
	pages := map[PageID]*frozenPage{}
	for _, id := range []PageID{"home", "items", "secret", "admin"} {
		pages[id] = &frozenPage{page: Page{ID: id}, meta: metas[id]}
	}
	entries := []navEntry{
		{meta: metas["home"], nav: NavEntry{Label: "Start"}, requires: ""},
		{meta: metas["items"], nav: NavEntry{Label: "Items", AlsoActive: []string{"/archive"}}, carry: []string{"tag"}},
		{meta: metas["secret"], nav: NavEntry{Label: "Secret"}, requires: "hide"},
		{meta: metas["admin"], nav: NavEntry{Label: "Admin"}, requires: "lock"},
		{meta: metas["login"], nav: NavEntry{Label: "Sign in"}, requires: "lock"},
	}
	tables := shellTables{
		pages:   pages,
		metas:   metas,
		entries: entries,
		gates:   map[GateName]Gate{"hide": fixed(AccessHide), "lock": fixed(AccessLock)},
	}

	return newShell(Config{NavigationPolicy: policy}, tables)
}

func TestNavRows(t *testing.T) {
	t.Parallel()

	rows := navTestShell(
		nil,
	).rows(httptest.NewRequestWithContext(context.Background(), "GET", "/archive/x?tag=a&tag=b", nil))
	if len(rows) != 4 {
		t.Fatalf("got %d rows %+v, want 4", len(rows), rows)
	}
	ids := make([]PageID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.meta.ID)
	}
	if want := []PageID{"home", "items", "admin", "login"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	cases := []struct {
		name    string
		row     navRow
		locked  bool
		active  bool
		href    string
		section string
	}{
		{"home", rows[0], false, false, "/", "Main"},
		{"items via AlsoActive", rows[1], false, true, "/items?tag=a&tag=b", "Main"},
		{"locked page", rows[2], true, false, "/admin", ""},
		{"locked link", rows[3], false, false, "/login", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.row.meta.Locked != tc.locked || tc.row.meta.Active != tc.active {
				t.Errorf(
					"locked, active = %v, %v, want %v, %v",
					tc.row.meta.Locked,
					tc.row.meta.Active,
					tc.locked,
					tc.active,
				)
			}
			if tc.row.href != tc.href || tc.row.meta.SectionLabel != tc.section {
				t.Errorf(
					"href, section = %q, %q, want %q, %q",
					tc.row.href,
					tc.row.meta.SectionLabel,
					tc.href,
					tc.section,
				)
			}
		})
	}
}

func TestNavPlan(t *testing.T) {
	t.Parallel()

	var seenOrder strings.Builder
	probe := func(p NavProjection) NavSelection {
		for _, meta := range p.Rows {
			seenOrder.WriteString(string(meta.ID))
			seenOrder.WriteString(",")
		}

		return NavSelection{Rows: []PageID{"home", "ghost", "admin"}, Mobile: false, Sidebar: true}
	}
	tests := []struct {
		name            string
		policy          func(NavProjection) NavSelection
		wantIDs         []PageID
		sidebar, mobile bool
	}{
		{"no policy keeps all", nil, []PageID{"home", "items", "admin", "login"}, true, true},
		{"policy subset", probe, []PageID{"home", "admin"}, true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			plan := navTestShell(tc.policy).plan(httptest.NewRequestWithContext(context.Background(), "GET", "/", nil))
			var ids []PageID
			for _, row := range plan.rows {
				ids = append(ids, row.meta.ID)
			}
			if !slices.Equal(ids, tc.wantIDs) {
				t.Errorf("ids = %v, want %v", ids, tc.wantIDs)
			}
			if plan.sidebar != tc.sidebar || plan.mobile != tc.mobile {
				t.Errorf("sidebar, mobile = %v, %v, want %v, %v", plan.sidebar, plan.mobile, tc.sidebar, tc.mobile)
			}
			if tc.policy != nil && seenOrder.String() != "home,items,admin,login," {
				t.Errorf("policy saw %q", seenOrder.String())
			}
		})
	}
}

func TestShellNav(t *testing.T) {
	t.Parallel()

	shell := navTestShell(nil)
	first := shell.Nav(httptest.NewRequestWithContext(context.Background(), "GET", "/items?tag=a&tag=b", nil))
	second := shell.Nav(httptest.NewRequestWithContext(context.Background(), "GET", "/items", nil))
	want := []navigation.SidebarNavItem{
		{Label: "Start", Href: "/", Icon: icons.Name("home"), Section: "Main"},
		{Label: "Items", Href: "/items?tag=a&tag=b", Icon: icons.Name("list"), Active: true, Section: "Main"},
		{Label: "Admin", Href: "/admin", Icon: icons.Name("shield")},
		{Label: "Sign in", Href: "/login"},
	}
	if !slices.Equal(first, want) {
		t.Errorf("Nav = %+v, want %+v", first, want)
	}
	if first[1].Href != "/items?tag=a&tag=b" || second[1].Href != "/items" {
		t.Errorf("carry differs: %q vs %q", first[1].Href, second[1].Href)
	}
	first[0].Label = "mutated"
	again := shell.Nav(httptest.NewRequestWithContext(context.Background(), "GET", "/", nil))
	if again[0].Label != "Start" {
		t.Errorf("mutation leaked: %+v", again[0])
	}
}
