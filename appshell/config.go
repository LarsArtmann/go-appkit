package appshell

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/layout"
)

type Config struct {
	Title         string // document-title suffix
	ContentRegion string // id of the content region element; "" = "appshell-content"
	Runtimes      Runtimes
	NavWiring     NavWiring
	Partial       PartialDetector // nil = ByRuntimeHeader
	Theme         ThemePolicy
	CSP           CSPPosture
	MobileNav     MobileNav
	Brand         templ.Component // top of the sidebar, passed as the library SidebarNavProps.Brand; nil = none, the library default
	NavSurfaces   NavSurfaces     // the navigation surface knobs; the zero value is the default of each knob

	// Request hooks (all optional).
	Nonce       func(*http.Request) string          // "" = no nonce attribute is emitted
	CSRFHeaders func(*http.Request) string          // JSON for body hx-headers; "" omits the attribute
	HeadExtra   func(*http.Request) templ.Component // e.g. webphone's htmx-config meta; renders AFTER the runtime and Asset scripts
	BodyClass   func(*http.Request) string          // e.g. bank-sync kiosk
	// HeaderBar replaces the page header bar (not the document head, which HeadExtra serves): nil = the built-in header bar with its slots; a custom header prints the page title once, or not.
	HeaderBar func(PageMeta, *http.Request) templ.Component
	// NavigationPolicy: nil = every gate-passing row and every surface; runs per request after the gate filter.
	NavigationPolicy func(NavProjection) NavSelection
	// PageProps is applied LAST on the layout.Base props only.
	PageProps   func(*http.Request, layout.PageProps) layout.PageProps
	HTMXSrc     string // "" = layout.HTMXSelfHost, the library's embedded htmx; an app's own URL is a migration step
	DatastarSrc string // Datastar URL under RuntimesDatastar or RuntimesBoth; "" there is a Build Rejection

	// Contract hooks.
	Wrap       func(PageMeta, http.Handler) http.Handler       // nil = identity
	ErrorView  func(http.ResponseWriter, *http.Request, error) // nil = built-in text view
	LockView   func(PageMeta, *http.Request) templ.Component   // nil = built-in locked card
	LockBanner func(*http.Request) templ.Component             // nil = none; CV's AuthBanner
}

// NavSurfaces holds the navigation surface knobs. Every zero value is the default: the
// library's where the library renders the surface, the shell's built-in otherwise.
type NavSurfaces struct {
	SidebarAriaLabel string                 // "" = the shell's built-in label
	SidebarClass     string                 // "" = the library sidebar wrapper's classes only
	MobileBrand      templ.Component        // rendered by the shell above the mobile navigation's list; nil = none
	MobileTitle      string                 // the drawer title (display.DrawerProps.Title); "" = the built-in title
	MobileFooter     templ.Component        // rendered by the shell below the mobile navigation's list; nil = none
	DrawerTrigger    DrawerTriggerPlacement // DrawerTriggerAboveHeader = the shell's built-in place
}

type DrawerTriggerPlacement int8

const (
	DrawerTriggerAboveHeader DrawerTriggerPlacement = iota // the shell's built-in place
	DrawerTriggerInHeader                                  // inside the header bar (CV, browser-history)
)

// NavProjection is what the per-request navigation policy is told: the request, the
// gate-filtered rows in projection order, and the surfaces Config would render.
type NavProjection struct {
	Request *http.Request
	Rows    []PageMeta // read-only: the rows that passed their gate, ordered as the projection orders them
	Sidebar bool       // Config renders a sidebar
	Mobile  bool       // Config renders a mobile navigation
	Palette bool       // Config renders a command palette
}

// NavSelection is the policy's answer: which of the given rows render, and which surfaces.
// It cannot add a row: an ID outside NavProjection.Rows is ignored. Adding is Link or
// Contribute at build time.
type NavSelection struct {
	Rows    []PageID // a subset of NavProjection.Rows; nil = all of them
	Sidebar bool
	Mobile  bool
	Palette bool
}

// NavWiring is how a navigation click travels.
type NavWiring int8

const (
	NavPlain       NavWiring = iota // MPA links
	NavBoost                        // hx-boost on the sidebar wrapper
	NavPartialSwap                  // explicit hx-get + hx-push-url
)

// ThemePolicy is where the theme decision is read.
type ThemePolicy int8

const (
	ThemeScript  ThemePolicy = iota // library ThemeScript and ThemeToggle
	ThemeCookie                     // shell-built: cookie read per request, body class
	ThemePreload                    // app-supplied external script through HeadExtra
)

// CSPPosture is how inline script is allowed.
type CSPPosture int8

const (
	CSPNonce    CSPPosture = iota // per-request nonce
	CSPNoInline                   // no inline script at all
)

// MobileNav is the mobile navigation surface.
type MobileNav int8

const (
	MobileDrawer MobileNav = iota // display.Drawer
	MobileRail                    // fixed rail
	MobileStrip                   // horizontal strip (bank-sync)
)

// defaultContentRegion is the id of the content region element when Config.ContentRegion is empty.
const defaultContentRegion = "appshell-content"

// detector returns the configured partial detector, falling back to ByRuntimeHeader when Config.Partial is nil.
func (c Config) detector() PartialDetector {
	if c.Partial == nil {
		return ByRuntimeHeader
	}

	return c.Partial
}

// contentID returns the configured content region id, falling back to defaultContentRegion when Config.ContentRegion is empty.
func (c Config) contentID() string {
	if c.ContentRegion == "" {
		return defaultContentRegion
	}

	return c.ContentRegion
}
