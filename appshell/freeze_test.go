package appshell

import (
	"net/http"
	"slices"
	"testing"
)

func TestFreeze(t *testing.T) {
	t.Parallel()

	t.Run("pages in record order and by ID", func(t *testing.T) {
		t.Parallel()
		freezeCheckPageOrder(t)
	})
	t.Run("href derivation", func(t *testing.T) {
		t.Parallel()
		freezeCheckPageMeta(t)
	})
	t.Run("nav label, section label and order", func(t *testing.T) {
		t.Parallel()
		freezeCheckNavEntry(t)
	})
	t.Run("entries sorted with pages then links and stable ties", func(t *testing.T) {
		t.Parallel()
		freezeCheckEntrySort(t)
	})
	t.Run("no sort needed keeps pages then links", func(t *testing.T) {
		t.Parallel()
		freezeCheckUnsortedEntries(t)
	})
	t.Run("clones", func(t *testing.T) {
		t.Parallel()
		freezeCheckClones(t)
	})
	t.Run("slots and assets", func(t *testing.T) {
		t.Parallel()
		tables, declared := freezeSlotTables()
		freezeCheckSlots(t, tables, declared)
		freezeCheckAssets(t, tables)
	})
	t.Run("sections and gates", func(t *testing.T) {
		t.Parallel()
		freezeCheckSections(t)
		freezeCheckGates(t)
	})
}

func TestFreezeEntryOrder(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		build func(b *Builder)
		want  []PageID
	}{
		{
			name: "nav order inside a section",
			build: func(b *Builder) {
				b.Section(Section{ID: "s", Label: "S", Order: 1})
				b.Page(Page{ID: "second", Pattern: "GET /2", Title: "2", Nav: &NavEntry{Section: "s", Order: 2}})
				b.Page(Page{ID: "first", Pattern: "GET /1", Title: "1", Nav: &NavEntry{Section: "s", Order: 1}})
				b.Link(Link{ID: "zero", Href: "/0", Title: "0", Nav: &NavEntry{Section: "s", Order: 0}})
			},
			want: []PageID{"zero", "first", "second"},
		},
		{
			name: "ungrouped rows sort by nav order too",
			build: func(b *Builder) {
				b.Page(Page{ID: "b", Pattern: "GET /b", Title: "b", Nav: &NavEntry{Order: 3}})
				b.Page(Page{ID: "a", Pattern: "GET /a", Title: "a", Nav: &NavEntry{Order: 3}})
				b.Link(Link{ID: "c", Href: "/c", Title: "c", Nav: &NavEntry{Order: 1}})
			},
			want: []PageID{"c", "b", "a"},
		},
		{
			name: "equal orders keep record order",
			build: func(b *Builder) {
				b.Section(Section{ID: "s", Label: "S", Order: 1})
				b.Page(Page{ID: "p1", Pattern: "GET /1", Title: "1", Nav: &NavEntry{Section: "s", Order: 5}})
				b.Page(Page{ID: "p2", Pattern: "GET /2", Title: "2", Nav: &NavEntry{Section: "s", Order: 5}})
				b.Link(Link{ID: "l1", Href: "/l1", Title: "l1", Nav: &NavEntry{Section: "s", Order: 5}})
			},
			want: []PageID{"p1", "p2", "l1"},
		},
		{
			name: "section order wins over nav order",
			build: func(b *Builder) {
				b.Section(Section{ID: "late", Label: "L", Order: 9})
				b.Page(Page{ID: "late", Pattern: "GET /l", Title: "l", Nav: &NavEntry{Section: "late", Order: 1}})
				b.Page(Page{ID: "early", Pattern: "GET /e", Title: "e", Nav: &NavEntry{Order: 100}})
			},
			want: []PageID{"early", "late"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := New(Config{})
			tc.build(b)
			freezeCheckEntryOrder(t, b.freeze().entries, tc.want)
		})
	}
}

func freezeCheckPageOrder(t *testing.T) {
	t.Helper()

	b := New(Config{})
	b.Page(Page{ID: "b", Pattern: "GET /b", Title: "B"})
	b.Page(Page{ID: "a", Pattern: "GET /a", Title: "A"})
	tables := b.freeze()
	if len(tables.order) != 2 || tables.order[0].meta.ID != "b" || tables.order[1].meta.ID != "a" {
		t.Fatalf("order = %v", tables.order)
	}
	if tables.pages["a"] != tables.order[1] || tables.pages["b"] != tables.order[0] {
		t.Fatalf("pages map disagrees with order")
	}
	if tables.order[0].meta.Active || tables.order[0].meta.Locked {
		t.Fatalf("Active and Locked must stay false")
	}
	if tables.order[0].page.Pattern != "GET /b" {
		t.Fatalf("page lost")
	}
}

func freezeCheckPageMeta(t *testing.T) {
	t.Helper()

	cases := []struct {
		name    string
		pattern string
		href    string
	}{
		{name: "literal", pattern: "GET /history", href: "/history"},
		{name: "root anchor", pattern: "GET /{$}", href: "/"},
		{name: "post", pattern: "POST /items", href: ""},
		{name: "parametrized", pattern: "GET /items/{id}", href: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := New(Config{})
			b.Page(Page{ID: "p", Pattern: tc.pattern, Title: "P"})
			tables := b.freeze()
			if got := tables.pages["p"].meta.Href; got != tc.href {
				t.Fatalf("Href = %q, want %q", got, tc.href)
			}
			if got := tables.metas["p"].Href; got != tc.href {
				t.Fatalf("metas Href = %q, want %q", got, tc.href)
			}
		})
	}
	t.Run("Href function wins", func(t *testing.T) {
		t.Parallel()
		b := New(Config{})
		b.Page(Page{ID: "p", Pattern: "GET /history", Title: "P", Href: func() string { return "/other" }})
		if got := b.freeze().pages["p"].meta.Href; got != "/other" {
			t.Fatalf("Href = %q, want /other", got)
		}
	})
}

func freezeCheckNavEntry(t *testing.T) {
	t.Helper()

	b := New(Config{})
	b.Section(Section{ID: "s", Label: "Settings", Order: 5})
	b.Page(Page{ID: "p", Pattern: "GET /p", Title: "Title", Nav: &NavEntry{Section: "s", Order: 7}})
	b.Page(Page{ID: "q", Pattern: "GET /q", Title: "Q", Nav: &NavEntry{Label: "Kept", Section: "none", Order: 2}})
	b.Page(Page{ID: "d", Pattern: "GET /d", Title: "Detail", Nav: &NavEntry{Order: 3}})
	tables := b.freeze()
	first, second, third := tables.entries[0], tables.entries[1], tables.entries[2]
	if first.meta.ID != "q" || second.meta.ID != "d" || third.meta.ID != "p" {
		t.Fatalf("entries = %v", freezeEntryIDs(tables.entries))
	}
	if first.nav.Label != "Kept" || second.nav.Label != "Detail" || third.nav.Label != "Title" {
		t.Fatalf("labels = %q %q %q", first.nav.Label, second.nav.Label, third.nav.Label)
	}
	if third.meta.SectionLabel != "Settings" || third.meta.Order != 7 || third.meta.Section != "s" {
		t.Fatalf("meta = %+v", third.meta)
	}
	if third.nav.Order != 7 {
		t.Fatalf("nav.Order = %d", third.nav.Order)
	}
	if second.meta.SectionLabel != "" || first.meta.SectionLabel != "" {
		t.Fatalf("section labels = %q %q", first.meta.SectionLabel, second.meta.SectionLabel)
	}
	if tables.metas["p"].SectionLabel != "Settings" || tables.metas["d"].Order != 3 {
		t.Fatalf("metas = %+v", tables.metas)
	}
}

func freezeCheckClones(t *testing.T) {
	t.Helper()

	also := []string{"/p"}
	carry := []string{"tag"}
	nav := &NavEntry{Section: "s", Order: 1, AlsoActive: also}
	b := New(Config{})
	b.Page(Page{ID: "p", Pattern: "GET /p", Title: "p", Nav: nav, CarryParams: carry, Requires: "gate"})
	b.Page(Page{ID: "n", Pattern: "GET /n", Title: "n", Nav: &NavEntry{}})
	b.Link(Link{ID: "l", Href: "/l", Title: "l", Nav: &NavEntry{AlsoActive: []string{"/l"}}, Requires: "lg"})
	tables := b.freeze()
	also[0] = "/changed"
	carry[0] = "changed"
	b.pages[0].page.CarryParams[0] = "changed-too"
	b.pages[0].page.Nav.AlsoActive[0] = "/changed-too"
	freezeCheckEntryOrder(t, tables.entries, []PageID{"n", "l", "p"})
	entry := tables.entries[2]
	if entry.nav.AlsoActive[0] != "/p" || entry.carry[0] != "tag" {
		t.Fatalf("entry aliases the page: %+v", entry)
	}
	if entry.requires != "gate" || tables.entries[1].requires != "lg" || tables.entries[1].carry != nil {
		t.Fatalf(
			"requires = %q, %q; link carry = %v",
			entry.requires,
			tables.entries[1].requires,
			tables.entries[1].carry,
		)
	}
	if tables.entries[0].carry != nil || tables.pages["p"].page.CarryParams[0] != "tag" {
		t.Fatalf("frozen page carry = %v", tables.pages["p"].page.CarryParams)
	}
}

func freezeSlotTables() (shellTables, []Asset) {
	assets := []Asset{{URL: "/c.js"}, {URL: "/a.js"}}
	b := New(Config{})
	b.Slot(SlotFooter, SlotContribution{Order: 5, Assets: assets})
	b.Slot(SlotTail, SlotContribution{Order: 1, Assets: []Asset{{URL: "/t.js"}}})
	b.Slot(
		SlotFooter,
		SlotContribution{Order: 2, Assets: []Asset{{URL: "/b.js"}, {URL: "/a.js", Kind: AssetStylesheet}}},
	)
	b.Slot(SlotFooter, SlotContribution{Order: 2, Assets: []Asset{{URL: "/d.js"}}})

	return b.freeze(), assets
}

func freezeCheckSlots(t *testing.T, tables shellTables, declared []Asset) {
	t.Helper()

	declared[0] = Asset{URL: "/changed"}
	footer := tables.slots[SlotFooter]
	if len(footer) != 3 || footer[0].Order != 2 || footer[1].Order != 2 || footer[2].Order != 5 {
		t.Fatalf("footer = %+v", footer)
	}
	if footer[0].Assets[0].URL != "/b.js" || footer[1].Assets[0].URL != "/d.js" ||
		footer[2].Assets[0].URL != "/c.js" {
		t.Fatalf("footer assets = %+v", footer)
	}
}

func freezeCheckAssets(t *testing.T, tables shellTables) {
	t.Helper()

	want := []string{"/b.js", "/a.js", "/d.js", "/c.js", "/t.js"}
	got := make([]string, 0, len(tables.assets))
	for _, asset := range tables.assets {
		got = append(got, asset.URL)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("assets = %v, want %v", got, want)
	}
	if tables.assets[1].Kind != AssetStylesheet {
		t.Fatalf("the first declaration of a URL must win")
	}
}

func freezeCheckSections(t *testing.T) {
	t.Helper()

	b := New(Config{})
	b.Section(Section{ID: "s", Label: "First"})
	b.Section(Section{ID: "s", Label: "Second"})
	b.Section(Section{ID: "t", Label: "T"})
	tables := b.freeze()
	if len(tables.sections) != 2 || tables.sections["s"].Label != "Second" || tables.sections["t"].Label != "T" {
		t.Fatalf("sections = %+v", tables.sections)
	}
}

func freezeCheckGates(t *testing.T) {
	t.Helper()

	b := New(Config{})
	b.Gate("g", nil)
	b.Gate("g", func(*http.Request) Access { return AccessAllow })
	tables := b.freeze()
	if len(tables.gates) != 1 || tables.gates["g"] == nil {
		t.Fatalf("gates = %+v", tables.gates)
	}
}
