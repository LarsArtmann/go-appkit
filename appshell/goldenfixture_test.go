package appshell

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/icons"
	"github.com/larsartmann/templ-components/layout"
)

var (
	goldenWiring   = map[string]NavWiring{"plain": NavPlain, "boost": NavBoost, "partial-swap": NavPartialSwap}
	goldenThemes   = map[string]ThemePolicy{"script": ThemeScript, "cookie": ThemeCookie, "preload": ThemePreload}
	goldenPostures = map[string]CSPPosture{"nonce": CSPNonce, "no-inline": CSPNoInline}
	goldenMobiles  = map[string]MobileNav{"drawer": MobileDrawer, "rail": MobileRail, "strip": MobileStrip}
	goldenRuntimes = map[string]Runtimes{
		"none": RuntimesNone, "htmx": RuntimesHTMX, "both": RuntimesBoth,
		"datastar": RuntimesDatastar,
	}
	goldenSources = []string{"", "/datastar.js"}
)

const (
	goldenNonce, goldenCSRF = "golden-nonce", `{"X-CSRF-Token":"golden-csrf"}`
	goldenThemeHead         = `<link rel="preload" href="/theme.js" as="script"/><script src="/theme.js"></script>`
	goldenHTMXSrc           = "/htmx.js"
	goldenStatusCode        = "golden-status"
)

func goldenConstant[T any](value T) func(*http.Request) T {
	return func(*http.Request) T { return value }
}

func goldenRaw(text string) templ.ComponentFunc {
	return func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, text); err != nil {
			return errorfamily.NewRejection("golden.write", "golden test write failed")
		}

		return nil
	}
}

func goldenPage(id, pattern string, icon icons.Name, section string, order int, requires GateName) Page {
	page := Page{
		ID:          PageID(id),
		Pattern:     pattern,
		Title:       id,
		Description: "The " + id + " page",
		Icon:        icon,
		Requires:    requires,
	}
	page.Nav = &NavEntry{Section: SectionID(section), Order: order}
	if section == "" {
		page.Nav = nil
	}
	page.Render = func(http.ResponseWriter, *http.Request) (templ.Component, error) {
		return goldenRaw("<p>" + id), nil
	}

	return page
}

func goldenSlot(text string, assets ...Asset) SlotContribution {
	render := func(*http.Request) (templ.Component, error) { return goldenRaw(text), nil }

	return SlotContribution{Order: 1, Assets: assets, Render: render}
}

func goldenConfig(policy goldenPolicy) Config {
	cfg := Config{
		Title: "Golden", Runtimes: policy.runtimes, NavWiring: policy.wiring, Theme: policy.theme, CSP: policy.csp,
		MobileNav: policy.mobile, DatastarSrc: policy.datastarSrc, HTMXSrc: policy.htmxSrc,
	}
	cfg.Nonce, cfg.CSRFHeaders, cfg.BodyClass = goldenConstant(
		goldenNonce,
	), goldenConstant(
		goldenCSRF,
	), goldenConstant(
		"golden-body",
	)
	cfg.PageProps = func(_ *http.Request, props layout.PageProps) layout.PageProps {
		props.Favicon, props.CSSPath, props.SEO.NoIndex = "/golden.svg", "/golden.css", true

		return props
	}
	if policy.theme == ThemePreload {
		cfg.HeadExtra = goldenConstant[templ.Component](goldenRaw(goldenThemeHead))
	}

	return cfg
}

func goldenDeclare(b *Builder) {
	b.Section(Section{ID: "ops", Label: "Operations", Order: 20})
	b.Section(Section{ID: "main", Label: "Main", Order: 10})
	b.Gate("signed-in", func(*http.Request) Access { return AccessLock })
	jobs := goldenPage("jobs", "GET /jobs", icons.Home, "main", 2, "")
	jobs.Nav.Badge = goldenConstant[templ.Component](goldenRaw(`<span class="badge">3</span>`))
	history := goldenPage("history", "GET /history", icons.Clock, "ops", 2, "")
	history.Nav.AlsoActive = []string{"/history"}
	b.Page(jobs)
	b.Page(history)
	b.Page(goldenPage("admin", "GET /admin", icons.Settings, "ops", 1, "signed-in"))
	b.Page(goldenPage("overview", "GET /overview", icons.Document, "main", 1, ""))
	b.Page(goldenPage("entry", "GET /entries/{id}", "", "", 0, ""))
	b.Link(Link{ID: "panel", Href: "https://panel.example.com/", Title: "Panel", Icon: icons.Server, Nav: &NavEntry{}})
	script := Asset{URL: "/asset.js", Kind: AssetScript, Defer: true, Nonced: true}
	style := Asset{URL: "/slot.css", Kind: AssetStylesheet, Nonced: true}
	b.Slot(SlotFooter, goldenSlot("<span>golden-footer</span>", script))
	b.Slot(SlotTail, goldenSlot("<p>golden-tail</p>", style))
}

// goldenDocument renders the overview page of the fixture app as a full document under the given policy.
func goldenDocument(policy goldenPolicy) (string, error) {
	builder := New(goldenConfig(policy))
	goldenDeclare(builder)
	shell, err := builder.Build()
	if err != nil {
		return "", err
	}
	mux := &http.ServeMux{}
	if err = shell.Mount(MuxRouter(mux)); err != nil {
		return "", err
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/overview", nil)
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		return "", errorfamily.Newf(
			errorfamily.Orchestration,
			goldenStatusCode,
			"overview answered with status %d",
			recorder.Code,
		)
	}

	return recorder.Body.String(), nil
}

// goldenTraceLines renders the fixture app once per datastar source and reduces each document to a trace line, naming a rejected build with the count of its details.
func goldenTraceLines(policy goldenPolicy, names ...string) []string {
	lines := make([]string, 0, len(goldenSources))
	for _, datastar := range goldenSources {
		var tail string

		source := "datastar-src=none"
		if datastar != "" {
			source = "datastar-src=" + datastar
		}
		policy.datastarSrc = datastar
		doc, err := goldenDocument(policy)
		if err != nil {
			tail = " rejected(" + strconv.Itoa(strings.Count(err.Error(), detailPrefix)) + ")"
		} else {
			tail = " " + goldenTrace(doc)
		}
		lines = append(lines, strings.Join(names, " ")+" | "+source+tail)
	}

	return lines
}
