package appshell

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/icons"
)

type PageID string // branded: shared by Page and Link

type GateName string // branded: a gate the app declared at boot

type SectionID string

// Access is the tri-state verdict of a gate.
type Access int8

const (
	AccessHide Access = iota // omitted from navigation; the handler answers 404
	AccessLock               // Render does not run; LockView renders in the content region
	AccessAllow
)

type Gate func(*http.Request) Access

// Runtimes is which client runtimes the document loads.
type Runtimes int8

const (
	RuntimesNone     Runtimes = iota // no runtime script
	RuntimesHTMX                     // htmx only
	RuntimesDatastar                 // Datastar only
	RuntimesBoth                     // htmx and Datastar (bank-sync)
)

// NavEntry is one row of the navigation surfaces. A Page without one is a detail page.
type NavEntry struct {
	Label      string                              // defaults to Page.Title
	Section    SectionID                           // "" = ungrouped
	Order      int                                 // ties keep registration order
	AlsoActive []string                            // path prefixes (segment boundary) that keep this row lit
	Badge      func(*http.Request) templ.Component // nil = no badge; forces the shell's own list (see below)
}

// Page is one destination the shell serves. Shape taken from the three in-fleet registries.
type Page struct {
	ID          PageID
	Pattern     string // stdlib pattern, "GET /history"
	Title       string // header and document-title stem
	Description string
	Icon        icons.Name
	Nav         *NavEntry                                                         // nil = not listed (detail page)
	Requires    GateName                                                          // "" = public; a gate also refuses the route: Hide answers 404, Lock skips Render
	CarryParams []string                                                          // query params nav hrefs carry across page switches; every value of a repeated parameter is kept (§4.10)
	Href        func() string                                                     // only for a parametrized pattern that is listed; always wins
	Render      func(http.ResponseWriter, *http.Request) (templ.Component, error) // (nil, nil) = the page answered itself; the shell writes nothing more
}

// Link lists a destination the shell does not serve (login page, admin panel, dashboard panel).
// It is merged into the same navigation projection and is never registered on the Router.
type Link struct {
	ID          PageID
	Href        string // non-empty, rendered verbatim
	Title       string
	Description string
	Icon        icons.Name
	Nav         *NavEntry // nil = not listed
	Requires    GateName  // "" = public; Lock counts as Allow (a link has nothing to lock)
}

type Section struct {
	ID    SectionID
	Label string
	Order int
}

// Slot names the shell-scoped contribution points of v1.
type Slot string

const (
	SlotHeaderStatus Slot = "header-status"  // pills before the theme toggle
	SlotHeaderAction Slot = "header-action"  // after the theme toggle
	SlotFooter       Slot = "sidebar-footer" // rendered through navigation.SidebarNavProps.Footer
	SlotTail         Slot = "tail"           // after content, once per document
)

type AssetKind int8

const (
	AssetScript AssetKind = iota
	AssetStylesheet
)

// Asset is something a slot needs the document to link. The shell dedups by URL.
type Asset struct {
	URL    string
	Kind   AssetKind
	Defer  bool
	Nonced bool
}

// SlotContribution is what a contributor puts into a Slot. Render is per request and
// is never called for a partial request (slots live in the frame only).
type SlotContribution struct {
	Order  int
	Assets []Asset
	Render func(*http.Request) (templ.Component, error)
}

// PageMeta is what the frame, LockView and ErrorView are told about the page being served.
type PageMeta struct {
	ID           PageID
	Title        string
	Description  string
	Icon         icons.Name
	Href         string
	Section      SectionID
	SectionLabel string
	Order        int
	Active       bool
	Locked       bool
}

type Contributor interface {
	Name() string
	Mount(b *Builder) // records only; problems surface in Build, attributed to Name
}

// Router is how the shell registers a page. The lifecycle module's *appkit.Service has
// had this exact method since v0.14.0 (routes.go); MuxRouter adapts a plain *http.ServeMux.
type Router interface {
	Handle(pattern string, handler http.Handler, summary string) error
}
