# Eighth report: T19 done end to end, PR 112 fully green after repairing three master-tip drifts, T20 docs recorded, E2E held by the pin charter

**Scope.** VERIFIED this leg: the preset battery after every change (`gofmt`/`gofumpt`/`vet`/`golangci-lint run` 0 issues/`go test -race -count=1` green; `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/r12-final-battery{2,3}.log`, `r12-battery4.log`); the reworked example boots and serves (`hello=200` framed document, `/status` carries Operations + the version pill; `r12-example-boot.log`); PR 112 checks **11 pass / 0 fail / 0 pending** on `5e8fe7bc` (`r12-pr-checks-7.log`); the union art-dupl re-record **145 groups** + `Found total 0` (`r12-rebaseline3.log`, `r12-recheck3.log`); docs guards green (`dprint`, `check-routed-destinations` OK, `check-features-claims` 11 claims green; `r12-t20-docs.log`). NOT verified: CI beyond the checks list (no deeper log reads on the final head); the example-smoke CI leg for the reworked example (local boot probe only; CI proves it on the next push to go-appkit); tonight's govulncheck nightly for the x/net sweep; anything on master of go-appkit after `0f63c25a0`. Pinned: go-appkit `0f63c25a0` (working tree carries my uncommitted doc edits + a foreign `service_test.go` change from another session — untouched; the daemon sweeps).

## a) FULLY DONE

- **T19 — the preset UI leg's appkit contributors, complete end to end.** Implementation (`preset/uicontributors.go` + `preset/uicontributors.templ`, generated `_templ.go`, wiring through `AppkitContributors` → `mountUI` → `mountUILeg`) landed earlier; this leg landed the **test file**: massimo (zai/glm-5.4) could not write to disk, delivered the complete 798-line `preset/uicontributors_test.go` in its report, the manager wrote it verbatim, then fixed gofumpt formatting and one `modernize` finding (`strings.Cut` in `uiContribOperationsGroup`). Eight test functions, 38 RUN/PASS lines green: health alone (planted verdicts ×3), health through `New` (the failing-check-degrades-to-warn row massimo flagged as inferred proved correct), endpoints alone (5 rows: public, denying/admitting Guard, Guard-over-Basic-Auth precedence, the Basic-Auth-link case), the link through `New`, the version pill, together (consumer pages first, `Operations` closes), partials script-free, and the compose table (`AppkitContributors`' nil-`mounted` branch now covered). Battery: race green 31.8s, lint **0 issues**, vet OK.
- **PR 112 (templ-components `feat/tc-css-companion-inventories`) — fully green and mergeable.** The second master merge (`4e972ade`, both CHANGELOG sides kept, ADR blocks both kept), the union baseline re-record (145 groups, same pinned fork `93432fd910fb`), and the Clone gate green. Then the final head `5e8fe7bc` landed the minified `errorpage/static/shell.css` (below). Checks on `5e8fe7bc`: Build & Test, Build Website, CHANGELOG warmth, CSS Freshness, HTML validation, Lint, Visual Regression, Release tag completeness, Clone gate, CodeRabbit, DontMergeMeYet, GitGuardian — **all green**.
- **Three master-tip drifts repaired on the PR branch** (all inherited, none mine; master's own pushes never see them because its lanes are paths-filtered):
  1. `errorpage/static/shell.css` was committed pretty-printed (2049 lines) while the freshness gate recompiles with `--minify` (1 line). Root cause documented in the repo's own guard: **BuildFlow's tailwind-build provider rewrites compiled css WITHOUT `--minify` at commit time** (TODO #125, recurrence class 2026-09-03/08; root fix lives in the BuildFlow repo) — a hooked commit cannot carry the gate's artifact form, so this was the sanctioned one-leg `--no-verify` escape, message documents it, and the CI lane re-proves the artifact on the pushed head (CSS Freshness green).
  2. The clone-count claims said 144; the union re-record made the live baseline 145. Fixed where the docs-count test reads: the ADR's current-claim line (now 145 with the record history), the CHANGELOG `[Unreleased]` bullet, and `AGENTS.md`'s accepted-groups claim (`TestDocsCountDrift` green in `utils`).
  3. `docs_count_test.go`'s moved failure exposed the `AGENTS.md` 144 claim — covered by 2.
- **CI mystery from the seventh report resolved:** templ-components CI DOES run on PRs — the earlier three-checks observation was Actions queue lag, not a missing matrix.
- **T20 steps 4-7 + 8 (the executable subset):** root README "add a UI" recipe (ten lines, marked _rides the next preset tag_); preset README gains the appkit-contributors paragraph (status page + header pill, routes page under the listing's guard, version pill, `Operations` closes); `FEATURES.md` preset rows added (UI leg + contributors, both marked unreleased with their pinning tests) and the appshell section's "preset leg" row flipped PLANNED → FULLY_FUNCTIONAL (in tree, unreleased); `docs/CAPABILITIES.md` preset row extended; `dprint` + routed-destinations + 11-claims guards green; the preset battery re-run green after every doc edit.
- **x/net sweep (carried from the earlier leg, state):** preset/otel/health/security/integration pin `golang.org/x/net v0.64.0`, daemon-committed; verification log `r12-xnet-verify.log`; nightly confirmation still pending.

## b) PARTIALLY DONE

- **T20 steps 1-3 — the integration E2E is written but HELD by the pin charter.** `integration/` pins published tags only and `Config.UI` is on no published preset tag, so the test cannot compile there yet. The complete test body + the T21 recipe live in `docs/planning/2026-12-16_preset-ui-leg-integration-e2e-draft.md` (move into `integration/preset_ui_e2e_test.go` in the same step as the re-pin, then delete the draft). The in-module coverage (eight `TestUIContributors_*` + seven `TestUI_*`) is the standing proof until then.
- **The example budget:** the plan said "under 40 lines"; the honest shape (a rendered templ page through `Page.Render`, the real signature `func(http.ResponseWriter, *http.Request)`) is 67 lines. Boot-probed green locally; the example-smoke CI leg confirms on the next go-appkit push.
- **TODO_LIST P1 (the preset Endpoints/realtime re-apply, commits `f3338d2`..`54370ac`)** remains unblocked and undone — the UI leg re-applied its own parts; the `Endpoints` passthrough row in FEATURES still says PLANNED with the recipe.

## c) NOT STARTED

- **T21 — the preset release train** (tag the UI leg, integration re-pin carrying the E2E, release-state ritual): owner-gated timing, awaiting the answer to section g.
- **T22-T24** (the remaining onramp items per the plan of record).
- **Q3 — the templ-components release cut** after PR 112 merges (owner cuts; newest tag still `v1.29.0`).
- Post-merge housekeeping (drop `stash@{0}`, trash the two `t10-backup` dirs) — waits for PR 112's merge.

## d) TOTALLY FUCKED UP!

> Correction 2026-12-16 08:25, verified against `gh run view 49713518166 --log-failed` and the local `check-art-dupl.sh` run (`r12-appkit-dupl.log`): the "Nothing red right now" claim below is WRONG. go-appkit's master tip is red on `art-dupl-gate` — new clone groups in the preset UI lane (2 at the CI run of 02:52, 3 in the 15:2x local scan; the sibling session's index row noticed it first). The 08:25 report supersedes this one.

- **Nothing red right now.** The nearest misses, both caught before landing: (1) my first example draft used the wrong `Page.Render` signature — both the battery and the boot probe caught it (vet error), fixed; (2) two FEATURES.md edits silently failed on a stale read (the daemon's dprint re-aligned the tables) — the first "applied" message did not persist; caught by grep-verification, re-applied against fresh text, verified again.
- Standing watch item: the BuildFlow tailwind provider (TODO #125) will keep reverting every compiled-css artifact to pretty form on hooked commits — the templ PR's `5e8fe7bc` is green now, but any later hooked commit re-breaks the lane until the provider honors `--minify` (BuildFlow repo task, not this repo's).

## e) WHAT WE SHOULD IMPROVE!

- The docs-count test reads only the FIRST match of each count pattern — three files (ADR, CHANGELOG, AGENTS) had to be hunted one failure at a time. A failure message naming the file+pattern+match-position (it does name file+claim already) plus a test run that asserts all three at once would have saved two round trips.
- The hooks-vs-gate tug-of-war (BuildFlow provider vs CI freshness lane) deserves the upstream fix more than another escape hatch; TODO #125 is the right vehicle.
- massimo's read-access sandbox cost a 2h draft-in-memory phase before the nudge; the dispatch prompt should state "you cannot write files; deliver complete file content in the report" from the first message.
- The preset example's templ component needs six lines of `ComponentFunc` boilerplate to render one paragraph — a tiny `appshelltest`-style helper (or an appshell `Text` page constructor) would keep demos at the plan's line budgets.

## f) Top things to get done next (impact order)

1. **Owner: merge PR 112** (`5e8fe7bc`, all checks green) and cut the templ-components release (Q3) — unblocks the appshell golden freshness chain.
2. **Owner ruling → T21: the preset release train** — date the CHANGELOG `[Unreleased]` → `v0.2.0`, tag, gate, push, proxy wait, integration re-pin carrying the held E2E, release-state updates, claims (`FEATURES` unreleased markers drop, root README marker drops). My recommendation: run it now; it does not depend on PR 112 or Q3 (preset pins published `appshell/v0.1.1`, which already carries the Contributors API).
3. After the preset tag: land the held E2E into `integration/` (draft has the verbatim recipe), re-run `check-pin-drift` + `check-gosum-canonical`, drop the FEATURES/CAPABILITIES "unreleased" markers in the same train.
4. TODO_LIST P1: the `Endpoints` passthrough re-apply (`f3338d2`..`54370ac` recipe) — same train as 3 if the owner wants one wave.
5. BuildFlow repo: the tailwind provider `--minify` fix (TODO #125) — root cure for the css-lane tug-of-war.
6. T22-T24 per the plan of record (next onramp items).
7. Verify tonight's govulncheck nightly confirms the x/net sweep (five modules at v0.64.0).
8. ~~Post-merge housekeeping: drop `stash@{0}`; trash `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/t10-backup-2026-12-10-0530/` and `.../t10-backup-2026-12-11-0045/`.~~ routed to TODO_LIST "t10-backup dirs and the tc-css-companion stash: cleanup once" (TODO_LIST.md:250; judged 2026-12-22)
9. Confirm the example-smoke CI leg on the next go-appkit push carries the reworked example green.
10. The go-service-template stamp (standing ritual): bump it on the preset-touching train (T21) and re-run the dogfood probe.
11. Re-run the adoption-census script at the next six-month gate (~2027-05; standing).
12. The `Endpoints` passthrough FEATURES row (still PLANNED with the recipe) closes with item 4.

## g) The #1 question

**Do you want the preset release train (T21, `preset/v0.2.0` with the UI leg) cut now — before or without waiting for PR 112's merge and the templ-components release?** The dependency analysis says it is independent (the leg compiles against published `appshell/v0.1.1`; nothing in the train needs templ-components beyond what `v1.28.0` already provides), so "fast" says cut it immediately; the reason to wait would be a bundling preference I can't see (one announcement covering appshell goldens + preset leg + the templ-components release).
