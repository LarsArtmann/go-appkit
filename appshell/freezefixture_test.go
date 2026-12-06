package appshell

import (
	"slices"
	"testing"
)

func freezeEntryIDs(entries []navEntry) []PageID {
	ids := make([]PageID, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.meta.ID)
	}

	return ids
}

func freezeCheckEntryOrder(t *testing.T, entries []navEntry, want []PageID) {
	t.Helper()

	got := freezeEntryIDs(entries)
	if !slices.Equal(got, want) {
		t.Fatalf("entries = %v, want %v", got, want)
	}
}

func freezeCheckEntrySort(t *testing.T) {
	t.Helper()

	b := New(Config{})
	b.Section(Section{ID: "z", Label: "Z", Order: 10})
	b.Section(Section{ID: "a", Label: "A", Order: 1})
	b.Page(Page{ID: "p-ungrouped-1", Pattern: "GET /1", Title: "1", Nav: &NavEntry{Order: 1}})
	b.Page(Page{ID: "p-z", Pattern: "GET /z", Title: "z", Nav: &NavEntry{Section: "z", Order: 1}})
	b.Page(Page{ID: "p-a-tie-1", Pattern: "GET /t1", Title: "t1", Nav: &NavEntry{Section: "a", Order: 4}})
	b.Page(Page{ID: "p-a-tie-2", Pattern: "GET /t2", Title: "t2", Nav: &NavEntry{Section: "a", Order: 4}})
	b.Page(Page{ID: "p-hidden", Pattern: "GET /h", Title: "h"})
	b.Link(Link{ID: "l-ungrouped", Href: "/l", Title: "l", Nav: &NavEntry{Order: 9}})
	b.Link(Link{ID: "l-a-tie-3", Href: "/l3", Title: "l3", Nav: &NavEntry{Section: "a", Order: 4}})
	b.Link(Link{ID: "l-hidden", Href: "/lh", Title: "lh"})
	tables := b.freeze()
	want := []PageID{"p-ungrouped-1", "l-ungrouped", "p-a-tie-1", "p-a-tie-2", "l-a-tie-3", "p-z"}
	freezeCheckEntryOrder(t, tables.entries, want)
	if len(tables.pages) != 5 || tables.pages["l-ungrouped"] != nil {
		t.Fatalf("links must not be pages")
	}
	if got := tables.metas["l-a-tie-3"]; got.Href != "/l3" || got.SectionLabel != "A" || got.Order != 4 {
		t.Fatalf("link meta = %+v", got)
	}
}

func freezeCheckUnsortedEntries(t *testing.T) {
	t.Helper()

	b := New(Config{})
	b.Link(Link{ID: "l", Href: "/l", Title: "l", Nav: &NavEntry{}})
	b.Page(Page{ID: "p", Pattern: "GET /p", Title: "p", Nav: &NavEntry{}})
	freezeCheckEntryOrder(t, b.freeze().entries, []PageID{"p", "l"})
}
