package appshell

import "net/http"

const unknownPageMessage = "unknown page or link"

// frozenPage is one served page with the metadata Build derived from it.
type frozenPage struct {
	page Page
	meta PageMeta
}

// navEntry is one listed page or link as the navigation surfaces read it.
type navEntry struct {
	meta     PageMeta
	nav      NavEntry
	requires GateName
	carry    []string
}

// shellTables are the declarations Build froze: served pages, listed entries, sections, gates, slots and assets.
type shellTables struct {
	pages    map[PageID]*frozenPage
	order    []*frozenPage
	metas    map[PageID]PageMeta
	entries  []navEntry
	sections map[SectionID]Section
	gates    map[GateName]Gate
	slots    map[Slot][]SlotContribution
	assets   []Asset
}

// Shell is the frozen stage: the declarations of a Builder after Build, with no
// mutators. A Shell is safe for concurrent requests.
type Shell struct {
	cfg       Config
	contentID string
	detect    PartialDetector
	tables    shellTables
}

// newShell freezes the given tables under the given Config.
func newShell(cfg Config, tables shellTables) *Shell {
	return &Shell{
		cfg:       cfg,
		contentID: cfg.contentID(),
		detect:    cfg.detector(),
		tables:    tables,
	}
}

// PageMeta returns the frozen metadata of the page or link with the given ID.
// An ID that was never declared returns a Rejection with the code appshell.invalid.
func (s *Shell) PageMeta(id PageID) (PageMeta, error) {
	meta, ok := s.tables.metas[id]
	if !ok {
		return PageMeta{}, invalidRejection([]string{problemLine(pageContextKey, string(id), unknownPageMessage)})
	}

	return meta, nil
}

// IsPartial reports whether the request wants a partial answer, as the shell's
// own detector sees it. A history-restore request is always a document.
func (s *Shell) IsPartial(r *http.Request) bool {
	if isHistoryRestore(r) {
		return false
	}

	return s.detect(r)
}

// access evaluates the named gate for the request. An empty gate name allows,
// and a gate that is missing or answers outside the three verdicts hides.
func (s *Shell) access(requires GateName, r *http.Request) Access {
	if requires == "" {
		return AccessAllow
	}

	gate, ok := s.tables.gates[requires]
	if !ok || gate == nil {
		return AccessHide
	}

	verdict := gate(r)
	if verdict != AccessAllow && verdict != AccessLock {
		return AccessHide
	}

	return verdict
}
