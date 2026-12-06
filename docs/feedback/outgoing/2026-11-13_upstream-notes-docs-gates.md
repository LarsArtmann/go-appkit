# Upstream notes: docs-gates — three observations from the go-appkit corpus sweeps

**Status:** DRAFT — filing is USER-gated (target repo: github.com/Artmann-Technologies/docs-gates, own-tools repo; premise verified against the binary's behavior across the 2026-11-02..13 sweeps). These are behavior notes, not bugs — each with a suggested direction.

## Note 1 — routed≠resolved: `→ routed` markers satisfy routing but not freshness

An item carrying `**→ routed — <destination>**` counts as disposed for the
ROUTING gate (no unrouted open rows) but stays OPEN for FRESHNESS (closes
only on `~~` or `<!-- fresh:skip`). Consequence: a routed item whose
destination row is later purged loses its living-line anchor and resurfaces
as UNHARVESTED in `--audit-all` — the strict parser then flags the
latest-per-module list as malformed ("unparseable entries").

Suggested direction: document the dual semantics prominently (the go-appkit
AGENTS corpus now carries a hand-strike recipe: `~~sentence~~ done —
<evidence> **→ routed …**`), or let an anchored routed marker with a
destination that still exists count as resolved-for-freshness.

## Note 2 — strict latest-per-module list format is undocumented

`check-pin-drift.sh`'s claims parser rejects annotated entries in the
AGENTS.md Latest-per-module line: `preset v0.1.1 — <prose>` fails
("unparseable entries (strict list)") while bare `preset v0.1.1` parses.
The accepted grammar (comma-separated bare `name vX.Y.Z` entries, one
line) deserves a line in the failure output — the current message names the
offense, not the accepted shape.

## Note 3 — DF genericity drifts as living docs grow

The DF<8 distinctiveness threshold counts LINES across
TODO_LIST/ROADMAP/CHANGELOG(/AGENTS). Every new living-doc line pushes
historical item tokens toward genericity — a harvest that was valid at
mint time can silently DECAY into accidental-overlap (audit-all then
resurfaces the item with "only generic tokens matched"). `--pre-flight`
catches WOULD-DRIFT for lines about to land; there is no equivalent
post-hoc sweep for items whose anchors DECAYED (we hit one: an item routed
to a TODO row purged in a later wave). Suggested direction: an
`--audit-all --decay-report` mode listing items whose only anchors are
generic (DF>=8) so sweeps can re-anchor them before they resurface as
regressions.

## Note 4 (added 2026-12-06) — `archive` counts struck section f items as open

`docs-gates archive` decides with `len(docsfreshness.ExtractItems(...))` in
`internal/docsarchive/docsarchive.go` (docs-gates checkout `3ef15eb`, read
2026-12-05): an item counts as open whether or not it carries a strike. A
report whose section f is fully struck is therefore never a candidate, while a
report without section f is, and the verb's banner would claim a green
`audit-all` for it. Verified with a scratch probe against the verb's own
extraction (2026-12-05). In go-appkit this blocked the whole archive ritual:
43 reports were unarchived against a threshold of 15, and the only reports the
verb could have moved were the three without section f. The ritual ran by hand
instead (`docs/agents/status-report-judge-pipeline.md`): 15 reports archived
2026-12-06 after every section f item got a judged verdict.

Suggested direction: let `archive` count only unstruck items (the same closure
rule freshness applies: `~~` or `<!-- fresh:skip`), and print the count it used
per report so a refused report names its open items.

## Note 5 (added 2026-12-06) — proposal: a disposition pass as two verbs

The gap behind Note 4 is that nothing between `annotate` and `archive` decides
an open item. go-appkit now runs that pass by hand and it is generic: a
read-only judge writes one verdict per item into a TSV (done with a read
`path:line`, rejected with a source, routed to the OPEN or PARTIAL row that
owns it, harvested, moot), a validator-applier refuses what it cannot check
(unknown hash, missing path, closed or wrong target row, quote not in the row)
and strikes the item in annotate.go's prose shape, and an archive step prepends
the banner, moves the file, rewrites the index and re-points references. Two
verbs would make it fleet tooling: `docs-gates disposition <report>` (emit the
judge prompt and the item list; apply a verdicts TSV with the same validation)
and an `archive` that honors Note 4. The reference implementation (ten Python
files, about 1,400 lines) is machine-local until then; the recipe is in the
go-appkit repo.

## Provenance

All three observed 2026-11-13 in go-appkit's docs-health full pass (128
reports replayed, 693 living lines; the battery otherwise green 5/5).
