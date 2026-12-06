package appshell

import (
	"fmt"
	"strings"
)

const (
	datastarSrcNeededMessage = "%s needs a Datastar script URL: serve the datastar.js of " +
		"github.com/larsartmann/go-datastar/static from the app and pass its URL here " +
		"(appshell never emits the library's CDN default)"
	htmxSrcNeededMessage = "CSPNoInline forbids the inline embedded htmx; serve htmx from the app and pass its URL here"
	themeCSPMessage      = "CSPNoInline forbids the inline theme script; use ThemeCookie or ThemePreload"
	mobileNavCSPMessage  = "CSPNoInline forbids the drawer's inline script; use MobileRail or MobileStrip"
	contentRegionMessage = `must be an id without whitespace or "#"`
	unknownValueFormat   = "unknown value %d"
	missingIDMessage     = "missing ID"
	duplicateIDMessage   = "duplicate ID"
	missingNameMessage   = "missing name"
	duplicateNameMessage = "duplicate name"
	nilGateMessage       = "nil gate function"
	unknownSlotMessage   = "unknown slot (use header-status, header-action, sidebar-footer or tail)"
	nilRenderMessage     = "nil render function"
	assetNoURLMessage    = "asset without a URL"

	kindSection = "section"
	kindGate    = "gate"
	kindSlot    = "slot"

	emptySubject = `""`
)

// problems lists every problem of the recorded declarations and the Config, in a
// deterministic order: config, sections, gates, pages, links, slots, each in
// record order. Every line names the contributor that recorded the declaration.
func (b *Builder) problems() []string {
	known := make(map[PageID]bool)
	all := make([]string, 0, len(b.pages)+len(b.links)+len(b.sections)+len(b.gates)+len(b.slots))

	all = append(all, configProblems(b.cfg)...)
	all = append(all, b.sectionProblems()...)
	all = append(all, b.gateProblems()...)
	all = append(all, b.pageProblems(known)...)
	all = append(all, b.linkProblems(known)...)
	all = append(all, b.slotProblems()...)

	return all
}

// attributed prefixes a problem detail with the owner that recorded it.
func attributed(owner, detail string) string {
	return owner + problemSeparator + detail
}

// configProblems lists the problems of a Config, each attributed to the app.
func configProblems(cfg Config) []string {
	problems := enumAxisProblems(cfg)
	problems = append(problems, policyCombinationProblems(cfg)...)
	problems = append(problems, contentRegionProblems(cfg)...)

	return problems
}

// enumAxisProblems lists the problems of the six enum axes of a Config whose value is below zero or above its maximum.
func enumAxisProblems(cfg Config) []string {
	axes := []struct {
		field string
		value int8
		max   int8
	}{
		{"Runtimes", int8(cfg.Runtimes), int8(RuntimesBoth)},
		{"NavWiring", int8(cfg.NavWiring), int8(NavPartialSwap)},
		{"Theme", int8(cfg.Theme), int8(ThemePreload)},
		{"CSP", int8(cfg.CSP), int8(CSPNoInline)},
		{"MobileNav", int8(cfg.MobileNav), int8(MobileStrip)},
		{"DrawerTrigger", int8(cfg.NavSurfaces.DrawerTrigger), int8(DrawerTriggerInHeader)},
	}

	problems := make([]string, 0, len(axes))

	for _, axis := range axes {
		if axis.value < 0 || axis.value > axis.max {
			problems = append(problems, unknownValueProblem(axis.field, axis.value))
		}
	}

	return problems
}

// policyCombinationProblems lists the problems of the Config policy pairs that cannot be combined.
func policyCombinationProblems(cfg Config) []string {
	problems := make([]string, 0)

	datastar := cfg.Runtimes == RuntimesDatastar || cfg.Runtimes == RuntimesBoth
	if datastar && cfg.DatastarSrc == "" {
		problems = append(
			problems,
			configProblem("DatastarSrc", fmt.Sprintf(datastarSrcNeededMessage, datastarRuntimeName(cfg.Runtimes))),
		)
	}

	htmx := cfg.Runtimes == RuntimesHTMX || cfg.Runtimes == RuntimesBoth
	if htmx && cfg.CSP == CSPNoInline && cfg.HTMXSrc == "" {
		problems = append(problems, configProblem("HTMXSrc", htmxSrcNeededMessage))
	}

	if cfg.CSP == CSPNoInline && cfg.Theme == ThemeScript {
		problems = append(problems, configProblem("Theme", themeCSPMessage))
	}

	if cfg.CSP == CSPNoInline && cfg.MobileNav == MobileDrawer {
		problems = append(problems, configProblem("MobileNav", mobileNavCSPMessage))
	}

	return problems
}

// contentRegionProblems lists the problem of a Config ContentRegion that is not a bare element id.
func contentRegionProblems(cfg Config) []string {
	problems := make([]string, 0)

	if strings.ContainsAny(cfg.ContentRegion, " \t\n\r#") {
		problems = append(problems, configProblem("ContentRegion", contentRegionMessage))
	}

	return problems
}

// datastarRuntimeName returns the constant name of a Datastar-loading Runtimes.
func datastarRuntimeName(r Runtimes) string {
	if r == RuntimesDatastar {
		return "RuntimesDatastar"
	}

	return "RuntimesBoth"
}

// unknownValueProblem renders the problem of an enum axis holding no defined constant.
func unknownValueProblem(field string, value int8) string {
	return configProblem(field, fmt.Sprintf(unknownValueFormat, value))
}

// configProblem renders one Config problem, attributed to the app.
func configProblem(field, message string) string {
	return attributed(attributionOwnerApp, problemLine("config", field, message))
}

// sectionProblems lists the problems of the recorded sections in record order.
func (b *Builder) sectionProblems() []string {
	problems := make([]string, 0)
	seen := make(map[SectionID]bool)

	for _, decl := range b.sections {
		if decl.section.ID == "" {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindSection, emptySubject, missingIDMessage)),
			)

			continue
		}

		if seen[decl.section.ID] {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindSection, string(decl.section.ID), duplicateIDMessage)),
			)

			continue
		}

		seen[decl.section.ID] = true
	}

	return problems
}

// gateProblems lists the problems of the recorded gates in record order.
func (b *Builder) gateProblems() []string {
	problems := make([]string, 0)
	seen := make(map[GateName]bool)

	for _, decl := range b.gates {
		if decl.name == "" {
			problems = append(problems, attributed(decl.owner, problemLine(kindGate, emptySubject, missingNameMessage)))

			continue
		}

		if seen[decl.name] {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindGate, string(decl.name), duplicateNameMessage)),
			)

			continue
		}

		if decl.gate == nil {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindGate, string(decl.name), nilGateMessage)),
			)
		}

		seen[decl.name] = true
	}

	return problems
}

// slotProblems lists the problems of the recorded slot contributions in record order.
func (b *Builder) slotProblems() []string {
	problems := make([]string, 0)

	for _, decl := range b.slots {
		if !knownSlot(decl.slot) {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindSlot, string(decl.slot), unknownSlotMessage)),
			)
		}

		if decl.contribution.Render == nil {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindSlot, string(decl.slot), nilRenderMessage)),
			)
		}

		problems = append(problems, assetProblems(decl)...)
	}

	return problems
}

// assetProblems lists the assets of one slot contribution that have no URL.
func assetProblems(decl slotDecl) []string {
	problems := make([]string, 0)

	for _, asset := range decl.contribution.Assets {
		if asset.URL == "" {
			problems = append(
				problems,
				attributed(decl.owner, problemLine(kindSlot, string(decl.slot), assetNoURLMessage)),
			)
		}
	}

	return problems
}

// knownSlot reports whether the id is one of the Slot constants of the shell.
func knownSlot(id Slot) bool {
	switch id {
	case SlotHeaderStatus, SlotHeaderAction, SlotFooter, SlotTail:
		return true
	}

	return false
}
