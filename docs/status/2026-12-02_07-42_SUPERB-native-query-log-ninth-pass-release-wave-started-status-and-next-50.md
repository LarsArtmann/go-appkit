# Native query log and client tracking (SUPERB v2): ninth pass, the release wave starts, status and next 50

- **Written:** 2026-12-02 07:42 CET (owner stop instruction: status now, then wait)
- **Window:** 2026-11-29 11:59 CET onward (host restarted), this pass 2026-12-02 05:54 to 07:42 CET
- **Supersedes:** [the eighth pass](2026-11-29_22-01_SUPERB-native-query-log-eighth-pass-release-prep-t12-built-status-and-next-44.md)
- **Plan of record:** `docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md`
- **Owner go-ahead of this pass:** "Go and start releasing new versions!" That answered question 1 of the eighth pass (I may cut tags). Questions 2 and 3 were not answered; I decided both myself and say so below.

## Verdict in one paragraph

One tag is published: **go-cqrs-lite `metaengine/v4 v4.27.0`** (both tag shapes, proxy serves it). T12 (the two audit log trim methods) is **landed on go-cqrs-lite origin master**. The three tags I meant to cut (`metaengine/sqliteengine/v4`, `query/v4`, `system/v4`) are **not cut**: the first dry run showed the SQLite engine calls `metaengine.ValidateQueryIdents`, which no published metaengine tag carried, so the wave grew to four modules and metaengine had to go first. In cqrs-htmx, **root `v4.20.0` is not tagged and nothing of mine is pushed**: a sibling session pushed 17 and then more commits to master while I worked, I rebased onto it, and the branch sits at one local commit (the dated CHANGELOG) waiting for a second preflight. In go-appkit, **nothing adopted, nothing tagged**.

## a) Fully done

| # | Item                                                                                                                                                                                   | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                    |
| - | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | T12 in go-cqrs-lite: `System.TrimQueryLogBefore` and `System.TrimCommandLogBefore` with tests                                                                                          | Commits `434ceef39` (feat) and `6f016b79d` (docs) on origin master, rebased onto `c57a86c65`; `system/v4` build, vet, `go test -race`, lint 0 issues                                                                                                                                                                                                                                                                        |
| 2 | T12 package-surface ratchet 235 to 237 (my decision, owner question 2)                                                                                                                 | `scripts/package-surface-baseline.txt:10`; I re-pinned that one line by hand and did NOT run `--update-baseline`, because origin master had a second violation that is not mine (`cmd/cqrs-lint/v4/pkg/analyzer` 194 to 201); the sibling re-pinned it later                                                                                                                                                                |
| 3 | T12 docs: system README section "The query audit trail", skill recipe 2.53 (helper sketch replaced by the methods), the recipe's compile harness entry, CHANGELOG bullet, FEATURES row | `check-changelog-symbols.sh` green, doc-check green (1443 references), doc-check compile tests green                                                                                                                                                                                                                                                                                                                        |
| 4 | go-cqrs-lite CHANGELOG wave section                                                                                                                                                    | `51687488c` then `601314940`: the bullets of the four modules whose code landed after their last tags moved under `## [metaengine/v4.27.0, metaengine/sqliteengine/v4.10.0, query/v4.11.0, system/v4.20.0 ... (4 tags)] -- 2026-12-02`                                                                                                                                                                                      |
| 5 | Untracked three committed build outputs that blocked EVERY tag of go-cqrs-lite                                                                                                         | Commit `1ff2bccc0`: `cmd/cqrs-lint/v4/testdata/{typedfixture,scanfixture,busfixture}/<name>` (5.9, 7.7, 9.1 MiB, committed by a sibling's sweep in `a6165f42c`); the three `.gitignore` rules still named the pre-move path and now name `cmd/cqrs-lint/v4/testdata/`                                                                                                                                                       |
| 6 | **Tag `metaengine/v4/v4.27.0` and its bare compat twin `metaengine/v4.27.0`**, both on commit `4fa4abcf8` (master `1ff2bccc0` plus stripped replace directives)                        | Pushed; `tag-release.sh --smoke metaengine/v4 v4.27.0`: "proxy serves ... (attempt 1)"; `metaengine/v4` consumer-style `go vet` and `go test` green before the cut                                                                                                                                                                                                                                                          |
| 7 | cqrs-htmx release branch `release/root-v4.20.0` rebased onto the sibling's master `503c391f`                                                                                           | One local commit `704cedbd`: root CHANGELOG restructured, `## [v4.20.0] - 2026-12-02`, the two `setup` entries stay in `[Unreleased]`, 18 entries under the tag. Plus one uncommitted whitespace fix (a blank line before the tag heading)                                                                                                                                                                                  |
| 8 | cqrs-htmx preflight on the tree BEFORE the sibling's push (my branch at `196ea750`, base `4bec424f`)                                                                                   | `nix run .#lint` 18 modules 0 issues; `nix run .#test` 18 modules green; train gate `0 unpublished, 0 train lag` after the `go-ndjson` v0.1.0 sweep; `preflight-tree-check.sh` OK; `nix run .#e2e` 154 passed on the rerun of the sync spec (first full run: 152 passed, 2 sync specs failed on 30 s timeouts at load about 200, not reproduced at load about 50)                                                           |
| 9 | Research: how go-cqrs-lite tags are cut (subagent report, spot-verified by the dry run and the real cut)                                                                               | `scripts/tag-release.sh <module-path> <version> <description> [--dry-run]` creates ONLY the doubled tag `<module-path>/<version>` on a temporary commit with replace directives stripped, pushes NOTHING, leaves `versions.json` and `README.md` modified; the bare twin (`system/v4.19.1` shape) has NO script, it is made by hand, and `scripts/check-tag-existence.sh` (a CI leg) requires it for every go.mod reference |

## b) Partially done

| # | Item                                                           | State                                                                                                                                                                                  | What is left                                                                                                                                                                                                                                                                                                                                                                                        |
| - | -------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | go-cqrs-lite tag wave                                          | 1 of 4 tags published (metaengine/v4 v4.27.0). `metaengine/sqliteengine/v4/go.mod` still requires `metaengine/v4 v4.26.1`                                                              | Bump that require to v4.27.0 consumer-style, tidy, commit, push master; dry run and cut `metaengine/sqliteengine/v4 v4.10.0` (doubled and bare); then `query/v4 v4.11.0` (dry run first: I did not check its published-requires build); then bump `system/v4` pins to the new tags, cut `system/v4 v4.20.0`; `pin-sweep.sh` for the in-repo consumers; `check-versions-manifest.sh --update` commit |
| 2 | go-cqrs-lite versions manifest                                 | `versions.json` and `README.md` are MODIFIED and uncommitted in `/home/lars/.cache/gcl-trim/wt` (written by tag-release for the metaengine tag)                                        | Commit and push with the next tag or on its own                                                                                                                                                                                                                                                                                                                                                     |
| 3 | cqrs-htmx root v4.20.0                                         | Branch `release/root-v4.20.0` at `704cedbd` on origin master `503c391f`, unpushed; worktree `/home/lars/.cache/ch-tracking/root` has one uncommitted whitespace edit of `CHANGELOG.md` | Second preflight on the rebased tree (lint, test, train; e2e if time allows), push, CI green on the exact commit, `verify-tag.sh . v4.20.0 --dry-run` then `--push`, proxy and `go get` check, carrier sweep with `bump-dep 'github.com/larsartmann/cqrs-htmx/v4$' v4.20.0 --commit`                                                                                                                |
| 4 | CI on go-appkit `e35f81b`                                      | Not checked in this pass                                                                                                                                                               | `gh run list`                                                                                                                                                                                                                                                                                                                                                                                       |
| 5 | Plan file corrections (section 3.2, the T08, T09 and T12 rows) | Not touched                                                                                                                                                                            | Same as in the eighth pass                                                                                                                                                                                                                                                                                                                                                                          |

## c) Not started

- cqrs-htmx stage 2 (`feat/client-tracking-setup` at `3864c612`, worktree `/home/lars/.cache/ch-tracking/wt`): rebase, pin bumps to the root tag, CHANGELOG receipts under `[Unreleased]`, hermetic build, `check-modules`, demo smoke, push, CI, setup tag, TODO row, remove worktrees.
- go-appkit `cqrs` adoption of the native query log (re-pin, one writer through `DomainConfig.QueryAudit`, `ForUser` and `ForActor` accessors on `EventService`, retention docs, integration test, FEATURES, module-details, CHANGELOG) and the `cqrs/v0.11.0` tag.
- The carry-over items: Node parity test, real-engine `signals` sweep test, two AGENTS lines, snippet check on recipe 2.53 (the recipe now compiles under the doc-check harness, which covers part of it).
- cqrs-htmx sweep of the go-cqrs-lite tags once they exist (the strict train gate will lag until then).

## d) Things that went wrong or that I got wrong

1. **The "three modules" wave premise was wrong.** The eighth pass report and the plan say the wave is `query/v4`, `system/v4`, `metaengine/sqliteengine/v4`. The consumer-style dry run proved `metaengine/sqliteengine/v4` does not compile against its published requires: seven call sites of `metaengine.ValidateQueryIdents` are undefined at `metaengine/v4 v4.26.1`. My earlier `GOWORK=off` test of `sqliteengine` passed only because `GOWORK=off` still honors the `replace` lines in go.mod. Lesson: a consumer-style proof needs the replaces stripped (what `tag-release.sh --dry-run` does), not `GOWORK=off` alone. The wave is four modules; the plan and the eighth pass report need that correction.
2. **Every tag of go-cqrs-lite was blocked by three committed binaries** (23 MiB) under `cmd/cqrs-lint/v4/testdata/`. I found it only at the first real cut (the dry run stops before the zip-content guard). I removed them from git and repointed the stale ignore rules. That is a change to a sibling's area; the sibling's main checkout still has the files on disk as ignored files after it pulls. Not reported to the sibling session.
3. **CHANGELOG curation of go-cqrs-lite is judgment, not proof.** I moved 16 bullets into the wave section. For 11 of them I verified the code is absent at the last tag or the bullet entered CHANGELOG after it; for the rest (the EvolutionSpec entry, the "context that ends too early" entry, the `TrimStream` legacy snapshot entry) the evidence is the bullet's arrival date only. The section was committed and is on master; the `metaengine/v4` tag's commit carries it.
4. **The first e2e battery run failed 2 of 154 specs.** I treated them as load flakes after a rerun of the whole sync spec passed 154 of 154. I did NOT run the two specs at the untouched origin tip (the temp worktree `ch-sync-base` at `4bec424f` ran the same spec, 154 passed). So "flake" is supported by two green reruns, not by a root cause. If the sync pull has a real race, it is still there.
5. **Two CI reds on the cqrs-htmx origin tip** (`lint (adminui)` exhaustruct, `check-docs-freshness.sh` stale templ-components claim). I wrote the same two fixes as the sibling in my branch; the sibling pushed theirs first, and my rebase dropped both as "patch contents already upstream". No damage, wasted one commit cycle.
6. **I pushed three commits to go-cqrs-lite master while a sibling session had its main checkout 2 commits ahead** (unpushed cqrs-lint work). The sibling pushed them itself minutes later; no divergence happened. But I did it without a rule for that case (see e6).
7. **Hook churn in cqrs-htmx:** every hooked commit and every e2e run rewrites tracked files (nine `adminui/*_templ.go`, 33 `docs/screenshots/*.png`). I restored them each time with `git show HEAD:<path> > <path>`. This is the third pass with the same churn; nobody has fixed the hook.
8. **Machine load 190 to 223 on 32 cores** for most of the pass. Hooks took 85 to 150 s, `nix run .#e2e` 7 minutes, the first `system/v4` race suite hit two 10 s deadline failures (`TestSystem_TrimStream_*`) that passed alone at load 40.

## e) What we should improve

1. **go-cqrs-lite:** `tag-release.sh --dry-run` should run the zip-content guard too. It stops before it, so the "cannot tag anything" state shows up only at the real cut.
2. **go-cqrs-lite:** `scripts/pin-sweep.sh` (or whatever rebuilds the fixture modules with `go build ./...`) should build with `-o /dev/null` or the fixture directories should be `//go:build ignore` modules; otherwise the daemon re-commits the binaries at the next sweep. The ignore rules now cover it, but the cause is the build command.
3. **go-cqrs-lite:** the bare compat twin is hand-made. One documented command or a `--compat-twin` flag in `tag-release.sh` would remove a silent CI red (`check-tag-existence.sh`) after every release.
4. **go-cqrs-lite:** `[Unreleased]` holds bullets for more than ten modules across several weeks. A release train should drain the bullets of the modules it tags, as this pass did, and the rest should be either tagged or marked as held.
5. **cqrs-htmx:** the commit hook and the e2e run rewrite tracked generated files. Either commit the new templ era (v0.3.1123) and the screenshots once, or make the hook not touch unstaged files.
6. **Landing rule with an active sibling session (open since the eighth pass).** What worked this pass: never touch the sibling's checkout, work in my own worktree, rebase onto origin immediately before each push, accept that a rejected push means "rebase again". What is missing is a way to see that another session is about to push. A simple `PUSHING <branch> <sha>` note file per repo (or a line in CURRENT_FOCUS.md) would have saved two of the three rebases.
7. **Release checklists need the dependency order proven, not assumed.** The `--dry-run` of the lowest module should be the FIRST step of any wave, before any CHANGELOG work.
8. **Time-boxing curation:** I spent a large share of the pass on CHANGELOG and release mechanics in go-cqrs-lite and on rebases in cqrs-htmx. The owner's actual outcome (go-appkit serving the native query log) did not move. The next pass should cut the three remaining tags first, then adopt in go-appkit, and do cqrs-htmx after that.
9. **CI on go-cqrs-lite master was red before this pass** (CI, Gates Rollup, Nightly Gates on `59bafc1a6`; red jobs not listed, GitHub returned 502). I did not look at which jobs. CI on the new master (`1ff2bccc0`) is unchecked.

## f) Next 50

**go-cqrs-lite (the wave)**

1. Bump `metaengine/sqliteengine/v4/go.mod` require `metaengine/v4` to v4.27.0 with replaces stripped (fresh `GOMODCACHE`), tidy, commit, push master. <!-- fresh:skip -->
2. `tag-release.sh metaengine/sqliteengine/v4 v4.10.0 "..." --dry-run`, then the real cut; hand-make the bare twin `metaengine/sqliteengine/v4.10.0` on the same commit; push both; `--smoke`. <!-- fresh:skip -->
3. `tag-release.sh query/v4 v4.11.0 "..." --dry-run`; fix any unpublished require it names; cut, twin, push, smoke. <!-- fresh:skip -->
4. Bump `system/v4/go.mod` pins of `metaengine/v4`, `metaengine/sqliteengine/v4`, `query/v4` to the new tags; consumer-style build, vet and race test; commit; push. <!-- fresh:skip -->
5. `tag-release.sh system/v4 v4.20.0 "..." --dry-run`, cut, bare twin `system/v4.20.0`, push, smoke. <!-- fresh:skip -->
6. `bash scripts/pin-sweep.sh --dry-run`, then the sweep over the in-repo consumers (benchkit, cmd/cqrs-bench, the examples, stack); commit; push. <!-- fresh:skip -->
7. `bash scripts/check-versions-manifest.sh --update`; commit `versions.json` and README; push; `--remote` check green. <!-- fresh:skip -->
8. `bash scripts/check-tag-existence.sh` and `bash scripts/check-package-surface.sh` green on master. <!-- fresh:skip -->
9. CI green on the final master commit; list every red job by name. <!-- fresh:skip -->
10. Release workflow runs fired for all four tags (`release.yml` triggers on `*/*/v*/v*`). <!-- fresh:skip -->
11. `nix run .#verify-fast` on master, or a recorded reason per skipped leg. <!-- fresh:skip -->
12. Record the wave in go-cqrs-lite TODO and FEATURES if a row is missing (FEATURES row for the trim methods is in). <!-- fresh:skip -->
13. Correct the plan file: the wave is four modules, cut in dependency order. <!-- fresh:skip -->
14. Remove the worktree `/home/lars/.cache/gcl-trim/wt` once the manifest is committed. <!-- fresh:skip -->

**cqrs-htmx (root v4.20.0)**
15. Commit the blank-line fix in `CHANGELOG.md` (or amend `704cedbd`). <!-- fresh:skip -->
16. `nix run .#lint` and `nix run .#test` on the rebased tree (the sibling's 17 commits are in it and were not linted or tested by me). <!-- fresh:skip -->
17. `bash scripts/checks/check-release-train.sh --refresh-cache --strict-lag 0` (it will lag on go-cqrs-lite as soon as the three tags are published; sweep then). <!-- fresh:skip -->
18. `nix run .#e2e` on the rebased tree. <!-- fresh:skip -->
19. Push `HEAD:master` (rebase first if origin moved again). <!-- fresh:skip -->
20. CI green on the exact pushed commit; name every red job. <!-- fresh:skip -->
21. `scripts/tools/verify-tag.sh . v4.20.0 --dry-run`. <!-- fresh:skip -->
22. `scripts/tools/verify-tag.sh . v4.20.0 --push`. <!-- fresh:skip -->
23. Proxy `.zip` returns 200; `go get github.com/larsartmann/cqrs-htmx/v4@v4.20.0` in a scratch module with a fresh `GOMODCACHE`. <!-- fresh:skip -->
24. `bump-dep 'github.com/larsartmann/cqrs-htmx/v4$' v4.20.0 --commit`; read the carrier report; push; CI. <!-- fresh:skip -->

**cqrs-htmx (stage 2 and setup)**
25. In `/home/lars/.cache/ch-tracking/wt`: rebase `feat/client-tracking-setup` onto master. <!-- fresh:skip -->
26. Move its two CHANGELOG entries under `[Unreleased]`. <!-- fresh:skip -->
27. Hermetic build of `setup`, `e2e/server`, `tracking-demo`. <!-- fresh:skip -->
28. `GOEXPERIMENT=jsonv2 nix run .#check-modules` (expect 115 of 115). <!-- fresh:skip -->
29. Demo smoke; ff push; CI green. <!-- fresh:skip -->
30. Date the receipts under `## [setup/v4.19.0] - <date>`; `verify-tag setup v4.19.0 --dry-run`, then `--push`; proxy check; carrier sweep. <!-- fresh:skip -->
31. Close the stage-2 TODO row; remove both worktrees (`ch-tracking/root`, `ch-tracking/wt`). <!-- fresh:skip -->

**go-appkit (the adoption, the actual goal)**
32. `cqrs/go.mod`: re-pin `query/v4`, `system/v4`, `metaengine/v4`, `metaengine/sqliteengine/v4` to the new tags. <!-- fresh:skip -->
33. Replace `installQueryAudit` in `cqrs/eventservice.go` with one writer through `DomainConfig.QueryAudit`; keep the correlation stamp as consumer middleware; pin that the record still carries it. <!-- fresh:skip -->
34. Add `ForUser` and `ForActor` accessors on `EventService`. <!-- fresh:skip -->
35. Retention docs pointing at `TrimQueryLogBefore` and `TrimCommandLogBefore`. <!-- fresh:skip -->
36. Integration test through the published tags (query log written, read by user, trimmed by age). <!-- fresh:skip -->
37. `cd cqrs && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`, lint from the module dir. <!-- fresh:skip -->
38. FEATURES, `docs/agents/module-details.md`, `cqrs/CHANGELOG.md`, AGENTS Release State (go-cqrs-lite pins are not tracked by `documentedPins`; say so or add them). <!-- fresh:skip -->
39. `./scripts/pre-tag-checks.sh cqrs/v0.11.0`; annotated tag; push; fresh-consumer proxy check. <!-- fresh:skip -->
40. The plan's corrections: section 3.2, the T08, T09 and T12 rows. <!-- fresh:skip -->
41. Close the TODO row for the adoption. <!-- fresh:skip -->

**Carry-over and hygiene**
42. CI state of go-appkit `e35f81b`. <!-- fresh:skip -->
43. Node parity test for the tracker. <!-- fresh:skip -->
44. Real-engine `signals` sweep test. <!-- fresh:skip -->
45. Two AGENTS lines (from the seventh pass list). <!-- fresh:skip -->
46. `go-cqrs-lite`: add the bare-twin step to `tag-release.sh` or its docs. <!-- fresh:skip -->
47. `go-cqrs-lite`: make the fixture rebuild not write binaries (`-o /dev/null`). <!-- fresh:skip -->
48. `go-cqrs-lite`: run the zip-content guard in `--dry-run` too. <!-- fresh:skip -->
49. `cqrs-htmx`: resolve the templ-era and screenshot churn at the hook. <!-- fresh:skip -->
50. Go module proxy check for every tag of this wave from a scratch module with a fresh `GOMODCACHE` (items 9 and 23 cover two; repeat for the other three). <!-- fresh:skip -->

## g) Questions I can not answer myself

1. **cqrs-htmx root `v4.20.0` and the sibling session.** The sibling session is executing the "whole-backlog pareto plan" on the same master and pushed 20 commits during this pass. Should I tag root `v4.20.0` on whatever master is at the moment I get a green run (it will contain the sibling's work of the day), or do you want the sibling to finish first and me to tag after? <!-- fresh:skip -->
2. **The go-cqrs-lite CHANGELOG curation.** I moved 16 bullets into the wave section, 5 of them on the strength of their arrival date alone. If you want the older bullets of other modules (search, cqrs-gen, catalog, core/v5 and more) drained into their own tag sections, say so; I will not tag modules outside this wave without your word. <!-- fresh:skip -->
3. **Publishing go-cqrs-lite tags makes cqrs-htmx's strict train gate lag** (`--strict-lag 0`) until a sweep lands there. That sweep touches many cqrs-htmx modules. Do you want it inside the root `v4.20.0` tag train (one sweep, bigger tag) or right after the tag (two pushes, smaller tag)? <!-- fresh:skip -->

## Repo state at stop (2026-12-02 07:42 CET)

- **go-cqrs-lite:** origin master `1ff2bccc0`. Tags on origin: `metaengine/v4/v4.27.0` and `metaengine/v4.27.0` (commit `4fa4abcf8`). Worktree `/home/lars/.cache/gcl-trim/wt` on `feat/audit-log-trim` at `1ff2bccc0`, `versions.json` and `README.md` modified and uncommitted. Main checkout is the sibling's; untouched. Logs: `/home/lars/.cache/superb-query-log/logs-2026-11-29/rel/gcl3-*`.
- **cqrs-htmx:** origin master `503c391f` (CI green on it). Worktree `/home/lars/.cache/ch-tracking/root` on `release/root-v4.20.0` at `704cedbd`, one uncommitted whitespace edit of `CHANGELOG.md`, nothing pushed. Stage-2 worktree `/home/lars/.cache/ch-tracking/wt` at `3864c612`, untouched. No root tag above `v4.19.1`. Logs: `.../rel/ch2-*`.
- **go-appkit:** origin master `e35f81b`, tree clean, this report uncommitted at the time of writing.
