package appshell

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/wire"
)

const (
	// titleSeparator joins the page title and the Config.Title suffix in the document title.
	titleSeparator = " · "
	// themeCookieName is the cookie the ThemeCookie policy reads.
	themeCookieName = "theme"
	// themeDarkValue is the cookie value that selects the dark theme.
	themeDarkValue = "dark"
	// darkBodyClass is appended to the body class under the dark cookie value.
	darkBodyClass = "dark"
	// hxHeadersAttr is the body attribute carrying the CSRF headers JSON.
	hxHeadersAttr = "hx-headers"
)

// Frame returns the full document for the page: the navigation surfaces, the header
// bar, the content region, the lock banner and the tail, as the app's hooks shape them.
// The caller renders it; the shell never writes to the response writer here.
func (s *Shell) Frame(page PageMeta, content templ.Component, r *http.Request) templ.Component {
	plan := s.plan(r)
	nav := s.navigation(r, plan)
	regionView := region(regionProps{
		ContentID: s.contentID,
		Page:      page,
		Content:   content,
		Element:   true,
		OutOfBand: nil,
	})
	shellProps := layout.DefaultAppShellProps()
	shellProps.Sidebar = nav.sidebar
	shellProps.MobileNav = nav.mobile
	shellProps.Header = s.headerBar(page, r, nav)
	shellProps.Content = regionView

	return frame(frameProps{
		Base:   s.pageProps(page, r),
		Shell:  shellProps,
		Banner: s.lockBanner(page, r),
		Tail:   s.tailComponents(r),
	})
}

// Region returns the partial answer for the page: the content alone, or wrapped in the
// content region element when the runtime or the boosted navigation swaps an element,
// followed by the sidebar out of band under boosted navigation.
func (s *Shell) Region(page PageMeta, content templ.Component, r *http.Request) templ.Component {
	element := wire.IsDatastar(r) || s.cfg.NavWiring == NavBoost
	outOfBand := s.sidebarOutOfBandIfBoosted(r)

	return region(regionProps{
		ContentID: s.contentID,
		Page:      page,
		Content:   content,
		Element:   element,
		OutOfBand: outOfBand,
	})
}

// sidebarOutOfBandIfBoosted returns the sidebar out of band under boosted navigation only.
func (s *Shell) sidebarOutOfBandIfBoosted(r *http.Request) templ.Component {
	if s.cfg.NavWiring != NavBoost {
		return nil
	}

	return s.sidebarOutOfBand(r)
}

// tailComponents returns the tail slot components, leaving out an empty slot.
func (s *Shell) tailComponents(r *http.Request) []templ.Component {
	tail := s.slotComponents(SlotTail, r)
	if tail == nil {
		return nil
	}

	return []templ.Component{tail}
}

// documentTitle returns the page title, joined with the Config.Title suffix when set.
func (s *Shell) documentTitle(page PageMeta) string {
	if s.cfg.Title == "" {
		return page.Title
	}

	return page.Title + titleSeparator + s.cfg.Title
}

// pageProps returns the base layout props of the document: the title and description of
// the page, the runtime scripts the Config allows, the theme policy's settings and the
// app's hooks, with Config.PageProps applied last.
func (s *Shell) pageProps(page PageMeta, r *http.Request) layout.PageProps {
	props := layout.DefaultPageProps()
	props.Title = s.documentTitle(page)
	props.Description = page.Description
	props.HTMXVersion = ""
	props.HTMXUseSRI = false
	props.HTMXResponseTargets = false
	props.HTMXSrc = s.htmxSrc()
	props.NoThemeScript = s.cfg.Theme != ThemeScript
	props.BodyClass = s.bodyClass(props.BodyClass, r)
	props.Nonce = s.nonce(r)
	props.BodyDataAttrs = s.bodyDataAttrs(r)
	props.HeadContent = s.headAssets(r)

	if s.cfg.PageProps != nil {
		props = s.cfg.PageProps(r, props)
	}

	return props
}

// htmxSrc returns the htmx source the runtimes allow: the app's URL, the library's
// embedded copy, or no htmx at all.
func (s *Shell) htmxSrc() string {
	switch s.cfg.Runtimes {
	case RuntimesNone, RuntimesDatastar:
		return layout.HTMXNone
	case RuntimesHTMX, RuntimesBoth:
		if s.cfg.HTMXSrc != "" {
			return s.cfg.HTMXSrc
		}

		return layout.HTMXSelfHost
	default:
		return layout.HTMXNone
	}
}

// bodyClass returns the app's body class when the hook is set, else the library default,
// plus the dark class when the cookie policy reads a dark theme.
func (s *Shell) bodyClass(defaultClass string, r *http.Request) string {
	class := defaultClass
	if s.cfg.BodyClass != nil {
		class = s.cfg.BodyClass(r)
	}

	if s.cfg.Theme == ThemeCookie && themeCookieIsDark(r) {
		class = strings.TrimSpace(class + " " + darkBodyClass)
	}

	return class
}

// themeCookieIsDark reports whether the request carries the dark theme cookie.
func themeCookieIsDark(r *http.Request) bool {
	cookie, err := r.Cookie(themeCookieName)

	return err == nil && cookie.Value == themeDarkValue
}

// bodyDataAttrs returns the body attributes: the CSRF headers JSON when the hook is set.
func (s *Shell) bodyDataAttrs(r *http.Request) templ.Attributes {
	if s.cfg.CSRFHeaders == nil {
		return nil
	}

	headers := s.cfg.CSRFHeaders(r)
	if headers == "" {
		return nil
	}

	return templ.Attributes{hxHeadersAttr: headers}
}

// headAssets returns the head content: the Datastar script the runtimes allow, then every
// frozen asset, then the app's extra head content.
func (s *Shell) headAssets(r *http.Request) templ.Component {
	nonce := s.nonce(r)

	assets := make([]assetView, 0, len(s.tables.assets))
	for _, asset := range s.tables.assets {
		assets = append(assets, assetView{asset: asset, nonce: nonce})
	}

	return headAssets(headAssetsProps{
		Datastar: s.datastarScript(nonce),
		Assets:   assets,
		Extra:    s.headExtra(r),
		Nonce:    nonce,
	})
}

// headExtra returns the app's extra head content, or nil when the hook is not set.
func (s *Shell) headExtra(r *http.Request) templ.Component {
	if s.cfg.HeadExtra == nil {
		return nil
	}

	return s.cfg.HeadExtra(r)
}

// nonce returns the request nonce, or empty when the hook is not set.
func (s *Shell) nonce(r *http.Request) string {
	if s.cfg.Nonce == nil {
		return ""
	}

	return s.cfg.Nonce(r)
}

// datastarScript returns the self-hosted Datastar script under the runtimes that load it.
func (s *Shell) datastarScript(nonce string) templ.Component {
	switch s.cfg.Runtimes {
	case RuntimesDatastar, RuntimesBoth:
		return datastar.SDKScript(datastar.SDKScriptProps{ //nolint:exhaustruct_v5 // Src wins over Version and CDN
			Src: s.cfg.DatastarSrc,
			//nolint:exhaustruct_v5 // only the nonce is the shell's to set; every other base field stays the library default
			BaseProps: utils.BaseProps{Nonce: nonce},
		})
	case RuntimesNone, RuntimesHTMX:
		return nil
	default:
		return nil
	}
}

// headerBar returns the app's header bar when the hook is set, else the built-in bar
// with its status and action slots, the theme toggle and the drawer trigger.
func (s *Shell) headerBar(page PageMeta, r *http.Request, nav navigationView) templ.Component {
	if s.cfg.HeaderBar != nil {
		return s.cfg.HeaderBar(page, r)
	}

	trigger := nav.trigger
	if !nav.triggerInHeader {
		trigger = nil
	}

	return headerBar(headerBarProps{
		Page:        page,
		Nonce:       s.nonce(r),
		Status:      s.headerSlot(SlotHeaderStatus, r),
		Action:      s.headerSlot(SlotHeaderAction, r),
		ThemeToggle: s.cfg.Theme == ThemeScript,
		Trigger:     trigger,
	})
}

// headerSlot returns the one component of a header slot, or nil when the slot is empty.
func (s *Shell) headerSlot(id Slot, r *http.Request) []templ.Component {
	if len(s.tables.slots[id]) == 0 {
		return nil
	}

	return []templ.Component{s.slotComponents(id, r)}
}

// lockView returns the app's view for a locked page when the hook is set, else the built-in locked card.
func (s *Shell) lockView(page PageMeta, r *http.Request) templ.Component {
	if s.cfg.LockView != nil {
		return s.cfg.LockView(page, r)
	}

	return lockedCard()
}

// lockBanner returns the app's lock banner for a locked page, or nil.
func (s *Shell) lockBanner(page PageMeta, r *http.Request) templ.Component {
	if !page.Locked || s.cfg.LockBanner == nil {
		return nil
	}

	return s.cfg.LockBanner(r)
}

// errorView returns the built-in error view for a status and message.
func (s *Shell) errorView(status int, message string) templ.Component {
	return errorView(errorViewProps{Status: status, Message: message})
}
