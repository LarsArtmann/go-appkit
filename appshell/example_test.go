package appshell_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/utils/wire"
)

// ExampleNew builds the smallest shell: one listed page with a literal GET pattern,
// whose href and title are read back through Shell.PageMeta.
func ExampleNew() {
	builder := appshell.New(appshell.Config{Title: "Notebook"})

	builder.Page(appshell.Page{
		ID:      "greetings",
		Pattern: "GET /greetings",
		Title:   "Greetings",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Hello.</p>"), nil
		},
	})

	shell, err := builder.Build()
	if err != nil {
		panic(err)
	}

	meta, err := shell.PageMeta("greetings")
	if err != nil {
		panic(err)
	}

	fmt.Println(meta.Href, meta.Title)

	// Output:
	// /greetings Greetings
}

// ExampleBuilder_Build shows the one error gate: a page that requires a gate nobody
// declared fails Build with every problem named on its own line.
func ExampleBuilder_Build() {
	builder := appshell.New(appshell.Config{Title: "Vault"})

	builder.Page(appshell.Page{
		ID:       "dashboard",
		Pattern:  "GET /dashboard",
		Title:    "Dashboard",
		Nav:      &appshell.NavEntry{},
		Requires: "admin",
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Dashboard.</p>"), nil
		},
	})

	_, err := builder.Build()
	fmt.Print(err)

	// Output:
	// [rejection:appshell.invalid] invalid shell configuration:
	// - app: page: dashboard: unknown gate "admin"
}

// exampleFooter is a Contributor that records one listed page and one footer slot
// contribution, the way a feature package plugs into an app's builder.
type exampleFooter struct{}

// Name returns the name the builder attributes the records of Mount to.
func (exampleFooter) Name() string { return "footer" }

// Mount records the page and the slot contribution on the builder.
func (exampleFooter) Mount(b *appshell.Builder) {
	b.Page(appshell.Page{
		ID:      "about",
		Pattern: "GET /about",
		Title:   "About",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>About this notebook.</p>"), nil
		},
	})

	b.Slot(appshell.SlotFooter, appshell.SlotContribution{
		Render: func(_ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Signed by hand.</p>"), nil
		},
	})
}

// ExampleBuilder_Contribute lets a contributor record its page and its footer slot
// contribution, then reads the frozen metadata and the navigation row back.
func ExampleBuilder_Contribute() {
	builder := appshell.New(appshell.Config{Title: "Notes"})
	builder.Contribute(exampleFooter{})

	shell, err := builder.Build()
	if err != nil {
		panic(err)
	}

	meta, err := shell.PageMeta("about")
	if err != nil {
		panic(err)
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/about", nil)

	fmt.Println(meta.ID, meta.Href)
	fmt.Println(len(shell.Nav(request)))

	// Output:
	// about /about
	// 1
}

// exampleItemsShell builds the shell the partial examples share: one listed page
// whose partial requests are detected by the "partial" query parameter.
func exampleItemsShell() *appshell.Shell {
	builder := appshell.New(appshell.Config{Partial: appshell.ByQueryParam("partial")})

	builder.Page(appshell.Page{
		ID:      "items",
		Pattern: "GET /items",
		Title:   "Items",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Three items.</p>"), nil
		},
	})

	shell, err := builder.Build()
	if err != nil {
		panic(err)
	}

	return shell
}

// ExampleShell_IsPartial asks the shell's detector whether two requests want a
// document or only the content region.
func ExampleShell_IsPartial() {
	shell := exampleItemsShell()

	document := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/items", nil)
	partial := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/items?partial=1", nil)

	fmt.Println(shell.IsPartial(document), shell.IsPartial(partial))

	// Output:
	// false true
}

// ExampleShell_Region renders what the shell answers for a Datastar partial: the
// content wrapped in the content region element.
func ExampleShell_Region() {
	shell := exampleItemsShell()

	meta, err := shell.PageMeta("items")
	if err != nil {
		panic(err)
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/items?partial=1", nil)
	request.Header.Set(wire.HeaderDatastarRequest, "true")

	var buffer bytes.Buffer

	view := shell.Region(meta, templ.Raw("<p>Three items.</p>"), request)
	if err = view.Render(context.Background(), &buffer); err != nil {
		panic(err)
	}

	fmt.Println(buffer.String())

	// Output:
	// <div id="appshell-content" tabindex="-1" data-page="items"><p>Three items.</p></div>
}

// ExampleShell_Mount serves two pages through a standard ServeMux and answers one
// request per page with the full document.
func ExampleShell_Mount() {
	builder := appshell.New(appshell.Config{Title: "Desk"})

	builder.Page(appshell.Page{
		ID:      "alpha",
		Pattern: "GET /alpha",
		Title:   "Alpha",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Alpha.</p>"), nil
		},
	})

	builder.Page(appshell.Page{
		ID:      "beta",
		Pattern: "GET /beta",
		Title:   "Beta",
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Beta.</p>"), nil
		},
	})

	shell, err := builder.Build()
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	if err = shell.Mount(appshell.MuxRouter(mux)); err != nil {
		panic(err)
	}

	for _, page := range []struct{ path, content string }{
		{path: "/alpha", content: "<p>Alpha.</p>"},
		{path: "/beta", content: "<p>Beta.</p>"},
	} {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodGet, page.path, nil))

		body := recorder.Body.String()
		fmt.Println(recorder.Code, strings.HasPrefix(body, "<!doctype html>"), strings.Contains(body, page.content))
	}

	// Output:
	// 200 true true
	// 200 true true
}

// ExampleShell_Nav projects two pages of two sections whose declared order differs
// from the record order, and reports each row's activity for one request.
func ExampleShell_Nav() {
	builder := appshell.New(appshell.Config{Title: "Desk"})

	builder.Section(appshell.Section{ID: "work", Label: "Work", Order: 2})
	builder.Section(appshell.Section{ID: "admin", Label: "Admin", Order: 1})

	builder.Page(appshell.Page{
		ID:      "orders",
		Pattern: "GET /orders",
		Title:   "Orders",
		Nav:     &appshell.NavEntry{Section: "work"},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Orders.</p>"), nil
		},
	})

	builder.Page(appshell.Page{
		ID:      "audit",
		Pattern: "GET /audit",
		Title:   "Audit",
		Nav:     &appshell.NavEntry{Section: "admin"},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Audit.</p>"), nil
		},
	})

	shell, err := builder.Build()
	if err != nil {
		panic(err)
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/orders", nil)

	for _, item := range shell.Nav(request) {
		fmt.Println(item.Label, item.Href, item.Active)
	}

	// Output:
	// Audit /audit false
	// Orders /orders true
}

// ExampleMuxRouter hands a pattern the standard mux refuses to a MuxRouter and
// reads the code of the Rejection it answers with.
func ExampleMuxRouter() {
	router := appshell.MuxRouter(http.NewServeMux())

	err := router.Handle("GET /items/{", http.NotFoundHandler(), "items")
	fmt.Println(errorfamily.Code(err))

	// Output:
	// appshell.route_rejected
}
