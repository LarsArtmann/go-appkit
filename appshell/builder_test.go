package appshell

import (
	"net/http"
	"testing"

	"github.com/a-h/templ"
)

type testContributor struct {
	name  string
	mount func(*Builder)
}

func (c testContributor) Name() string { return c.name }

func (c testContributor) Mount(b *Builder) { c.mount(b) }

func TestBuilderRecords(t *testing.T) {
	t.Parallel()

	gate := func(*http.Request) Access { return AccessAllow }
	tests := []struct {
		name   string
		record func(b *Builder)
		owner  func(b *Builder) string
		count  func(b *Builder) int
		want   any
	}{
		{
			"section", func(b *Builder) { b.Section(Section{ID: "s"}) },
			func(b *Builder) string { return b.sections[0].owner }, func(b *Builder) int { return len(b.sections) },
			Section{ID: "s"},
		},
		{
			"gate", func(b *Builder) { b.Gate("g", gate) },
			func(b *Builder) string { return b.gates[0].owner }, func(b *Builder) int { return len(b.gates) }, gate,
		},
		{
			"nil gate",
			func(b *Builder) { b.Gate("g", func(*http.Request) Access { return AccessAllow }) },
			func(b *Builder) string { return b.gates[0].owner },
			func(b *Builder) int { return len(b.gates) },
			Gate(nil),
		},
		{
			"page", func(b *Builder) { b.Page(Page{ID: "p"}) },
			func(b *Builder) string { return b.pages[0].owner }, func(b *Builder) int { return len(b.pages) },
			Page{ID: "p"},
		},
		{
			"link", func(b *Builder) { b.Link(Link{ID: "l", Href: "/l"}) },
			func(b *Builder) string { return b.links[0].owner }, func(b *Builder) int { return len(b.links) },
			Link{ID: "l"},
		},
		{
			"slot", func(b *Builder) { b.Slot(SlotTail, SlotContribution{Order: 2}) },
			func(b *Builder) string { return b.slots[0].owner }, func(b *Builder) int { return len(b.slots) },
			SlotContribution{Order: 2},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			b := New(Config{})
			tc.record(b)
			if tc.count(b) != 1 {
				t.Fatalf("record count = %d, want 1", tc.count(b))
			}
			if got := tc.owner(b); got != attributionOwnerApp {
				t.Errorf("owner = %q, want %q", got, attributionOwnerApp)
			}
			tc.record(b)
			if tc.count(b) != 2 {
				t.Errorf("a duplicate was not recorded: count = %d, want 2", tc.count(b))
			}
		})
	}
}

func TestBuilderRecordOrder(t *testing.T) {
	t.Parallel()

	b := New(Config{})
	b.Section(Section{ID: "a"})
	b.Gate("g", func(*http.Request) Access { return AccessAllow })
	b.Page(Page{ID: "p"})
	b.Link(Link{ID: "l", Href: "/l"})
	b.Slot(SlotTail, SlotContribution{
		Render: func(*http.Request) (templ.Component, error) {
			return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
		},
	})
	b.Page(Page{ID: "q"})

	if got := b.sections[0].section.ID; got != "a" {
		t.Errorf("section = %q, want a", got)
	}
	if got := b.gates[0].name; got != "g" {
		t.Errorf("gate = %q, want g", got)
	}
	if got, want := b.pages[0].page.ID, PageID("p"); got != want {
		t.Errorf("page[0] = %q, want %q", got, want)
	}
	if got, want := b.pages[1].page.ID, PageID("q"); got != want {
		t.Errorf("page[1] = %q, want %q", got, want)
	}
	if got := b.links[0].link.ID; got != "l" {
		t.Errorf("link = %q, want l", got)
	}
	if got := b.slots[0].slot; got != SlotTail {
		t.Errorf("slot = %q, want %q", got, SlotTail)
	}
	if b.owner != attributionOwnerApp {
		t.Errorf("owner = %q, want %q", b.owner, attributionOwnerApp)
	}
}

func TestBuilderContribute(t *testing.T) {
	t.Parallel()

	t.Run("named", func(t *testing.T) {
		t.Parallel()

		b := New(Config{})
		b.Page(Page{ID: "before"})
		c := testContributor{name: "orders", mount: func(b *Builder) { b.Page(Page{ID: "inside"}) }}
		b.Contribute(c)
		b.Page(Page{ID: "after"})

		want := []string{attributionOwnerApp, "orders", attributionOwnerApp}
		if len(b.pages) != len(want) {
			t.Fatalf("pages = %d, want %d", len(b.pages), len(want))
		}
		for i, w := range want {
			if got := b.pages[i].owner; got != w {
				t.Errorf("pages[%d].owner = %q, want %q", i, got, w)
			}
		}
	})

	t.Run("unnamed", func(t *testing.T) {
		t.Parallel()

		b := New(Config{})
		b.Contribute(testContributor{mount: func(b *Builder) { b.Page(Page{ID: "x"}) }})
		if len(b.pages) != 1 || b.pages[0].owner != attributionOwnerUnnamed {
			t.Errorf("pages = %+v, want one record owned by %q", b.pages, attributionOwnerUnnamed)
		}
	})

	t.Run("panic restores owner", func(t *testing.T) {
		t.Parallel()

		b := New(Config{})
		panicked := false
		c := testContributor{name: "boom", mount: func(*Builder) { panic("mount failed") }}
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected the panic to propagate")
				}
				panicked = true
			}()
			b.Contribute(c)
		}()
		if !panicked {
			t.Fatal("the panic did not happen")
		}
		if b.owner != attributionOwnerApp {
			t.Errorf("owner = %q, want %q", b.owner, attributionOwnerApp)
		}
	})

	t.Run("nil", func(t *testing.T) {
		t.Parallel()

		b := New(Config{})
		b.Page(Page{ID: "p"})
		b.Contribute(nil)
		if len(b.pages) != 1 || b.owner != attributionOwnerApp {
			t.Errorf("nil contributor changed the builder: %+v", b)
		}
	})
}

func TestBuilderBuild(t *testing.T) {
	t.Parallel()

	b := New(Config{})
	b.Section(Section{ID: "s"})
	b.Gate("g", func(*http.Request) Access { return AccessAllow })
	b.Page(
		Page{
			ID:      "p",
			Pattern: "GET /p",
			Render: func(http.ResponseWriter, *http.Request) (templ.Component, error) {
				return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
			},
		},
	)
	b.Link(Link{ID: "l", Href: "/l"})
	b.Slot(SlotTail, SlotContribution{
		Render: func(*http.Request) (templ.Component, error) {
			return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
		},
	})
	before := []int{len(b.sections), len(b.gates), len(b.pages), len(b.links), len(b.slots)}

	shell, err := b.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if shell == nil {
		t.Fatal("shell is nil")
	}
	after := []int{len(b.sections), len(b.gates), len(b.pages), len(b.links), len(b.slots)}
	for i := range before {
		if after[i] != before[i] {
			t.Errorf("Build changed the records: before %v, after %v", before, after)

			break
		}
	}
	if b.pages[0].page.ID != "p" || b.pages[0].owner != attributionOwnerApp {
		t.Errorf("page record changed: %+v", b.pages[0])
	}

	again, err := b.Build()
	if err != nil {
		t.Fatalf("unexpected error on the second call: %v", err)
	}
	if again == nil {
		t.Fatal("the second shell is nil")
	}
}
