package preset

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/httputil"
	"github.com/larsartmann/httputil/endpoints"
)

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

// newEndpointsContributor shapes the routes contribution after the listing's
// own protection, in appkit's precedence: the Guard wins, the built-in Basic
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
