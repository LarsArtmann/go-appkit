package appshell

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils"
)

const (
	sidebarIDSuffix     = "-sidebar"
	mobileIDSuffix      = "-mobile-nav"
	sidebarLabelDefault = "Primary"
	mobileLabelDefault  = "Mobile navigation"
	mobileTitleDefault  = "Navigation"
)

// Attribute names of the htmx wiring the navigation surfaces carry.
const (
	attrBoost     = "hx-boost"
	attrTarget    = "hx-target"
	attrSwap      = "hx-swap"
	attrSwapOOB   = "hx-swap-oob"
	boostSwapMode = "outerHTML"
)

// navigationView is what the frame and the header bar render of the navigation: the
// sidebar, the mobile navigation and the drawer trigger. A nil component renders nothing.
type navigationView struct {
	sidebar templ.Component
	mobile  templ.Component
	trigger templ.Component
	// triggerInHeader reports that the drawer trigger sits inside the header bar.
	triggerInHeader bool
}

// listOptions are the id, the accessible label and the extra attributes of one list.
type listOptions struct {
	id    string
	label string
	attrs templ.Attributes
}

// sidebarID returns the id of the sidebar element.
func (s *Shell) sidebarID() string {
	return s.contentID + sidebarIDSuffix
}

// mobileID returns the id of the mobile navigation's drawer dialog.
func (s *Shell) mobileID() string {
	return s.contentID + mobileIDSuffix
}

// navigation builds the sidebar, the mobile navigation and the drawer trigger of the
// request's plan. A surface the plan leaves out is a nil component.
func (s *Shell) navigation(r *http.Request, plan navPlan) navigationView {
	view := navigationView{
		sidebar:         nil,
		mobile:          nil,
		trigger:         nil,
		triggerInHeader: s.cfg.NavSurfaces.DrawerTrigger == DrawerTriggerInHeader,
	}
	if plan.sidebar {
		view.sidebar = s.list(r, plan, listOptions{
			id:    s.sidebarID(),
			label: s.sidebarLabel(),
			attrs: s.boostAttrs(),
		})
	}

	if plan.mobile {
		view.mobile, view.trigger = s.mobileNavigation(r, plan, view.triggerInHeader)
	}

	return view
}

// mobileNavigation builds the mobile navigation in the shape Config.MobileNav names and
// the drawer trigger that belongs to it (nil for the rail, the strip and a header trigger).
func (s *Shell) mobileNavigation(r *http.Request, plan navPlan, inHeader bool) (templ.Component, templ.Component) {
	surfaces := s.cfg.NavSurfaces
	switch s.cfg.MobileNav {
	case MobileDrawer:
		var trigger templ.Component
		if !inHeader {
			trigger = triggerButton(s.mobileID())
		}

		return mobileDrawer(mobileDrawerProps{
			ID:      s.mobileID(),
			Title:   s.mobileTitle(),
			Nonce:   s.nonce(r),
			Trigger: trigger,
			Brand:   surfaces.MobileBrand,
			List: s.list(r, plan, listOptions{
				id:    "",
				label: mobileLabelDefault,
				attrs: nil,
			}),
			Footer: surfaces.MobileFooter,
		}), trigger
	case MobileRail:
		return mobileNav(mobileNavProps{
			Label:  mobileLabelDefault,
			Class:  mobileRailClass,
			Brand:  surfaces.MobileBrand,
			List:   s.mobileOwnList(r, plan, ownListRail),
			Footer: surfaces.MobileFooter,
		}), nil
	case MobileStrip:
		return mobileNav(mobileNavProps{
			Label:  mobileLabelDefault,
			Class:  mobileStripClass,
			Brand:  surfaces.MobileBrand,
			List:   s.mobileOwnList(r, plan, ownListHorizontal),
			Footer: surfaces.MobileFooter,
		}), nil
	default:
		return mobileNav(mobileNavProps{
			Label:  mobileLabelDefault,
			Class:  mobileStripClass,
			Brand:  surfaces.MobileBrand,
			List:   s.mobileOwnList(r, plan, ownListHorizontal),
			Footer: surfaces.MobileFooter,
		}), nil
	}
}

// mobileOwnList returns the shell's own list over every row of the plan in the given
// mobile orientation, without an id, a brand and a footer.
func (s *Shell) mobileOwnList(r *http.Request, plan navPlan, orientation ownListOrientation) templ.Component {
	//nolint:exhaustruct_v5 // ID, Class, Brand and Footer stay empty: the mobile surface hosts them itself.
	return ownList(ownListProps{
		Label:       mobileLabelDefault,
		Orientation: orientation,
		ContentID:   s.contentID,
		NavWiring:   s.cfg.NavWiring,
		Rows:        s.ownRows(r, plan),
	})
}

// sidebarLabel returns the sidebar's accessible label: the knob, else the built-in label.
func (s *Shell) sidebarLabel() string {
	if s.cfg.NavSurfaces.SidebarAriaLabel != "" {
		return s.cfg.NavSurfaces.SidebarAriaLabel
	}

	return sidebarLabelDefault
}

// mobileTitle returns the mobile drawer's title: the knob, else the built-in title.
func (s *Shell) mobileTitle() string {
	if s.cfg.NavSurfaces.MobileTitle != "" {
		return s.cfg.NavSurfaces.MobileTitle
	}

	return mobileTitleDefault
}

// boostAttrs returns the htmx attributes of the sidebar under NavBoost, else nil.
func (s *Shell) boostAttrs() templ.Attributes {
	if s.cfg.NavWiring != NavBoost {
		return nil
	}

	return templ.Attributes{
		attrBoost:  "true",
		attrTarget: "#" + s.contentID,
		attrSwap:   boostSwapMode,
	}
}

// list renders the rows of the plan: the library's sidebar navigation, or the shell's
// own list when a row has a badge or the wiring is NavPartialSwap. The library sidebar
// gets no CurrentPath on purpose: the shell computes Active itself, and the library's
// own path match must never run for a shell item.
func (s *Shell) list(r *http.Request, plan navPlan, options listOptions) templ.Component {
	footer := s.slotComponents(SlotFooter, r)
	if !s.ownListNeeded(plan) {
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

		return navigation.SidebarNav(navigation.SidebarNavProps{
			BaseProps: utils.BaseProps{
				ID:        options.id,
				Class:     s.cfg.NavSurfaces.SidebarClass,
				Attrs:     options.attrs,
				AriaLabel: options.label,
				Nonce:     "",
			},
			Brand:       s.cfg.Brand,
			Items:       items,
			Footer:      footer,
			Header:      nil,
			CurrentPath: "",
		})
	}

	//nolint:exhaustruct_v5 // Class stays empty: the own list has no sidebar class knob.
	return ownList(ownListProps{
		ID:          options.id,
		Label:       options.label,
		Attrs:       options.attrs,
		Orientation: ownListVertical,
		ContentID:   s.contentID,
		NavWiring:   s.cfg.NavWiring,
		Brand:       s.cfg.Brand,
		Footer:      footer,
		Rows:        s.ownRows(r, plan),
	})
}

// ownListNeeded reports whether the plan renders through the shell's own list: a row
// with a badge function or the NavPartialSwap wiring needs its markup.
func (s *Shell) ownListNeeded(plan navPlan) bool {
	if s.cfg.NavWiring == NavPartialSwap {
		return true
	}

	byID := s.entriesByID()
	for _, row := range plan.rows {
		if entry, ok := byID[row.meta.ID]; ok && entry.nav.Badge != nil {
			return true
		}
	}

	return false
}

// entriesByID indexes the frozen navigation entries by ID, once per call.
func (s *Shell) entriesByID() map[PageID]navEntry {
	byID := make(map[PageID]navEntry, len(s.tables.entries))
	for _, entry := range s.tables.entries {
		byID[entry.meta.ID] = entry
	}

	return byID
}

// ownRows resolves every row of the plan into an own list row, calling each entry's
// badge function once; a row without an entry or without a badge gets a nil component.
func (s *Shell) ownRows(r *http.Request, plan navPlan) []ownRow {
	byID := s.entriesByID()

	rows := make([]ownRow, 0, len(plan.rows))

	var emptyNav NavEntry

	for _, row := range plan.rows {
		item := ownRow{row: row, nav: emptyNav, badge: nil}
		if entry, ok := byID[row.meta.ID]; ok {
			item.nav = entry.nav

			if entry.nav.Badge != nil {
				item.badge = entry.nav.Badge(r)
			}
		}

		rows = append(rows, item)
	}

	return rows
}

// sidebarOutOfBand returns the sidebar list again, marked hx-swap-oob so a partial
// answer can replace it, or nil when the request's plan has no sidebar.
func (s *Shell) sidebarOutOfBand(r *http.Request) templ.Component {
	plan := s.plan(r)
	if !plan.sidebar {
		return nil
	}

	attrs := s.boostAttrs()
	if attrs == nil {
		attrs = templ.Attributes{}
	}

	attrs[attrSwapOOB] = "true"

	return s.list(r, plan, listOptions{
		id:    s.sidebarID(),
		label: s.sidebarLabel(),
		attrs: attrs,
	})
}
