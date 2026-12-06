package appshell

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

type validatepagesMount struct {
	name  string
	mount func(*Builder)
}

func (m validatepagesMount) Name() string     { return m.name }
func (m validatepagesMount) Mount(b *Builder) { m.mount(b) }

func validatepagesRender(http.ResponseWriter, *http.Request) (templ.Component, error) {
	return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
}

const validatepagesListedHrefMessage = `app: page: a: a listed page needs an href: derive one from a "GET /path" pattern or set Page.Href`

func validatepagesPage(pattern string, mutators ...func(*Page)) Page {
	page := Page{ID: "a", Pattern: pattern, Render: validatepagesRender}
	for _, mutate := range mutators {
		mutate(&page)
	}

	return page
}

func TestPageProblems(t *testing.T) {
	t.Parallel()
	nav := func(section SectionID, alsoActive ...string) func(*Page) {
		return func(page *Page) { page.Nav = &NavEntry{Section: section, AlsoActive: alsoActive} }
	}
	tests := []struct {
		name  string
		mount func(*Builder)
		want  []string
	}{
		{
			"empty ID",
			func(b *Builder) { b.Page(Page{}) },
			[]string{
				`app: page: "": missing ID`,
				`app: page: "": nil render function`,
				`app: page: "": pattern "": is empty`,
			},
		},
		{
			"duplicate ID",
			func(b *Builder) { b.Page(validatepagesPage("GET /a")); b.Page(validatepagesPage("GET /b")) },
			[]string{"app: page: a: duplicate ID"},
		},
		{
			"nil render", func(b *Builder) { b.Page(Page{ID: "a", Pattern: "GET /a"}) },
			[]string{"app: page: a: nil render function"},
		},
		{
			"unknown gate",
			func(b *Builder) { b.Page(validatepagesPage("GET /a", func(page *Page) { page.Requires = "admin" })) },
			[]string{`app: page: a: unknown gate "admin"`},
		},
		{"recorded gate", func(b *Builder) {
			b.Gate("admin", nil)
			b.Page(validatepagesPage("GET /a", func(page *Page) { page.Requires = "admin" }))
		}, nil},
		{
			"unknown section", func(b *Builder) { b.Page(validatepagesPage("GET /a", nav("tools"))) },
			[]string{`app: page: a: unknown section "tools"`},
		},
		{
			"unknown icon",
			func(b *Builder) { b.Page(validatepagesPage("GET /a", func(page *Page) { page.Icon = "name" })) },
			[]string{`app: page: a: unknown icon "name"`},
		},
		{
			"bad pattern", func(b *Builder) { b.Page(validatepagesPage("GET //a")) },
			[]string{`app: page: a: pattern "GET //a": `},
		},
		{"empty Page.Href", func(b *Builder) {
			b.Page(validatepagesPage("GET /a", func(page *Page) { page.Href = func() string { return "" } }))
		}, []string{"app: page: a: Page.Href returns an empty href"}},
		{"relative Page.Href", func(b *Builder) {
			b.Page(validatepagesPage("GET /a", func(page *Page) { page.Href = func() string { return "console" } }))
		}, []string{`app: page: a: Page.Href must return a path starting with "/"`}},
		{
			"listed parametrized",
			func(b *Builder) { b.Page(validatepagesPage("GET /items/{id}", nav(""))) },
			[]string{validatepagesListedHrefMessage},
		},
		{"unlisted parametrized", func(b *Builder) { b.Page(validatepagesPage("GET /items/{id}")) }, nil},
		{
			"AlsoActive", func(b *Builder) { b.Page(validatepagesPage("GET /a", nav("", "console"))) },
			[]string{`app: page: a: AlsoActive "console" must start with "/"`},
		},
		{"CarryParams", func(b *Builder) {
			b.Page(validatepagesPage("GET /a", func(page *Page) { page.CarryParams = []string{"tag", ""} }))
		}, []string{"app: page: a: CarryParams contains an empty name"}},
		{"contributor", func(b *Builder) {
			b.Contribute(
				validatepagesMount{
					name:  "reports",
					mount: func(b *Builder) { b.Page(Page{ID: "a", Pattern: "GET /a"}) },
				},
			)
		}, []string{"reports: page: a: nil render function"}},
		{"three problems", func(b *Builder) {
			b.Page(
				validatepagesPage(
					"GET /a",
					nav("tools"),
					func(page *Page) { page.Requires = "admin"; page.Render = nil },
				),
			)
		}, []string{"app: page: a: nil render function", `app: page: a: unknown gate "admin"`, `app: page: a: unknown section "tools"`}},
		{"duplicate pattern", func(b *Builder) {
			b.Page(Page{ID: "one", Pattern: "GET /x", Render: validatepagesRender})
			b.Page(Page{ID: "two", Pattern: "GET /x", Render: validatepagesRender})
		}, []string{`app: page: two: duplicate pattern "GET /x" (first declared by page one)`}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := New(Config{})
			tc.mount(b)
			got := b.pageProblems(make(map[PageID]bool))
			if len(got) != len(tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)

				return
			}
			for index, want := range tc.want {
				if got[index] != want && (!strings.HasSuffix(want, ": ") || !strings.HasPrefix(got[index], want)) {
					t.Errorf("problem %d: got %q, want %q", index, got[index], want)
				}
			}
		})
	}
}

func TestHrefRules(t *testing.T) {
	t.Parallel()
	calls := 0
	b := New(Config{})
	b.Section(Section{ID: "main"})
	b.Page(Page{ID: "history", Pattern: "GET /history", Nav: &NavEntry{Section: "main"}, Render: validatepagesRender})
	b.Page(Page{
		ID: "bad", Pattern: "GET /items/{id}", Nav: &NavEntry{Section: "main"}, Render: validatepagesRender,
		Href: func() string {
			calls++

			return "x"
		},
	})
	b.Page(Page{
		ID: "wins", Pattern: "GET /other/{id}", Nav: &NavEntry{Section: "main"}, Render: validatepagesRender,
		Href: func() string {
			calls++

			return "/items"
		},
	})
	want := []string{`app: page: bad: Page.Href must return a path starting with "/"`}
	if got := b.pageProblems(make(map[PageID]bool)); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if calls != 2 {
		t.Errorf("Page.Href called %d times, want 2 (once per page)", calls)
	}
}

func TestLinkProblems(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		mount func(*Builder)
		want  []string
	}{
		{
			"empty ID",
			func(b *Builder) { b.Link(Link{}) },
			[]string{`app: link: "": missing ID`, `app: link: "": empty href`},
		},
		{
			"duplicate ID", func(b *Builder) { b.Link(Link{ID: "a", Href: "/"}); b.Link(Link{ID: "a", Href: "/"}) },
			[]string{"app: link: a: duplicate ID"},
		},
		{"empty href", func(b *Builder) { b.Link(Link{ID: "a"}) }, []string{"app: link: a: empty href"}},
		{
			"unknown gate", func(b *Builder) { b.Link(Link{ID: "a", Href: "/", Requires: "admin"}) },
			[]string{`app: link: a: unknown gate "admin"`},
		},
		{
			"unknown section", func(b *Builder) { b.Link(Link{ID: "a", Href: "/", Nav: &NavEntry{Section: "tools"}}) },
			[]string{`app: link: a: unknown section "tools"`},
		},
		{
			"unknown icon", func(b *Builder) { b.Link(Link{ID: "a", Href: "/", Icon: "name"}) },
			[]string{`app: link: a: unknown icon "name"`},
		},
		{"valid", func(b *Builder) { b.Link(Link{ID: "a", Href: "/"}) }, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := New(Config{})
			tc.mount(b)
			if got := b.linkProblems(make(map[PageID]bool)); !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDuplicateAcrossPageAndLink(t *testing.T) {
	t.Parallel()
	b := New(Config{})
	b.Page(Page{ID: "shared", Pattern: "GET /shared", Render: validatepagesRender})
	b.Link(Link{ID: "shared", Href: "/"})
	known := make(map[PageID]bool)
	if got, want := b.pageProblems(known), []string(nil); !slices.Equal(got, want) || !known["shared"] {
		t.Errorf("pages: got %q, want %q", got, want)
	}
	if got, want := b.linkProblems(known), []string{"app: link: shared: duplicate ID"}; !slices.Equal(got, want) {
		t.Errorf("links: got %q, want %q", got, want)
	}
}
