package appshell

import (
	"cmp"
	"slices"
)

// ungroupedSectionOrder is the section order an ungrouped navigation entry sorts by.
const ungroupedSectionOrder = 0

// freeze turns the recorded declarations into the shellTables a Shell reads. It
// validates nothing: every record is taken as Build already accepted it. Every
// map and slice is freshly allocated and no slice aliases a recorded Page,
// NavEntry or SlotContribution, so a caller mutating its own slices afterwards
// cannot change the shell.
func (b *Builder) freeze() shellTables {
	sections := freezeSections(b.sections)
	//nolint:exhaustruct_v5 // entries, slots and assets are filled in by the loops below.
	tables := shellTables{
		pages:    make(map[PageID]*frozenPage, len(b.pages)),
		order:    make([]*frozenPage, 0, len(b.pages)),
		metas:    make(map[PageID]PageMeta, len(b.pages)+len(b.links)),
		sections: sections,
		gates:    freezeGates(b.gates),
	}

	for _, decl := range b.pages {
		frozen := freezePage(decl.page, sections)
		tables.pages[frozen.meta.ID] = frozen
		tables.order = append(tables.order, frozen)
		tables.metas[frozen.meta.ID] = frozen.meta
	}

	for _, decl := range b.links {
		meta := linkMeta(decl.link, sections)
		tables.metas[meta.ID] = meta
	}

	tables.entries = freezeEntries(b.pages, b.links, sections)
	tables.slots = freezeSlots(b.slots)
	tables.assets = freezeAssets(tables.slots, slotOrder(b.slots))

	return tables
}

// freezeSections maps the declared sections by ID; a later duplicate overwrites an earlier one.
func freezeSections(decls []sectionDecl) map[SectionID]Section {
	sections := make(map[SectionID]Section, len(decls))
	for _, decl := range decls {
		sections[decl.section.ID] = decl.section
	}

	return sections
}

// freezeGates maps the declared gates by name; a later duplicate overwrites an earlier one.
func freezeGates(decls []gateDecl) map[GateName]Gate {
	gates := make(map[GateName]Gate, len(decls))
	for _, decl := range decls {
		gates[decl.name] = decl.gate
	}

	return gates
}

// freezePage freezes one served page with the metadata derived from it; its carried parameters are cloned.
func freezePage(page Page, sections map[SectionID]Section) *frozenPage {
	page.CarryParams = slices.Clone(page.CarryParams)

	return &frozenPage{page: page, meta: pageMeta(page, sections)}
}

// pageMeta is the frozen metadata of a page: Href is the Href function's value when it is set, otherwise the href derived from a literal pattern (empty when not derivable); Section and Order come from the nav entry.
func pageMeta(page Page, sections map[SectionID]Section) PageMeta {
	//nolint:exhaustruct_v5 // Active and Locked are per-request state that stays zero here.
	meta := PageMeta{
		ID:          page.ID,
		Title:       page.Title,
		Description: page.Description,
		Icon:        page.Icon,
		Href:        pageHref(page),
	}

	return applyNavEntry(meta, page.Nav, sections)
}

// pageHref is the page's navigation href: the Href function always wins over the derived literal href.
func pageHref(page Page) string {
	if page.Href != nil {
		return page.Href()
	}

	href, _ := literalHref(page.Pattern)

	return href
}

// linkMeta is the frozen metadata of a link; Section and Order come from the nav entry.
func linkMeta(link Link, sections map[SectionID]Section) PageMeta {
	//nolint:exhaustruct_v5 // Active and Locked are per-request state that stays zero here.
	meta := PageMeta{ID: link.ID, Title: link.Title, Description: link.Description, Icon: link.Icon, Href: link.Href}

	return applyNavEntry(meta, link.Nav, sections)
}

// applyNavEntry completes the metadata with the nav entry's section and order and with the label of that section.
func applyNavEntry(meta PageMeta, nav *NavEntry, sections map[SectionID]Section) PageMeta {
	if nav != nil {
		meta.Section = nav.Section
		meta.Order = nav.Order
	}

	meta.SectionLabel = sectionLabel(sections, meta.Section)

	return meta
}

// sectionLabel is the label of the declared section with the given ID, empty when there is none.
func sectionLabel(sections map[SectionID]Section, id SectionID) string {
	return sections[id].Label
}

// freezeEntries freezes every listed page in record order followed by every listed link in record order, then sorts the entries stably by section order, then by the nav entry's Order inside a section: an ungrouped entry sorts as a section with order 0, a grouped one by its section's declared Order, and ties keep the current order.
func freezeEntries(pages []pageDecl, links []linkDecl, sections map[SectionID]Section) []navEntry {
	entries := make([]navEntry, 0, len(pages)+len(links))
	for _, decl := range pages {
		if decl.page.Nav == nil {
			continue
		}

		entries = append(entries, navEntry{
			meta:     pageMeta(decl.page, sections),
			nav:      frozenNav(*decl.page.Nav, decl.page.Title),
			requires: decl.page.Requires,
			carry:    slices.Clone(decl.page.CarryParams),
		})
	}

	for _, decl := range links {
		if decl.link.Nav == nil {
			continue
		}

		entries = append(
			entries,
			//nolint:exhaustruct_v5 // carry stays nil: a link carries no parameters.
			navEntry{
				meta:     linkMeta(decl.link, sections),
				nav:      frozenNav(*decl.link.Nav, decl.link.Title),
				requires: decl.link.Requires,
			},
		)
	}

	slices.SortStableFunc(entries, compareEntries(sections))

	return entries
}

// compareEntries orders navigation entries by the declared Order of their section (an ungrouped entry sorts as 0), then by the nav entry's Order inside that section; equal orders compare equal so the stable sort keeps the record order.
func compareEntries(sections map[SectionID]Section) func(a, b navEntry) int {
	return func(a, b navEntry) int {
		if bySection := entrySectionOrder(
			a.meta.Section,
			sections,
		) - entrySectionOrder(
			b.meta.Section,
			sections,
		); bySection != 0 {
			return bySection
		}

		return a.nav.Order - b.nav.Order
	}
}

// frozenNav is the nav entry with its label defaulted to the given title when empty and its AlsoActive slice cloned.
func frozenNav(nav NavEntry, title string) NavEntry {
	if nav.Label == "" {
		nav.Label = title
	}

	nav.AlsoActive = slices.Clone(nav.AlsoActive)

	return nav
}

// entrySectionOrder is the sort key of a navigation entry: the declared Order of its section, 0 when ungrouped or undeclared.
func entrySectionOrder(section SectionID, sections map[SectionID]Section) int {
	if section == "" {
		return ungroupedSectionOrder
	}

	return sections[section].Order
}

// freezeSlots maps every slot to its contributions sorted stably by Order (ties keep record order), with the asset slices cloned.
func freezeSlots(decls []slotDecl) map[Slot][]SlotContribution {
	slots := make(map[Slot][]SlotContribution, len(decls))
	for _, decl := range decls {
		contribution := decl.contribution
		contribution.Assets = slices.Clone(contribution.Assets)
		slots[decl.slot] = append(slots[decl.slot], contribution)
	}

	for _, contributions := range slots {
		slices.SortStableFunc(contributions, func(a, b SlotContribution) int { return cmp.Compare(a.Order, b.Order) })
	}

	return slots
}

// slotOrder lists the slots in the order they were first recorded.
func slotOrder(decls []slotDecl) []Slot {
	var order []Slot
	for _, decl := range decls {
		if !slices.Contains(order, decl.slot) {
			order = append(order, decl.slot)
		}
	}

	return order
}

// freezeAssets collects the assets of every contribution in slot order then contribution order, keeping the first declaration of every URL.
func freezeAssets(slots map[Slot][]SlotContribution, order []Slot) []Asset {
	assets := make([]Asset, 0)
	seen := make(map[string]bool)

	for _, id := range order {
		for _, contribution := range slots[id] {
			for _, asset := range contribution.Assets {
				if seen[asset.URL] {
					continue
				}

				seen[asset.URL] = true
				assets = append(assets, asset)
			}
		}
	}

	return assets
}
