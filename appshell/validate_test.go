package appshell

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func validateRender(*http.Request) (templ.Component, error) {
	return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
}

type validateContributor struct{}

func (validateContributor) Name() string { return "webphone" }

func (validateContributor) Mount(b *Builder) {
	b.Section(Section{})
	b.Gate("admin", nil)
	b.Slot("bogus", SlotContribution{Assets: []Asset{{}}})
}

func validateBuildText(t *testing.T, mutate func(*Builder), cfg Config) string {
	t.Helper()

	b := New(cfg)
	mutate(b)
	_, err := b.Build()
	if err == nil {
		return ""
	}

	return err.Error()
}

func validateAssertLines(t *testing.T, text string, wants ...string) {
	t.Helper()

	last := -1
	for _, want := range wants {
		at := strings.Index(text, want)
		if at < 0 || strings.Count(text, want) != 1 {
			t.Errorf("line %q appears %d times in\n%s", want, strings.Count(text, want), text)
		}
		if at < last {
			t.Errorf("line %q is out of order in\n%s", want, text)
		}
		last = at
	}
}

func TestConfigUnknownValues(t *testing.T) {
	t.Parallel()

	cases := []struct {
		field string
		cfg   Config
	}{
		{"Runtimes", Config{Runtimes: Runtimes(9)}},
		{"NavWiring", Config{NavWiring: NavWiring(9)}},
		{"Theme", Config{Theme: ThemePolicy(9)}},
		{"CSP", Config{CSP: CSPPosture(9)}},
		{"MobileNav", Config{MobileNav: MobileNav(9)}},
		{"DrawerTrigger", Config{NavSurfaces: NavSurfaces{DrawerTrigger: DrawerTriggerPlacement(9)}}},
	}

	for _, tc := range cases {
		t.Run(tc.field, func(t *testing.T) {
			t.Parallel()

			want := fmt.Sprintf("app: config: %s: unknown value 9", tc.field)
			validateAssertLines(t, validateBuildText(t, func(b *Builder) {}, tc.cfg), want)
		})
	}
}

func TestConfigMessages(t *testing.T) {
	t.Parallel()

	datastarLine := `app: config: DatastarSrc: RuntimesDatastar needs a Datastar script URL: serve the datastar.js of ` +
		`github.com/larsartmann/go-datastar/static from the app and pass its URL here (appshell never emits the library's CDN default)`
	regionLine := `app: config: ContentRegion: must be an id without whitespace or "#"`
	cases := []struct {
		name string
		cfg  Config
		want string
	}{
		{"datastar", Config{Runtimes: RuntimesDatastar}, datastarLine},
		{
			"both-no-src",
			Config{Runtimes: RuntimesBoth},
			strings.Replace(datastarLine, "RuntimesDatastar", "RuntimesBoth", 1),
		},
		{
			"htmx",
			Config{Runtimes: RuntimesBoth, DatastarSrc: "/d.js", CSP: CSPNoInline},
			"app: config: HTMXSrc: CSPNoInline forbids the inline embedded htmx; serve htmx from the app and pass its URL here",
		},
		{
			"theme",
			Config{CSP: CSPNoInline},
			"app: config: Theme: CSPNoInline forbids the inline theme script; use ThemeCookie or ThemePreload",
		},
		{
			"mobile",
			Config{CSP: CSPNoInline},
			"app: config: MobileNav: CSPNoInline forbids the drawer's inline script; use MobileRail or MobileStrip",
		},
		{"region-space", Config{ContentRegion: "a b"}, regionLine},
		{"region-hash", Config{ContentRegion: "a#b"}, regionLine},
		{"valid", Config{
			Runtimes: RuntimesBoth, DatastarSrc: "/d.js", HTMXSrc: "/h.js", CSP: CSPNoInline,
			Theme: ThemeCookie, MobileNav: MobileRail, NavSurfaces: NavSurfaces{DrawerTrigger: DrawerTriggerInHeader},
		}, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			text := validateBuildText(t, func(b *Builder) {}, tc.cfg)
			if tc.want == "" && strings.Contains(text, "config") {
				t.Errorf("unexpected config problem in %s", text)
			}

			validateAssertLines(t, text, tc.want)
		})
	}
}

func TestRecordProblemsInOrder(t *testing.T) {
	t.Parallel()

	noop := func(*http.Request) Access { return AccessAllow }
	text := validateBuildText(t, func(b *Builder) {
		b.Section(Section{})
		b.Section(Section{ID: "a"})
		b.Section(Section{ID: "a"})
		b.Gate("", noop)
		b.Gate("g", noop)
		b.Gate("g", noop)
		b.Gate("n", nil)
		b.Slot("nope", SlotContribution{})
		b.Slot(SlotTail, SlotContribution{})
		b.Slot(SlotTail, SlotContribution{Render: validateRender, Assets: []Asset{{}}})
	}, Config{ContentRegion: "x y"})

	validateAssertLines(t, text,
		`app: config: ContentRegion: must be an id without whitespace or "#"`,
		`app: section: "": missing ID`,
		"app: section: a: duplicate ID",
		`app: gate: "": missing name`,
		"app: gate: g: duplicate name",
		"app: gate: n: nil gate function",
		"app: slot: nope: unknown slot (use header-status, header-action, sidebar-footer or tail)",
		"app: slot: nope: nil render function",
		"app: slot: tail: nil render function",
		"app: slot: tail: asset without a URL",
	)
}

func TestAttributionValidAndIdempotent(t *testing.T) {
	t.Parallel()

	contributed := validateBuildText(t, func(b *Builder) {
		b.Section(Section{})
		b.Contribute(validateContributor{})
	}, Config{})
	validateAssertLines(t, contributed,
		`app: section: "": missing ID`,
		`webphone: section: "": missing ID`,
		"webphone: gate: admin: nil gate function",
		"webphone: slot: bogus: unknown slot (use header-status, header-action, sidebar-footer or tail)",
		"webphone: slot: bogus: nil render function",
		"webphone: slot: bogus: asset without a URL",
	)

	b := New(Config{})
	b.Section(Section{ID: "main"})
	b.Gate("public", func(*http.Request) Access { return AccessAllow })
	b.Slot(SlotHeaderAction, SlotContribution{Render: validateRender, Assets: []Asset{{URL: "/a.js"}}})
	shell, err := b.Build()
	if err != nil || shell == nil {
		t.Fatalf("valid builder: shell=%v err=%v", shell, err)
	}

	bad := New(Config{ContentRegion: "x y"})
	bad.Slot("x", SlotContribution{})
	_, first := bad.Build()
	_, second := bad.Build()
	if first == nil || first.Error() != second.Error() {
		t.Errorf("Build is not idempotent: %q vs %q", first, second)
	}
}
