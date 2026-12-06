package appshell

import (
	"net/http"
	"slices"

	"github.com/larsartmann/templ-components/navigation"
)

// navRow is one navigation row projected for a request.
type navRow struct {
	meta  PageMeta
	href  string
	label string
}

// navPlan is the navigation of one request: the rows that render and the surfaces that show them.
type navPlan struct {
	rows    []navRow
	sidebar bool
	mobile  bool
}

// rows projects the frozen tables for the request: every listed entry in order, gate-filtered,
// with the active row and the carried query parameters decided.
func (s *Shell) rows(r *http.Request) []navRow {
	projected := make([]navRow, 0, len(s.tables.entries))
	for _, entry := range s.tables.entries {
		verdict := s.access(entry.requires, r)
		if verdict == AccessHide {
			continue
		}

		meta := entry.meta
		_, isPage := s.tables.pages[entry.meta.ID]
		meta.Locked = isPage && verdict == AccessLock
		meta.Active = activeAt(meta.Href, entry.nav.AlsoActive, r.URL.Path)
		projected = append(projected, navRow{
			meta:  meta,
			href:  carryHref(meta.Href, r.URL.Query(), entry.carry),
			label: entry.nav.Label,
		})
	}

	return projected
}

// plan decides the navigation of the request through the app's NavigationPolicy.
func (s *Shell) plan(r *http.Request) navPlan {
	projected := s.rows(r)

	metas := make([]PageMeta, 0, len(projected))
	for _, row := range projected {
		metas = append(metas, row.meta)
	}

	projection := NavProjection{Request: r, Rows: metas, Sidebar: true, Mobile: true, Palette: false}

	if s.cfg.NavigationPolicy == nil {
		return navPlan{rows: projected, sidebar: true, mobile: true}
	}

	selection := s.cfg.NavigationPolicy(projection)

	return navPlan{rows: selectedRows(projected, selection.Rows), sidebar: selection.Sidebar, mobile: selection.Mobile}
}

// selectedRows keeps the rows whose ID the selection lists; a nil selection keeps every row.
func selectedRows(projected []navRow, ids []PageID) []navRow {
	if ids == nil {
		return projected
	}

	kept := make([]navRow, 0, len(projected))
	for _, row := range projected {
		if slices.Contains(ids, row.meta.ID) {
			kept = append(kept, row)
		}
	}

	return kept
}

// Nav returns the sidebar items of the request's navigation plan, in projection order.
func (s *Shell) Nav(r *http.Request) []navigation.SidebarNavItem {
	plan := s.plan(r)

	items := make([]navigation.SidebarNavItem, 0, len(plan.rows))
	for _, row := range plan.rows {
		items = append(items, navigation.SidebarNavItem{
			Label:   row.label,
			Href:    row.href,
			Icon:    row.meta.Icon,
			Active:  row.meta.Active,
			Section: row.meta.SectionLabel,
		})
	}

	return items
}
