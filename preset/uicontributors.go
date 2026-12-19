package preset

import (
	"math"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/health"
	gohealth "github.com/larsartmann/go-health"
	"github.com/larsartmann/httputil"
	"github.com/larsartmann/httputil/endpoints"
)

// appkitSectionID is the navigation section appkit's own rows sit in.
const appkitSectionID appshell.SectionID = "appkit"

// appkitSectionLabel is that section's heading in every navigation surface.
const appkitSectionLabel = "Operations"

// appkitSectionOrder closes the navigation, so the consumer's pages come
// first in every surface. It is the largest order a hand-numbered section
// plausibly holds, and small enough that the shell's order difference cannot
// overflow.
const appkitSectionOrder = math.MaxInt32

// statusPageID is the status page's ID. The prefix names the owner, so a
// consumer page may keep the plain word.
const statusPageID appshell.PageID = "appkit-health"

// statusPattern and statusHref are the status page's pattern and href.
const (
	statusPattern = "GET /status"
	statusHref    = "/status"
)

// statusTitle and statusDescription are the status page's header texts.
const (
	statusTitle       = "Status"
	statusDescription = "The health probe's cached roll-up verdict: pass, warn or fail."
)

// routesPageID is the routes page's ID, and the ID of its link under Basic
// Auth.
const routesPageID appshell.PageID = "appkit-routes"

// routesPattern is the routes page's pattern.
const routesPattern = "GET /routes"

// routesTitle, routesDescription and routesLinkDescription are the routes
// page's header texts; the link carries its own description.
const (
	routesTitle           = "Routes"
	routesDescription     = "Every route this service serves, read from the route listing."
	routesLinkDescription = "The route listing, behind its own Basic Auth challenge."
)

// statusNavOrder and routesNavOrder sort appkit's rows inside its section.
const (
	statusNavOrder = 1
	routesNavOrder = 2
)

// healthPath is where the status page links to: the dashboard with one, and
// core's own health probe without.
const healthPath = "/health"

// noStoreCacheControl is the listing's own cache policy: a route table is
// never cached.
const noStoreCacheControl = "no-store"

// anyMethodLabel stands in for a route whose pattern matches every method,
// as in the listing.
const anyMethodLabel = "*"

// pillClass is the class list every pill shares.
const pillClass = "inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium"

// pillPassTone, pillWarnTone and pillFailTone color a pill by verdict;
// pillQuietTone is the footer pills' (version and metrics), which carry none.
const (
	pillPassTone  = "border-green-300 bg-green-50 text-green-800 dark:bg-green-950 dark:text-green-300"
	pillWarnTone  = "border-amber-300 bg-amber-50 text-amber-800 dark:bg-amber-950 dark:text-amber-300"
	pillFailTone  = "border-red-300 bg-red-50 text-red-800 dark:bg-red-950 dark:text-red-300"
	pillQuietTone = "border-[var(--tc-sidebar-border)] text-[var(--tc-sidebar-muted)]"
)

// statusLeadText, statusNoteText, dashboardLinkText and probeLinkText are the
// status page's texts; statusPillTitle is the tooltip of every status pill.
const (
	statusLeadText    = "Roll-up verdict:"
	statusNoteText    = "The probe's cached answer from its last check batch. No check runs for this page."
	dashboardLinkText = "Open the dashboard: every check, live"
	probeLinkText     = "Open the health probe"
	statusPillTitle   = "Status page: the roll-up verdict of the health probe"
)

// statusLinkText picks the status page's link label: the dashboard's own
// surface when one is mounted, the probe's when the dashboard is off.
func statusLinkText(dashboard bool) string {
	if dashboard {
		return dashboardLinkText
	}

	return probeLinkText
}

// versionPillTitle is the version pill's tooltip.
const versionPillTitle = "Build version"

// metricsPillText and metricsPillTitle are the metrics pill's text and
// tooltip.
const (
	metricsPillText  = "metrics"
	metricsPillTitle = "Prometheus metrics exposition is enabled"
)

// appkitSection is appkit's closing navigation section as its contributors
// share it: Build refuses a section ID twice, so it is recorded once, however
// many of them list a row in it.
type appkitSection struct {
	recorded bool
}

// healthContributor contributes the status page and the header pill when a
// health probe is mounted. Both read the probe's cached roll-up verdict, so
// neither runs a check.
type healthContributor struct {
	// status is the probe's cached roll-up verdict.
	status func() gohealth.Status
	// dashboard reports that the dashboard serves healthPath; without it,
	// core's own health probe does.
	dashboard bool
	// section is the closing navigation section the page is listed in.
	section *appkitSection
}

// endpointsContributor contributes the routes page when the route listing is
// on, or under Basic Auth a link to the listing instead: the route table
// never gets a weaker guard than the listing it is read from.
type endpointsContributor struct {
	// routes is the registry's route table, a fresh snapshot per call.
	routes func() []endpoints.Route
	// guard is EndpointsConfig.Guard; nil when the listing is public.
	guard httputil.Middleware
	// basicAuth reports that the listing sits behind Basic Auth, whose
	// challenge is the listing's to send.
	basicAuth bool
	// listingHref is the listing's href, the target of the Basic Auth link.
	listingHref string
	// section is the closing navigation section the row is listed in.
	section *appkitSection
}

// versionContributor contributes the build version as a pill in the sidebar
// footer when Config.Version is set.
type versionContributor struct {
	// version is Config.Version, shown as given.
	version string
}

// metricsContributor contributes the metrics pill, a quiet pill in the sidebar
// footer that says the Prometheus metrics surface is on. It joins when
// Config.Metrics is set and shows no value: the collector is core's own and
// has no accessor here.
type metricsContributor struct{}

// AppkitContributors returns appkit's own UI contributors in the order the
// leg contributes them, before the consumer's: health, then endpoints when
// Config.Endpoints is set, then version when Config.Version is set, then
// metrics when Config.Metrics is set. The arguments are the values New holds
// when it mounts the leg: the Config, the service whose registry the routes
// page reads, and the health surface health.Mount returned. A nil mounted
// contributes no health page: without a probe there is no verdict to show.
func AppkitContributors(cfg *Config, svc *appkit.Service, mounted *health.Mounted) []appshell.Contributor {
	section := new(appkitSection)

	var contributors []appshell.Contributor

	if mounted != nil {
		contributors = append(contributors, healthContributor{
			status:    mounted.Probe().Status,
			dashboard: !cfg.NoDashboard,
			section:   section,
		})
	}

	if cfg.Endpoints != nil {
		contributors = append(contributors, newEndpointsContributor(cfg.Endpoints, svc.Routes.Routes, section))
	}

	if cfg.Version != "" {
		contributors = append(contributors, versionContributor{version: cfg.Version})
	}

	if cfg.Metrics != nil {
		contributors = append(contributors, metricsContributor{})
	}

	return contributors
}

// newEndpointsContributor shapes the routes contribution after the listing's
// own protection, in core's precedence: the Guard wins, the built-in Basic
// Auth turns the page into a link, and AllowUnauthenticated leaves it public.
func newEndpointsContributor(
	cfg *appkit.EndpointsConfig,
	routes func() []endpoints.Route,
	section *appkitSection,
) endpointsContributor {
	basicAuth := cfg.Guard == nil && (cfg.BasicAuthUser != "" || cfg.BasicAuthPass != "")

	return endpointsContributor{
		routes:      routes,
		guard:       cfg.Guard,
		basicAuth:   basicAuth,
		listingHref: listingHref(cfg.Path),
		section:     section,
	}
}

// record declares the section on the builder, once.
func (s *appkitSection) record(builder *appshell.Builder) {
	if s.recorded {
		return
	}

	s.recorded = true

	builder.Section(appshell.Section{ID: appkitSectionID, Label: appkitSectionLabel, Order: appkitSectionOrder})
}

// appkitNavEntry lists a row in appkit's section, at the given order.
func appkitNavEntry(order int) *appshell.NavEntry {
	return &appshell.NavEntry{ //nolint:exhaustruct_v5 // label defaults to the title; no badge
		Section: appkitSectionID,
		Order:   order,
	}
}

// Name is the owner Build attributes this contributor's records to.
func (healthContributor) Name() string {
	return "health"
}

// Mount records the status page and the header pill on the builder. The
// markup is uicontributors.templ, generated into this package.
func (c healthContributor) Mount(builder *appshell.Builder) {
	c.section.record(builder)

	builder.Page(c.page())

	statusSlot := appshell.SlotContribution{ //nolint:exhaustruct_v5 // a pill needs no asset and no order
		Render: func(*http.Request) (templ.Component, error) {
			return healthPillLink(c.status()), nil
		},
	}

	builder.Slot(appshell.SlotHeaderStatus, statusSlot)
}

// page is the status page: public and listed in appkit's section, reading the
// verdict when it is served.
func (c healthContributor) page() appshell.Page {
	return appshell.Page{ //nolint:exhaustruct_v5 // a public page: no icon, no gate, no carried parameter
		ID:          statusPageID,
		Pattern:     statusPattern,
		Title:       statusTitle,
		Description: statusDescription,
		Nav:         appkitNavEntry(statusNavOrder),
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return statusView(c.status(), c.dashboard), nil
		},
	}
}

// Name is the owner Build attributes this contributor's records to.
func (endpointsContributor) Name() string {
	return "endpoints"
}

// Mount records the routes page on the builder, or under Basic Auth the link
// to the listing instead, because the challenge is the listing's to send.
func (c endpointsContributor) Mount(builder *appshell.Builder) {
	c.section.record(builder)

	if c.basicAuth {
		builder.Link(c.link())

		return
	}

	builder.Page(c.page())
}

// page is the routes page: listed in the navigation, and reading the table
// only when the listing's own guard lets the request through.
func (c endpointsContributor) page() appshell.Page {
	return appshell.Page{ //nolint:exhaustruct_v5 // no icon and no gate: the listing's guard runs inside Render
		ID:          routesPageID,
		Pattern:     routesPattern,
		Title:       routesTitle,
		Description: routesDescription,
		Nav:         appkitNavEntry(routesNavOrder),
		Render: func(response http.ResponseWriter, request *http.Request) (templ.Component, error) {
			if !c.admit(response, request) {
				return nil, nil // appshell's contract: (nil, nil) means the page answered itself
			}

			response.Header().Set("Cache-Control", noStoreCacheControl)

			return routesView(c.routes()), nil
		},
	}
}

// link is the listing's row in the navigation: under Basic Auth the shell
// serves no page, so the row points at the listing, which sends the challenge.
func (c endpointsContributor) link() appshell.Link {
	return appshell.Link{ //nolint:exhaustruct_v5 // no icon and no gate: the listing's challenge guards its target
		ID:          routesPageID,
		Href:        c.listingHref,
		Title:       routesTitle,
		Description: routesLinkDescription,
		Nav:         appkitNavEntry(routesNavOrder),
	}
}

// admit runs the listing's guard around the page: its own answer (a 401, a
// redirect) goes to the page's writer and the page does not render. appshell
// has no per-page middleware, and Config.Wrap is the consumer's around every
// page, so the guard runs inside Render; that keeps the route table exactly
// as protected as the listing it is read from.
func (c endpointsContributor) admit(response http.ResponseWriter, request *http.Request) bool {
	if c.guard == nil {
		return true
	}

	admitted := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		admitted = true
	})

	c.guard(next).ServeHTTP(response, request)

	return admitted
}

// Name is the owner Build attributes this contributor's records to.
func (versionContributor) Name() string {
	return "version"
}

// Mount records the version pill in the sidebar footer.
func (c versionContributor) Mount(builder *appshell.Builder) {
	footer := appshell.SlotContribution{ //nolint:exhaustruct_v5 // a pill needs no asset and no order
		Render: func(*http.Request) (templ.Component, error) {
			return versionPill(c.version), nil
		},
	}

	builder.Slot(appshell.SlotFooter, footer)
}

// Name is the owner Build attributes this contributor's records to.
func (metricsContributor) Name() string {
	return "metrics"
}

// Mount records the metrics pill in the sidebar footer.
func (metricsContributor) Mount(builder *appshell.Builder) {
	footer := appshell.SlotContribution{ //nolint:exhaustruct_v5 // a pill needs no asset and no order
		Render: func(*http.Request) (templ.Component, error) {
			return templ.Raw(metricsPillMarkup()), nil
		},
	}

	builder.Slot(appshell.SlotFooter, footer)
}

// metricsPillMarkup is the metrics pill as raw markup, the appshell README's
// templ.Raw form: every part is a constant of this file, so nothing in it
// needs escaping. The classes are the version pill's, so the two footer pills
// look alike.
func metricsPillMarkup() string {
	classes := pillClass + " " + pillQuietTone

	return `<span class="` + classes + `" title="` + metricsPillTitle + `">` + metricsPillText + `</span>`
}

// healthPillTone returns the tone of a roll-up verdict, the class list the
// status pills in uicontributors.templ add to pillClass. The verdict stays
// the pill's text, so color is never the only signal; an unknown verdict
// reads like pass, as go-health's Rank ranks it.
func healthPillTone(status gohealth.Status) string {
	switch status {
	case gohealth.StatusFail:
		return pillFailTone
	case gohealth.StatusWarn:
		return pillWarnTone
	case gohealth.StatusPass, gohealth.StatusOff:
		return pillPassTone
	default:
		return pillPassTone
	}
}

// listingHref is the navigation href of the route listing: the path of its
// ServeMux pattern, the pattern itself when it names no method, and the
// listing's default path when the consumer left the pattern empty.
func listingHref(pattern string) string {
	if pattern == "" {
		pattern = endpoints.DefaultPattern
	}

	_, path, found := strings.Cut(pattern, " ")
	if !found {
		return pattern
	}

	return path
}

// routeMethod is the method cell of a route in uicontributors.templ: the
// method, or the listing's label for a pattern that matches every method.
func routeMethod(method string) string {
	if method == "" {
		return anyMethodLabel
	}

	return method
}
