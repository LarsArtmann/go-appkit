package appshell

import (
	"fmt"
	"strings"

	"github.com/larsartmann/templ-components/icons"
)

const (
	linkKind = "link"

	unknownGateFormat      = "unknown gate %q"
	unknownSectionFormat   = "unknown section %q"
	unknownIconFormat      = "unknown icon %q"
	patternProblemFormat   = "pattern %q: %s"
	duplicatePatternFormat = "duplicate pattern %q (first declared by page %s)"

	emptyPageHrefMessage   = "Page.Href returns an empty href"
	pageHrefPathMessage    = `Page.Href must return a path starting with "/"`
	listedNeedsHrefMessage = `a listed page needs an href: derive one from a "GET /path" pattern or set Page.Href`
	emptyLinkHrefMessage   = "empty href"
	emptyCarryParamMessage = "CarryParams contains an empty name"
	alsoActiveFormat       = `AlsoActive %q must start with "/"`
)

// problemSubject is the subject of a problem line: the bare ID, or "" when the ID is empty.
func problemSubject(id PageID) string {
	if id == "" {
		return emptySubject
	}

	return string(id)
}

// recordSets holds what the records established so far while the validation walks them.
type recordSets struct {
	known    map[PageID]bool
	sections map[SectionID]bool
	gates    map[GateName]bool
}

// newRecordSets collects the recorded sections and gates under their IDs.
func (b *Builder) newRecordSets(known map[PageID]bool) recordSets {
	sets := recordSets{known: known, sections: map[SectionID]bool{}, gates: map[GateName]bool{}}
	for _, decl := range b.sections {
		sets.sections[decl.section.ID] = true
	}

	for _, decl := range b.gates {
		sets.gates[decl.name] = true
	}

	return sets
}

// pageProblems lists every problem of the recorded pages in record order, each
// attributed to the owner that recorded the page. Requires and nav sections are
// checked against the recorded gates and sections. Every ID it accepts or
// reports is put into known, so a later page or link with the same ID is
// reported too.
func (b *Builder) pageProblems(known map[PageID]bool) []string {
	sets := b.newRecordSets(known)
	patterns := make(map[string]PageID)

	problems := make([]string, 0, len(b.pages))
	for _, decl := range b.pages {
		problems = append(problems, onePageProblems(sets, patterns, decl)...)
	}

	return problems
}

// onePageProblems lists every problem of one page, attributed to the owner that recorded it.
func onePageProblems(sets recordSets, patterns map[string]PageID, decl pageDecl) []string {
	page := decl.page
	pageID := problemSubject(page.ID)

	var problems []string

	add := func(message string) {
		problems = append(problems, attributed(decl.owner, problemLine(pageContextKey, pageID, message)))
	}

	pageIdentityProblems(sets, page, add)
	pageReferenceProblems(sets, page, add)
	pagePatternProblems(patterns, page, add)
	hrefPageProblems(decl, add)
	pageNavEntryProblems(page, add)

	sets.known[page.ID] = true

	return problems
}

// pageIdentityProblems reports an empty ID, a duplicate ID and a nil render function.
func pageIdentityProblems(sets recordSets, page Page, add func(string)) {
	if page.ID == "" {
		add(missingIDMessage)
	} else if sets.known[page.ID] {
		add(duplicateIDMessage)
	}

	if page.Render == nil {
		add(nilRenderMessage)
	}
}

// pageReferenceProblems reports an unknown gate, an unknown nav section and an unknown icon.
func pageReferenceProblems(sets recordSets, page Page, add func(string)) {
	if page.Requires != "" && !sets.gates[page.Requires] {
		add(fmt.Sprintf(unknownGateFormat, page.Requires))
	}

	if page.Nav != nil && page.Nav.Section != "" && !sets.sections[page.Nav.Section] {
		add(fmt.Sprintf(unknownSectionFormat, page.Nav.Section))
	}

	if page.Icon != "" && !icons.NameIsValid(page.Icon) {
		add(fmt.Sprintf(unknownIconFormat, page.Icon))
	}
}

// pagePatternProblems reports an unusable pattern and a duplicate pattern, and records the pattern.
func pagePatternProblems(patterns map[string]PageID, page Page, add func(string)) {
	for _, reason := range patternProblems(page.Pattern) {
		add(fmt.Sprintf(patternProblemFormat, page.Pattern, reason))
	}

	if page.Pattern != "" {
		if first, taken := patterns[page.Pattern]; taken {
			add(fmt.Sprintf(duplicatePatternFormat, page.Pattern, first))
		} else {
			patterns[page.Pattern] = page.ID
		}
	}
}

// pageNavEntryProblems reports an unusable AlsoActive prefix and an empty CarryParams name.
func pageNavEntryProblems(page Page, add func(string)) {
	for _, prefix := range alsoActivePrefixes(page) {
		if !strings.HasPrefix(prefix, pathSeparator) {
			add(fmt.Sprintf(alsoActiveFormat, prefix))
		}
	}

	for _, name := range page.CarryParams {
		if name == "" {
			add(emptyCarryParamMessage)
		}
	}
}

// alsoActivePrefixes returns the path prefixes that keep a listed page's row lit.
func alsoActivePrefixes(page Page) []string {
	if page.Nav == nil {
		return nil
	}

	return page.Nav.AlsoActive
}

// hrefPageProblems reports a supplied href that is unusable, and a listed page
// that has neither a supplied nor a derivable href. Page.Href is called once.
func hrefPageProblems(decl pageDecl, add func(string)) {
	page := decl.page
	if page.Href != nil {
		href := page.Href()
		switch {
		case href == "":
			add(emptyPageHrefMessage)
		case !strings.HasPrefix(href, pathSeparator):
			add(pageHrefPathMessage)
		}

		return
	}

	if page.Nav != nil {
		if _, ok := literalHref(page.Pattern); !ok {
			add(listedNeedsHrefMessage)
		}
	}
}

// linkProblems lists every problem of the recorded links in record order, each
// attributed to the contributor that recorded the link. Every link ID is put
// into known, whether or not the link has problems.
func (b *Builder) linkProblems(known map[PageID]bool) []string {
	sets := b.newRecordSets(known)

	var problems []string

	for _, decl := range b.links {
		link := decl.link
		pageID := problemSubject(link.ID)
		add := func(message string) {
			problems = append(problems, attributed(decl.owner, problemLine(linkKind, pageID, message)))
		}

		if link.ID == "" {
			add(missingIDMessage)
		} else if sets.known[link.ID] {
			add(duplicateIDMessage)
		}

		sets.known[link.ID] = true
		if link.Href == "" {
			add(emptyLinkHrefMessage)
		}

		if link.Requires != "" && !sets.gates[link.Requires] {
			add(fmt.Sprintf(unknownGateFormat, link.Requires))
		}

		if link.Nav != nil && link.Nav.Section != "" && !sets.sections[link.Nav.Section] {
			add(fmt.Sprintf(unknownSectionFormat, link.Nav.Section))
		}

		if link.Icon != "" && !icons.NameIsValid(link.Icon) {
			add(fmt.Sprintf(unknownIconFormat, link.Icon))
		}
	}

	return problems
}
