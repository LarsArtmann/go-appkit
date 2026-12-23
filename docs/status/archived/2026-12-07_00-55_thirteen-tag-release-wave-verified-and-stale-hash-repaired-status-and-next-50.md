> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status report — the thirteen-tag release wave, verified and repaired

**Session:** 2026-12-06 ~22:45 to 2026-12-07 00:55 CET (the release order crossed local midnight).
**Trigger:** owner instruction "Release what is ready to release!"
**Verdict:** 13 tags published and verified on origin; two real defects found and fixed en route (one of them self-inflicted); one module deliberately held back; one cross-repo ritual done but left unpushed.

---

## 0. Executive summary

Every module with an `[Unreleased]` section was cut in one wave:

| Module               | Tag       | Bump  | Content                                                                                                                                                                                                                                                                                                        |
| -------------------- | --------- | ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| core                 | `v0.14.0` | minor | route registry (`Service.Handle`/`HandleFunc`/`Routes` over `httputil/endpoints` v0.1.0) + opt-in authenticated `GET /endpoints` (H8 answered), `MetricsConfig.AggregatesOnly` (closes #60), mux-rejected framework route → `appkit.route_rejected` construction Rejection instead of a panic, httputil v1.9.0 |
| health               | `v0.4.0`  | minor | `WithStrictReadiness` (new exported API, had NO CHANGELOG entry — added), dashboard-less-mount boot panic fix, go-health v0.10.0 GET-qualified probe routes                                                                                                                                                    |
| httpx                | `v0.3.0`  | minor | `WithStatus` + `Status[T]` (go-appkit#61)                                                                                                                                                                                                                                                                      |
| preset               | `v0.1.2`  | patch | go-appkit#85 boot panic, go-appkit#84 env-strict profile never reaching the builder, dependency sweep                                                                                                                                                                                                          |
| security             | `v0.3.1`  | patch | httputil v1.9.0 sweep, zero API delta                                                                                                                                                                                                                                                                          |
| otel                 | `v0.4.1`  | patch | `go 1.27` floor (#106) + sweep, zero API delta                                                                                                                                                                                                                                                                 |
| flightrecorder       | `v0.2.1`  | patch | sweep, zero API delta                                                                                                                                                                                                                                                                                          |
| flightrecorderhealth | `v0.1.8`  | patch | go-health v0.10.0 + floor, zero API delta                                                                                                                                                                                                                                                                      |
| realtime             | `v0.2.1`  | patch | go-sse v0.7.0 sweep, zero API delta                                                                                                                                                                                                                                                                            |
| docs                 | `v0.3.5`  | patch | catalog v4.15.1 + `go 1.27.2`, zero API delta                                                                                                                                                                                                                                                                  |
| errorpages           | `v0.1.4`  | patch | templ-components/errorpage v1.27.2, zero API delta                                                                                                                                                                                                                                                             |
| config               | `v0.1.2`  | patch | indirect sweep + floor, zero API delta                                                                                                                                                                                                                                                                         |
| systemd              | `v0.2.1`  | patch | sweep, zero API delta                                                                                                                                                                                                                                                                                          |

**Not released, on purpose**

- `cqrs` — no cut. Its only change since `cqrs/v0.11.0` is a package split (`eventservice.go` → `engine.go` + `eventconfig.go`), and the order-insensitive `go doc -all` diff is zero lines. It also carries no `[Unreleased]` section, so a cut would have nothing to write.
- `appshell` — no cut. Two independent reasons: AGENTS.md reserves the first tag as the owner's act, and design note §11.3 says the contract changes the spikes forced must land in section 4 (v5) before an API is frozen by a tag.
- `integration` — never released by charter.

**Bump method:** `git archive <old-tag>` extract + `go doc -all` per package, compared as a sorted line set (order-insensitive, so file moves and doc reflows do not fake a break). Additions only where claimed; the only removed line anywhere was a doc-comment reflow in flightrecorder/config/health.

---

## a) FULLY DONE

1. **Readiness assessment.** Established that CI's "1 of last 5 not green" was entirely the designed `ci-preflight` red (missing SSH secret) — verified on both failing runs (`47695944491`, `47678841241`). No real red was being released over.
2. **Per-module unreleased inventory.** Committed-since-tag counts for all 16 module dirs, then a non-markdown diff per module to separate daemon doc churn from real code deltas.
3. **API-break verification** for 14 modules (core + 12 satellites + cqrs) via old-tag archive vs working tree.
4. **Found and fixed an undocumented API**: `health/strict_readiness.go` (`WithStrictReadiness`) was in the tree with tests but no CHANGELOG entry. It is a new exported symbol, so health became a **minor** bump and gained a proper `### Added` entry. This is the single most valuable finding of the session: the release gate would have shipped a feature silently.
5. **13 CHANGELOGs dated** `[Unreleased] → [X.Y.Z] - 2026-12-07` (the date was corrected once, see `d`).
6. **httpx CHANGELOG category fixed**: `WithStatus`/`Status[T]` sat under `### Changed` while being a new exported API; moved to `### Added` ahead of a minor bump.
7. **Release-state docs updated**: AGENTS.md "Latest per module" list + a new dated wave bullet; FEATURES.md (10 `Shipped through` claims, 6 `UNRELEASED` row markers, the core/health/httpx/preset sections, the parked-preset paragraph); `docs/CAPABILITIES.md` (`As of` block + four `Since` cells); `docs/agents/module-details.md` (core rows, frh deps, health deps); `docs/review/libs/endpoints.md`; `docs/drafts/strict-env-degrades-to-standard.md`; TODO_LIST.md header.
8. **Repo-wide `unreleased` grep** for the new contract (the "contract-string changes need a repo-wide grep" rule) and every living hit fixed.
9. **integration re-pinned** to all 13 tags in `go.mod` + the `documentedPins` fixture, `go mod tidy` (graph gained `httputil/endpoints` as indirect).
10. **Integration E2E run twice**: once resolving the local tags (insteadOf rewrite), once resolving the **proxy-served** bits in a fresh `GOMODCACHE`. Both green (~7.9s).
11. **Full pre-tag gate GREEN** over all 13 tags (`PRE-TAG GATE GREEN … safe to push`), with the integration leg correctly `DEFERRED` in the release window.
12. **13 tags pushed** (`git push origin <13 tags>`), foreign-tag guard green (92 local tags, all this repo's).
13. **Master pushed twice**: the code-bearing tree, then the origin-truth inventory refresh. Working tree clean, 0 commits ahead of origin.
14. **Checksum repair**: discovered integration's `go.sum` held the hashes of the _first-cut_ tags (the wave crossed midnight, so CHANGELOGs were re-dated and the tags re-cut). Stripped 24 stale lines, re-resolved through `proxy.golang.org` + `sum.golang.org` in a fresh `GOMODCACHE`; `check-gosum-canonical` green.
15. **Module inventory regenerated twice** — once in the release window (local-only column populated, which is what `check-module-inventory` demands at gate time) and once post-push (every module reports its newest tag as published).
16. **Fresh-consumer proxy check**: `docs/recipes/_proxycheck/main.go` over all 13 tags → **13/13 PASS** (throwaway module, `go get` exact tag, blank import, build).
17. **Post-push guards green**: `check-pin-drift` (no NOTEs left), `check-features-claims` (10 claims), `check-module-inventory`, `check-tagged-changelogs` (13), `check-go-directives`, `check-module-licenses`, `check-gosum-canonical`.
18. **CI on the released tree** (`ad9e1c673`): 49 jobs, **47 success, 1 skipped** (`structure-linter`, rides ci-preflight), **1 failure** — the designed `ci-preflight`.
19. **Two latent landmines defused in the docs**:
    - The TODO_LIST P1 "re-apply the parked preset half" recipe said `git restore --source=54370ac --worktree -- preset/`; that commit predates the #84/#85 fixes, so the documented command would have silently reverted 12 files and deleted both fixes. Rewritten to a port-the-hunks recipe with the hazard named.
    - The AGENTS gotcha "No satellite may use UNRELEASED core API" and the 13-decision questionnaire line both still said the endpoints seam was unreleased; both updated to `SHIPPED as core v0.14.0`.
20. **Self-inflicted go.sum pollution cleaned**: an inspection run with `GOFLAGS=-mod=mod` added 318 `/go.mod` hash lines across 13 modules; `go mod tidy` removed exactly those 318 lines and nothing else (verified as a net-zero diff before commit).
21. **Cross-repo ritual executed**: `go-service-template` bumped to the new tuple (preset v0.1.2, core v0.14.0, httpx v0.3.0, cqrs v0.11.0, config v0.1.2), `go mod tidy`, `go build`, **dogfood probe clean** (endpoint matrix, classified `server.listen_failed`, drain phases under load), `vendorHash.nix` recomputed (`sha256-kom5CL…`), **`nix build .#app` green**, AGENTS stamp + CHANGELOG entry + blocked TODO row 22 retired. Committed locally as `3bc0677`.
22. **Evidence kept off `/tmp`** as the AGENTS gotcha demands (`~/.cache/go-appkit/release-2026-12-06/`): api-diff, verify-all ×2, gate ×2, gosum ×2, pushes, integration tests, proxycheck, nix logs.

---

## b) PARTIALLY DONE

1. **`docs-gates` corpus gates were not run at all** (annotate/audit-all/cadence). The previous session reported `audit-all` 84 unharvested and `cadence` 31 unarchived against a threshold of 15; this session did not touch or measure them. The new report is not harvested either (see `f`).
2. **`scripts/tag-module.sh` was NOT used.** Its `--tidy-integration` path tidies integration _before_ it creates the tags, so for a multi-tag wave it can only fail (`unknown revision v0.14.0`); and its insteadOf rewrite is `git config --local`, which does **not** reach the module-cache clone `go` actually runs git in (I burned one attempt on exactly that). I did the dance by hand and used the script's two guards (`pre-tag-checks.sh`, `check-push-order.sh`) directly. The script is now known-broken for the documented flow and nothing records it yet except this report.
3. **`verify-all.sh` was re-run only once** (before tagging, 15 modules). After the go.sum tidy sweep and the go.sum repair I re-ran **only** integration, on the argument that removing sum lines cannot change a module graph. True, but unproven for the satellite binaries in the final tree.
4. **The template's Dependabot PR #122** (`dependabot/go_modules/integration/…`, opened 23:30) was left alone. It was opened against the pre-release pins and is very likely stale or red by construction now.
5. **The release narrative is split across heuristic daemon commits.** Four of my prep steps landed as `chore: auto-commit N changed file(s) (heuristic)` before I could commit deliberately (the daemon commits the working tree regardless of my staged set, and it did so even while my own commit was being blocked by a guard). The tags carry real messages, `git log` does not.
6. **`files` I edited via `sed` instead of the edit tool**: 13 CHANGELOG headings, four doc files' date strings, and the integration go.sum. Verified by diff afterwards in every case, but it is not the house pattern.

---

## c) NOT STARTED

1. **GitHub Releases** for any of the 13 tags. `gh release list` returns empty: this repo has never created one, so I followed precedent rather than the `go-release` skill's Phase 7. Policy question in `g`.
2. **pkg.go.dev render checks** for the 13 module pages (explicitly a separate, slower ritual per `docs/recipes/fresh-consumer-proxy-check.md`; the proxy is the contract, renders are not).
3. **govulncheck** on the released tree (root, otel, preset, cqrs, integration). The nightly job is the standing net; this session did not run it and did not check the nightly result.
4. **Structure linter**: `structure-linter` was _skipped_ in the CI run (private binary behind the missing SSH secret) and I did not run `scripts/check-structure-linter.sh` locally. The release therefore has no structure-lint verdict at all.
5. **appshell v0.1.0** (held, see `g`).
6. **preset's own family pins** were not refreshed. preset v0.1.2 still declares health v0.3.2, errorpages v0.1.3, otel v0.4.0, realtime v0.2.0, security v0.3.0, systemd v0.2.0 — which is exactly what the template's MVS resolved. Honest, but stale: a consumer of preset v0.1.2 gets those older siblings transitively.
7. **Satellite core pins** were not raised from core v0.13.1 to v0.14.0 (deliberate: no gate requires it and it would have forced a local-tag resolution dance in nine modules). Consequence documented below.
8. **cqrs-htmx / go-cqrs-lite pin refresh in integration** (cqrs-htmx v4.19.1, catalog v4.16.1, …) — out of scope for this wave and not measured against upstream.
9. **The new `GET /endpoints` surface has no integration E2E through a published tag** — core's own unit tests (13) cover it; the composition-level pin is untested.
10. **`WithStrictReadiness` is not documented in `health/README.md`** — I added it to the CHANGELOG and FEATURES table only.

---

## d) TOTALLY FUCKED UP (all repaired, but three were self-inflicted)

1. **I polluted 13 `go.sum` files.** My API-diff script exported `GOFLAGS=-mod=mod` and then ran `go list`/`go doc` in every module, which recorded 318 dependency `/go.mod` hashes. Caught only because the pre-commit hook refused the commit and I traced the guard list by hand. Repair: `go mod tidy` in all 15 modules, verified as exactly `318 deletions, 0 insertions`. **Never use `-mod=mod` for read-only inspection.**
2. **I cut the tags before checking the clock.** I dated every CHANGELOG `2026-12-06` and tagged at 23:44 local; by the time the gate ran it was 00:13 on 2026-12-07, and `check-tagged-changelogs` failed all 13 ("section date drift"). Repair: re-dated 13 CHANGELOGs + 6 narrative dates, deleted and re-created 13 local-only tags. **`date` first, then date the CHANGELOG.** (The tags were never pushed, so no published tag moved.)
3. **The re-cut poisoned integration's `go.sum` — and my own integration test did not catch it.** The tag zip contains the module's `CHANGELOG.md`, so the re-cut changed the bytes of all 13 artifacts. Integration's `go.sum` kept the first-cut hashes. `go test ./... -race` still passed because the extracted module directory was already in the build cache and was reused without re-hashing. Every fresh consumer build would have died with `SECURITY ERROR`. Caught only by `check-gosum-canonical.sh integration` **after** the tags were on origin. Repair: strip 24 sum lines, fresh `GOMODCACHE`, tidy through the proxy, `check-gosum-canonical` green, E2E re-run against the proxy bytes.
4. **I piped the first commit attempt through `tail -20`** and lost the guard failure that blocked it — the exact "never pipe verify output" rule in AGENTS.md. Cost one full re-diagnosis of nine guards by hand.
5. **I trusted `git config --local url.….insteadOf`** for the local-tag resolution. `go` runs `git` inside `$GOMODCACHE/cache/vcs/<hash>`, a _different_ repository, so only `--global` takes effect. One wasted tidy run and a confusing `unknown revision` error.
6. **The module cache fought back**: the extracted module dirs are `dr-xr-xr-x` and the mount-level trash bin refused the rename. Purging the poisoned entries took a `chmod -R u+w` + move-into-trash dance (12 of 13 dirs; `config@v0.1.2` had no extracted dir). `rm -rf` was correctly refused by the session guard.
7. **Incidental formatting commit in the template**: `dprint fmt` in `go-service-template` also reformatted `.config/metadata.yaml` (list indentation), which has nothing to do with the release. I committed it with the stamp rather than reverting a formatter-consistent change — defensible, but it is unrelated noise in a dated commit.

---

## e) WHAT WE SHOULD IMPROVE

1. **The release ritual has no clock step.** Add "run `date`; the CHANGELOG date must equal the tag date" as an explicit step, or better: have `tag-module.sh` rewrite the section date from `date +%F` at tag time and fail if the CHANGELOG has a different date. The guard already detects it; it should be impossible to author.
2. **`tag-module.sh` is broken for multi-tag waves.** Its `--tidy-integration` runs before tags exist and its rewrite is local-scope. Reorder (tags → tidy → gate → push) and make the rewrite `--global`, or delete the flag and document the by-hand dance I actually executed.
3. **A re-cut must invalidate the module cache.** Add to the gotcha: re-cutting a _local_ tag requires purging `cache/download/<module>/@v/<ver>.*` **and** the extracted `$GOMODCACHE/<module>@<ver>` dir **and** `cache/vcs/<clone>`, otherwise `go test` passes against the old bytes and only the canonical check catches it. This session's incident is a second, distinct mechanism from the published re-tag one.
4. **Never inspect modules with `-mod=mod`.** Any script that only reads API surface must run with `-mod=readonly` (the default) and, if sums are missing, be treated as a finding rather than silently fixed.
5. **New exported API must not enter `[Unreleased]` without a CHANGELOG line.** `WithStrictReadiness` sat in the tree, tested, undocumented. A cheap guard: diff `go doc -all` against the newest tag on every commit and fail when an exported symbol has no CHANGELOG mention. (The API-diff script written this session is 80% of that.)
6. **Deliberate commits beat daemon commits.** Four prep commits were swept up as `chore: auto-commit (heuristic)`. Commit each logical step immediately after verifying it, not at the end of a batch; the daemon owns an uncommitted tree within minutes.
7. **Cross-repo dependents should be part of the release checklist, not memory.** preset's stale family pins and the template's tuple are the same fact seen twice. A "who consumes this tag" step (the `check-consumer-claims` machinery already knows how to look) would have made preset's staleness visible.
8. **The single permanent red should be retired.** `ci-preflight` has been the only failure on every run for weeks; it trains everyone, human and agent, to discount a red CI. Either restore the secret or split the job so the desk is genuinely green.

---

## f) UP TO 50 THINGS TO GET DONE NEXT

1. ~~Push the two `go-service-template` commits (`3bc0677` + the daemon's go.mod bump) — held only because nothing asked me to push another repo.~~ done — The go-service-template tip is pushed and far past the held tuple (verified in the foreign clone), and this repo's ninth report records the template probe green on preset v0.2.0 — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:8
2. ~~Decide GitHub Releases for the wave (see `g`); if yes, 13 release pages generated from the CHANGELOG bullets.~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups of the 202" (TODO_LIST.md:57; judged 2026-12-22)
3. ~~Run `pkg.go.dev` render checks for the 13 new tags and record the outcome.~~ routed to TODO_LIST "Watchlist refresh (standing; swept 2026-10-13, v7 T24" (TODO_LIST.md:237; judged 2026-12-22)
4. ~~Run govulncheck on root/otel/preset/cqrs/integration at the released tree; record.~~ moot — No released-tree govulncheck record was ever filed, but the standing nightly workflow has scanned the tree continuously since (red 2026-12-12..14, triaged and swept green by the 2026-12-16 x/net train), so a one-off released-tree scan record no longer applies
5. ~~Run `scripts/check-structure-linter.sh` locally (CI skipped it) and record the verdict.~~ done — scripts/check-structure-linter.sh ran locally at 0 findings on 2026-12-08 23:05 and the verdict is recorded — 2026-12-08_11-48_appshell-release-closed-out-templ-hygiene-proxy-wait-push-order-and-the-usage-wall-status-and-next-24.md:82
6. ~~Fix `tag-module.sh`: reorder `--tidy-integration` after tag creation, switched to `--global` insteadOf, or delete the flag.~~ done — The repair landed: --tidy-integration now runs after tag creation and resolves through a GIT_CONFIG_* environment rewrite instead of a git config, proven live 2026-12-08 — scripts/tag-module.sh:12
7. ~~Add the tag-date step/automation to the ritual (kill the midnight class).~~ done — Release-ritual step 2 now opens with run-date-first and a train crossing midnight re-dates before it tags — AGENTS.md:149
8. ~~Extend the AGENTS stale-cache gotcha with the local-re-cut variant + the exact purge recipe (written this session).~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-22)
9. ~~Land the `go doc -all` API-diff script as `scripts/check-api-delta.sh` and wire it into the pre-tag gate with `--expect-additions-only`.~~ routed to TODO_LIST "Release ritual step 1: file the `go doc -all` diff" (TODO_LIST.md:55; judged 2026-12-22)
10. ~~Apply the parked preset route-registry adoption (P1) by porting hunks; core v0.14.0 unblocked it.~~ done — The parked preset route-registry adoption shipped in preset v0.2.0 (endpoints passthrough with route listing, four tests, integration E2E through the published tag) once core v0.14.0 ended the park — preset/config.go:59
11. ~~Re-pin preset's family deps and cut preset v0.1.3 (or fold into the P1 train).~~ done — Folded into the P1/UI train as preset v0.2.0 instead of v0.1.3, with every family pin at its newest tag — preset/go.mod:7
12. ~~Raise satellite core pins to v0.14.0 in one train.~~ done — Every satellite requiring core now pins go-appkit v0.14.0, raised in the same-window pin sweep the wave record names — health/go.mod:6
13. ~~Tag appshell v0.1.0 once `g` is answered; before that, land design-note §11.3 → v5.~~ done — appshell v0.1.0 was tagged on this commit and published 2026-12-07, the held owner question resolved by cutting with no contract change; commit 345398aa3
14. ~~Add `authed GET /endpoints` coverage to integration (consumer-visible surface, currently unit-only).~~ done — integration pins the authed GET /endpoints composition E2E through the published core v0.14.0 tag (401 without credentials, 200 JSON/HTML with Basic Auth) — integration/endpoints_e2e_test.go:3
15. ~~Document `WithStrictReadiness` in `health/README.md` with a two-line recipe.~~ done — health/README.md documents WithStrictReadiness with a two-line recipe and its test pins — health/README.md:117
16. ~~Refresh integration's cqrs-htmx/go-cqrs-lite pins against upstream tags.~~ done — Integration now pins cqrs-htmx v4.20.0 (the newest published tag) and current go-cqrs-lite tags; the re-pin landed 2026-12-19 in da5acf17a — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:7
17. ~~Reconcile Dependabot PR #122 against the new pins (close or rebase).~~ done — PR #122 is closed unmerged per the recorded truth (closed 2026-12-07), resolving the reconcile-or-rebase ask — TODO_LIST.md:166
18. ~~Retire or fix `ci-preflight` (secret restore vs job split).~~ routed to TODO_LIST "CI: restore the `SSH_PRIVATE_KEY` Actions secret" (TODO_LIST.md:61; judged 2026-12-22)
19. ~~Verify the next master CI run is green end-to-end and record the run id.~~ routed to TODO_LIST "CI: restore the" (TODO_LIST.md:61; judged 2026-12-22)
20. ~~Re-run the full pre-tag gate on the now-pushed tree for a green record on the final commit.~~ done — The full 19-guard pre-tag gate printed PRE-TAG GATE GREEN at 13:43 on the final tree that was then tagged appshell/v0.1.0 and pushed — 2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:25
21. ~~Harvest this report's items into TODO_LIST (with `--pre-flight` on every line).~~ superseded — the standing judge pipeline resolves each report's section-f items directly before archiving, replacing the bulk harvest-into-TODO_LIST ask; the one routing-worthy item landed as a TODO row (docs/agents/status-report-judge-pipeline.md:1)
22. ~~Update `docs/status/README.md` index + `archived/MANIFEST.md` consistency after this report ages out.~~ routed to TODO_LIST "Docs-gates hygiene pair" (TODO_LIST.md:129; judged 2026-12-22)
23. ~~Measure and record the docs-gates state (`annotate`, `audit-all`, `cadence`) — untouched this session.~~ done — The docs-gates state is measured and recorded: audit-all 73 unharvested and cadence 42 unarchived as of 2026-12-15 against thresholds 15 and 29 — TODO_LIST.md:129
24. ~~Clean the template's stray `result`, `result-1`, `result-2` links (the vulnix-poison class AGENTS warns about).~~ moot — The template's tracked tree carries no result links today, so the vulnix-poison cleanup target no longer exists (verified in the local go-service-template clone)
25. ~~Update the template's `Generated: 2026-12-03` stamp line if it is meant to track the last generated scaffold.~~ superseded — the stamp was refreshed by the 2026-12-19 train to the preset v0.2.0 tuple, superseding the 2026-12-03-era stamp state this ask targeted (2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:8)
26. ~~Add a "who consumes this tag" step to the release ritual (preset, template, integration, PapDashboard).~~ moot — check-consumer-claims.sh already runs inside the pre-tag gate's guard loop on every release, so consumer visibility is wired in and a separate who-consumes-this-tag ritual step adds nothing — scripts/pre-tag-checks.sh:99
27. ~~Consider a `docs`-module ruling clarification: is a dep-pin-only cut worth a tag, or should docs ride sibling waves?~~ done — The ruling is recorded in the docs module CHANGELOG: docs does not cut for corpus-only growth; the version moves only when its code changes — docs/CHANGELOG.md:19
28. ~~Add the `GET /endpoints` route to `docs/THREAT_MODEL.md` (it publishes route topology; auth is mandatory by default but the model should say so).~~ moot — The file the item names never existed in this repository's history — the threat model lives at security/THREAT_MODEL.md, which carries no GET /endpoints row and no TODO_LIST row owns adding one
29. ~~Add a metrics-exposition byte-identity assertion for `AggregatesOnly=false` to integration (default path must not change).~~ routed to TODO_LIST "Metrics: a byte-identity assertion for `AggregatesOnly: fals" (TODO_LIST.md:175; judged 2026-12-22)
30. ~~Check whether `example-smoke` exercises the new `Endpoints` config (it was green; coverage unclear).~~ done — example-smoke exercises the Endpoints config: its probe line expects /endpoints 401 unauthenticated and 200 with credentials — scripts/example-smoke.sh:137
31. ~~Add `check-go-tidy-stable` for all modules to the pre-commit path (currently staged-set only).~~ won't implement — fleet-wide tidy-stability stays at pre-tag plus CI by design (the hook comment reads staged go.mods only), so the pre-commit path deliberately keeps the staged set (.githooks/pre-commit:46)
32. ~~Document the correct purge recipe for a poisoned shared `GOMODCACHE` as a script (`scripts/purge-module-cache.sh <module> <version>`).~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-22)
33. ~~Audit whether any other script exports `GOFLAGS=-mod=mod`.~~ done — The audit is recorded: scripts/, .githooks/ and .github/ carry no mod=mod anywhere and every script clears GOFLAGS itself — 2026-12-10_03-37_manager-session-15-fourteen-judge-passes-applied-154-strikes-three-reports-archived-p1-row-closed-citation-audit-verify-all-read-harvest-batch-written-not-landed-status-self-review-and-next-50.md:34
34. ~~Add a `--date` assertion to `check-tagged-changelogs` naming the local clock in the failure text.~~ superseded — the guard already compares each tagged CHANGELOG's section date against the tag's creatordate with a drift-naming failure text, and ritual step 2 mandates running date first, so the separate date mode was never needed (scripts/check-tagged-changelogs.sh:68)
35. ~~Record this session's incident timeline in AGENTS gotchas in one line (re-cut → sums → canonical check).~~ routed to TODO_LIST "a re-tag that points at a newer commit leaves" (TODO_LIST.md:174; judged 2026-12-22)
36. ~~Verify `preset/v0.1.2`'s README release-state block matches its two fixes (I updated CHANGELOG + FEATURES only).~~ moot — The tagged preset v0.1.2 README carries no release-state block and no mention of the two fixes, so there is nothing to reconcile — release-state truth lives in the CHANGELOG and FEATURES per the ritual
37. ~~Check `health/v0.4.0`'s README for the new strict-readiness option (item 15) and the changed probe methods.~~ done — health/README.md documents both things the item asks to check: the strict-readiness option and the GET-qualified probe-route config — health/README.md:117
38. ~~Confirm `httpx/v0.3.0`'s README documents `WithStatus`/`Status[T]`.~~ done — httpx/README.md documents WithStatus and Status[T] in a dedicated success-status section — httpx/README.md:62
39. ~~Decide whether `Status[T]`'s `SuccessStatus()` being exported is intended (it is documented as an internal seam but is exported).~~ not-do — the method stays exported as the statusBearer type-assertion seam per its code comment and no separate owner ruling was filed — declined on record 2026-12-23 (httpx/result.go:96)
40. ~~Re-verify the four satellite modules whose `go` directive sits above the floor (1.27.4) are tidy-forced, not hand-raised (guard says tidy is the authority).~~ done — tidy is the recorded authority for every module's go directive and the tree sits at tidy-stable minimums — docs/planning/2026-11-23_go-directive-floor-policy.md:1
41. ~~Add a release-wave tag-message convention to AGENTS (one sentence per tag, semantic delta, module prefix) — this wave wrote them ad hoc.~~ moot — The convention already existed in the release ritual before the wave (annotated tags only, message states the semantic delta, docs prefix for doc-only cuts) and the wave's own tag subjects follow it, so nothing new was needed — AGENTS.md:152
42. ~~Consider a single wave-level `git tag` helper that takes a version map instead of 26 positional arguments.~~ routed to TODO_LIST "Wave tag helper: consider or decline" (TODO_LIST.md:249; judged 2026-12-22)
43. ~~Re-check `docs/MODULE_INVENTORY.md` renders the 15 rows correctly after the second regeneration.~~ done — docs/MODULE_INVENTORY.md renders exactly 15 module rows, each naming its newest published tag — docs/MODULE_INVENTORY.md:12
44. ~~Add the proxycheck invocation used here to the release recipe as the default last step.~~ done — The release ritual names the fresh-consumer proxy test after push via the recipe doc, the tool forced to proxy.golang.org and a throwaway module cache since 2026-12-07 — AGENTS.md:149
45. ~~Decide whether appshell should appear in CI's proxy-smoke matrix at first tag (it is in the test matrix already).~~ done — The decision resolved to yes: the appshell module sits in CI's proxy-smoke matrix since its first tag — .github/workflows/ci.yml:159
46. ~~Verify the `docs/v0.3.5` tag does not confuse consumers who expect corpus-only growth (ruling note in its CHANGELOG is from 2026-11-06).~~ done — The 0.3.5 section itself carries the clarification consumers need: docs does not cut for corpus-only growth and this cut is a dependency sweep with the go-directive explanation — docs/CHANGELOG.md:19
47. ~~Sweep for other "UNRELEASED" claims in FEATURES/README for the modules released here that I may have missed (grep was living-docs only, not `docs/research`).~~ done — The sweep's goal state holds today: zero unreleased claims remain in FEATURES.md or any module README, the released modules' claims matching their tags — FEATURES.md:1
48. ~~Confirm the nightly govulncheck workflow result for 2026-12-07 once it runs.~~ moot — The 2026-12-07 nightly result was never recorded; the standing nightly govulncheck net instead holds a verified record (red 2026-12-12..14 triaged, clean scheduled runs 2026-12-16 through 2026-12-23), so confirming that specific night no longer applies
49. ~~Add a short "release wave close-out" checklist file so the next session does not reconstruct this order from prose.~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-22)
50. ~~Re-baseline `art-dupl` if any golden/test churn lands from item 10-13 (it is currently green).~~ done — The art-dupl baseline was re-committed after the wave-derived golden and test churn (last touched 2026-12-19) and the gate rides CI — scripts/art-dupl-baseline.json:1

---

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **Push the `go-service-template` commits?** They are committed locally (`3bc0677` stamp + the daemon's go.mod/vendorHash bump) and verified (`nix build .#app` green, dogfood probe clean). I did not push because the release order covered go-appkit only and the standing rule is never to push another repo unasked.
2. **GitHub Releases for the 13 tags — yes or no?** `gh release list` is empty: this repo has never published one. The `go-release` skill prescribes them; precedent says the CHANGELOG is the record. If yes, one consolidated wave release or 13 per-module pages?
3. **appshell: tag `v0.1.0` now, or after the design note moves to v5?** AGENTS.md reserves the first tag as your act and the note says the §11.3 contract changes must land in section 4 first. Those two rules point in opposite directions if the contract revision is close.

---

## How this report was produced

Session-only evidence, all logs under `~/.cache/go-appkit/release-2026-12-06/`:
`api-diff.log` (14 modules), `verify-all.log` + `verify-all-2.log` (15 modules, the first one contaminated by shared-cache ENOSPC), `pre-tag.log` + `pre-tag-2.log` (the second is the green one), `tag.log`/`tag2.log`, `integration-test.log` (local tags) + `integration-test-proxy.log` (proxy bytes), `gosum-1.log` (the mismatch) + `gosum-2.log` (green), `push-tags.log`, `push-master.log`/`push-master-2.log`, `proxycheck.log` (13/13), `pin-drift.log`, `inventory*.log`, `tidy-proxy*.log`, `template-probe.log`, `nix-hash-probe.log`, `nix-build-2.log`.

Gates re-run at close, all green: `check-features-claims` (10), `check-module-inventory` (15 rows), `check-tagged-changelogs` (13), `check-go-directives`, `check-module-licenses` (15), `check-pin-drift`, `check-gosum-canonical integration`.

CI on the released tree `ad9e1c673`: 49 jobs — 47 success, 1 skipped (`structure-linter`), 1 failure (`ci-preflight`, the designed red). `a518575a4` (docs-only) correctly produced no run under `paths-ignore`.

---

## Errata (appended 2026-12-07 02:50, verified against the artifacts)

1. **The appshell hold reason in §0 and §g item 3 is WRONG.** This report said appshell was
   held partly because "the contract is still moving to note v5". It is not. The design note is
   at **v4.2**: **v4** applied the ten REQUIRED §11.3 rows, and **v4.2** is the implementation
   record, which states that the landed module changed **no exported symbol**;
   `exported_test.go` freezes section 4.2 against the code and passes. The API is frozen by a
   test today, so a `v0.1.0` tag adds no new freeze. The hold stood **only** on the owner's-act
   rule in AGENTS.md, which the owner has since exercised.
2. **The "0 commits ahead of origin / clean tree" statement in §a was true at 00:55 and false by
   02:00.** This tree has at least three writers (this session, the auto-commit daemon, and a
   concurrent docs-health agent). By 02:43 master carried two further commits: `565915794`
   (the daemon bumped core v0.14.0 into otel, preset, security and systemd, and preset onto the
   new family tags, **with no CHANGELOG line**) and `f871ef60c` (a foreign annotation on the
   2026-12-06 report, still unpushed). State claims in a report are a snapshot and need to say so.
