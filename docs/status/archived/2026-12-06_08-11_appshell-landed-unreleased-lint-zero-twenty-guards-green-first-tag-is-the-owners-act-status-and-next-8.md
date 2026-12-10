> **Live remainder:** archived 2026-12-10 by the cadence ritual, run by hand because the archive verb counts struck items as open. Every section f item carries an inline verdict judged on {JUDGED} against a line that was read: done with evidence, rejected with a source, or routed to the living row that owns it. Owning sections live in the living docs (TODO_LIST.md, ROADMAP.md).

# appshell landed in the tree, uncommitted and unreleased: lint at 0, twenty guards green, the first tag is the owner's act

**Scope of this report.** Verified at 08:11 CET on 2026-12-06, at `git rev-parse --short HEAD` = `4f0331c31` (the daemon's auto-commit of 2026-12-05 02:07:49 CET): `git rev-list --count origin/master..HEAD` prints 0 (nothing unpushed) and `origin/master` is `4f0331c31` too; `git status --short` lists 128 entries, 63 of them under `appshell/`; the directory `appshell/` holds 81 files and `diff -rq` against the scratch integration copy prints nothing; the module suite in that copy after the last source change is green (`GOWORK=off GOTOOLCHAIN=go1.27.4 go build ./... && go vet ./... && go test ./... -race -count=1`, exit 0, `ok` for both packages, `logs/m3m4-verify.txt`); the untruncated lint in the tree reports 0 issues (`cd appshell && golangci-lint run ./... --max-same-issues 0 --max-issues-per-linter 0`, golangci-lint 2.15.0, exit 0, `logs/lint-10.txt`); `./scripts/verify-all.sh appshell` prints `ALL GREEN` in 15 s and `./scripts/verify-all.sh` over the fifteen other modules prints `ALL GREEN` in 387 s; the generator freshness was checked twice (generator exit 0 with zero updates, all five checksums of the `*_templ.go` files identical); `govulncheck ./...` in `appshell/` prints `No vulnerabilities found.`; twenty repository guards ran sequentially on the final tree at 08:11 CET and all 20 exited 0 (`logs/guards/final/summary.txt`); `md-go-validator .` prints Valid 165, Skipped 11, Errors 0; CI on `4f0331c31`, push run 47517169531 (2026-12-05 11:58 UTC): 47 jobs, 45 success, 1 failure (`ci-preflight`, designed red until the SSH secret is restored), 1 skipped (`structure-linter`).

**NOT verified here:** no CI run exists for this tree (it is not pushed), so the new CI pieces (`test (./appshell)`, the `templ-fresh` job, the `./appshell` row of the nightly govulncheck matrix, `art-dupl-gate` against the new baseline) ran only locally or not at all; the module was never built on another machine; no performance number exists for the module; the docs validators `docs-gates freshness`, `check-status-index` and `check-routed-destinations` run again after this report and the TODO rows land, and their result is not in this report; the appshell module suite ran in the tree only through `./scripts/verify-all.sh appshell` (build, vet, race test, lint), not through a separate command named in the facts.

- **Written:** 2026-12-06 08:11 CET.
- **Window:** 2026-12-05 21:12 CET to 2026-12-06 08:11 CET (the twenty-guard loop finished at 08:11:53 CET), as a manager dispatching subagents (75 work copies were created after 21:12; writers on `zai/glm-5.3-flash` for single-file items and on `zai/glm-5.4` for hard ones, at most four at a time).
- **Owner instruction of this session:** "get this all done! You are the manager, not a worker. Dispatch (via Z.ai ONLY) zai/glm-5.3-flash or GLM-5.4 (for hard tasks) subagents with ONE item per prompt: a single file or a single test, the exact verification command, and a 5-line report back. Never give a subagent a numbered list. Run single commands (lint, one test package, generate) yourself. Max 4 subagents at once, because the box load makes test runs take minutes."
- **HEAD at report time:** `4f0331c31` (the daemon's auto-commit of 2026-12-05 02:07:49 CET), equal to `origin/master`. The daemon has committed nothing since 02:07, 31 hours before this report. The other session's 20:20 report names the cause: the daemon's build gate fails on a read-only Go cache and holds every commit.

## Verdict in one paragraph

The `appshell` module is complete in the working tree, uncommitted and unreleased. In the eleven hours of this window the last two source files (`navview.go`, `mount.go`) landed and the stand-in went, the helper package `appshelltest` was written, the note's test plan shipped (goldens, the exported-set freeze, lock tests, the error-contract test, the Datastar tests, the godoc examples), lint was driven to 0, and the module landed in the tree with its wiring (`go.work`, dependabot, the CI matrix, the `templ-fresh` job, the nightly govulncheck matrix, the pin-drift module map, the module inventory, the art-dupl re-baseline) and every repository document. The result is 16 source files, 5 templates, 86 test functions, 98 subtests and 8 runnable examples, with lint at 0 issues, twenty guards green and `verify-all` green for all sixteen modules. The module was not committed, not pushed and not tagged: the daemon holds every commit, and the first tag is the owner's act. Fifteen decisions were taken as the manager and are recorded here for the owner to overrule.

## Decisions taken (the owner may overrule each with one line)

1. No tag. The plan's section 6 puts the first tag out of scope, and the daemon pushes a tag, which is an irreversible act for the owner.
2. No commit. The daemon has not committed since 02:07 and a commit needs the owner's word.
3. The module lands in the shared tree now, with surgical edits to the shared documents.
4. `HeaderHistoryRestore` is spelled `"Hx-History-Restore-Request"` (the canonical header form, as the library spells `Hx-Request`).
5. A slot that fails to render is `errorfamily.WrapOncef(err, Orchestration, "appshell.slot_render_failed", ...)`.
6. A row whose href is not a local path is never wired under `NavPartialSwap` (`localHref` in `navlist.templ`).
7. `NavProjection.Rows` is an empty slice, never nil.
8. The lint config disables modernize's `embedlit` (templ-components constructs props with the nested `BaseProps` literal, 87 sites at v1.28.0).
9. Goldens collapse the inline htmx runtime to `[inline script: N bytes, sha256: H]` (threshold 16384 bytes).
10. Runnable godoc `Example` functions instead of an example program.
11. `appshelltest`'s error joins its two groups with `"; "`; the test helper splits on the same separator.
12. `mobileRail` and `mobileStrip` are one template, `mobileNav`.
13. `appshell` joined the pin-drift module map and the module inventory today (the row reads `(none)`), not at the first tag: the pin-drift guard fails for any go.work member missing from the map, so the CI `pin-drift` job would have been red on the first push.
14. The ten noise clone groups are baselined, with the justification in the snapshot file.
15. The documents say the module landed "on master" dated 2026-12-05, which is true only once the daemon commits the tree.

## Self-review in three answers

**What did the manager forget?** The pin-drift module map, found by reading the script for the first-tag steps and not by a guard run, because the two network guards were not in the earlier guard list. The nightly govulncheck matrix and the root README table. The lint output cap (`max-same-issues: 10`) hid findings for several rounds. Four documents named the note at v4.1 after it had reached v4.2. The appshell README and STACK tables were not dprint-clean until today.

**What could have been done better?** The untruncated lint run should have been the verdict from the first round, not a late correction. A subagent's report is not evidence: one flash writer reported green on a work copy that did not compile. The r4 work copy was older than the integration copy in 19 files; only its three files were taken. The module has no performance baseline and no CI evidence yet.

**What can I still improve?** Everything in section f: the commit, push and first tag (the owner's acts), the integration leg, the preset leg, the migration train, the upstream follow-ups, a performance baseline, and folding the old follow-up spikes into the first real migrations.

## a) Fully done

| # | What                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| - | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | The module is complete in `appshell/`, 81 files, identical to the scratch integration copy: 16 source files, 5 templ templates with their 5 generated files (templ v0.3.1100), 29 root test files, the helper package `appshelltest/` (3 files), `testdata/golden/` (15 documents plus `trace.txt`, 495,277 bytes), `go.mod`, `go.sum`, `LICENSE`, `.golangci.yml`, `README.md`, `CHANGELOG.md`, `STACK.md`                                                                                                                     |
| 2 | The note's test plan shipped: goldens (a trace line for every combination of the five policy axes plus 15 documents), the exported-set freeze, the lock tests, the error-contract test, the Datastar tests, the godoc examples. 81 `Test` functions in the root package plus 5 in `appshelltest`, 98 `t.Run` subtests, 8 runnable `Example` functions                                                                                                                                                                           |
| 3 | Lint at 0 issues on the untruncated run (`golangci-lint 2.15.0`), after the last source change (`logs/lint-10.txt`); `golangci-lint config verify` exits 0                                                                                                                                                                                                                                                                                                                                                                      |
| 4 | The module suite green after the last source change: build, vet and race test exit 0 in the scratch integration copy (`logs/m3m4-verify.txt`); `verify-all` `ALL GREEN` for appshell (15 s) and for the fifteen other modules (387 s)                                                                                                                                                                                                                                                                                           |
| 5 | Generator freshness proven twice (before and after the `mobileNav` merge): generator exit 0 with zero updates, all five checksums identical; `govulncheck` reports no vulnerabilities                                                                                                                                                                                                                                                                                                                                           |
| 6 | The wiring landed: `./appshell` in `go.work` (through `./scripts/check-workspace-charter.sh --fix`), the `/appshell` dependabot entry, `./appshell` in the CI test matrix, the new `templ-fresh` job, `./appshell` in the nightly govulncheck matrix (15 module dirs now), `appshell` in `scripts/check-pin-drift.sh` and `scripts/module-inventory.sh`, a regenerated `docs/MODULE_INVENTORY.md` with the row `appshell` and `(none)` as the newest tag, the root `README.md` row ending with "unreleased until its first tag" |
| 7 | The documents landed: `AGENTS.md` (16 modules, 173 lines), `docs/agents/module-details.md`, `docs/DOMAIN_LANGUAGE.md` (38 appshell rows), `FEATURES.md` (17 FULLY_FUNCTIONAL rows and 3 PLANNED rows), `ROADMAP.md`, `docs/CAPABILITIES.md`, the plan (status IMPLEMENTED, templ v0.3.1100), the design note at revision v4.2 with the filing states of cqrs-htmx#50 and templ-components#107 and #108 and the new section 11.6 "Implementation record"                                                                         |
| 8 | Twenty repository guards green on the final tree at 08:11 CET, all exit 0 (`logs/guards/final/summary.txt`, one log per guard)                                                                                                                                                                                                                                                                                                                                                                                                  |

## b) Partially done

| Item              | Works now (evidence)                                                                                                                                                                          | Still open                                                                                                                                                                        |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The landing       | `appshell/` is complete in the tree, identical to the integration copy (`diff -rq` prints nothing)                                                                                            | Nothing is committed or pushed. The daemon has held every commit since 02:07. The commit, the push and the first tag wait for the owner's word                                    |
| CI                | Run 47517169531 on `4f0331c31`: 47 jobs, 45 success, 1 designed failure (`ci-preflight`), 1 designed skip (`structure-linter`)                                                                | The new CI pieces have no live run because the tree is not pushed: `test (./appshell)`, `templ-fresh`, the `./appshell` govulncheck row, `art-dupl-gate` against the new baseline |
| The art-dupl gate | Green after the re-baseline: 11 clone groups became two real extractions (`mobileNav`, `applyNavEntry`) and 19 baseline entries, justified in `scripts/art-dupl-gate-snapshot-2026-12-06.txt` | One appshell group that only the user-mode pass shows (`goldentrace_test.go` with `href.go`, a guard clause) is accepted as the idiom, not baselined                              |
| The documents     | Every repository document names appshell; four documents were corrected from v4.1 to v4.2 today                                                                                               | The documents say "on master" dated 2026-12-05, which is true only once the daemon commits. `TODO_LIST.md` is harvested by a separate item after this report exists               |
| The release       | The plan's status is IMPLEMENTED; the inventory row reads `(none)`                                                                                                                            | The first tag `appshell/v0.1.0` and its same-train steps (section f, item 2). The proxy-smoke matrix lists published modules only and does not list appshell                      |
| The scratch root  | `/home/lars/.cache/go-appkit/appshell-2026-12-05/` holds 93 work copies, 57 drafts and the logs; no file of it that matters is missing from the tree                                          | It is trashed with `trash` after the report and the TODO rows are in the tree                                                                                                     |

## c) Not started

- The commit, the push and the first tag (owner acts, section g).
- The integration leg after the tag: `integration/go.mod` requires appshell, `documentedPins` is extended, the cross-module E2E is written.
- The preset leg (leg 2 of the appshell module row) and the migration train (leg 3): browser-history, CV, bank-sync, dnsblockd, webphone.
- The harvest of this report into `TODO_LIST.md` (a separate item after this report exists).
- Trashing the scratch root (after the report and the TODO rows are in the tree).
- A performance baseline for the module.
- The upstream follow-ups: templ-components#108 (the Datastar self-host ask) and issue #105 (the htmx 2.0.11 move).

## d) Totally fucked up

1. **Nothing is committed since 02:07 and the manager cannot commit.** The complete module sits in the tree with the other session's uncommitted work (test-file splits in nine modules, its reports and annotations, two TODO rows and a `CHANGELOG.md` edit). Cause, per the other session's 20:20 report: the daemon's build gate fails on a read-only Go cache. No fix was applied in this window. CI has not seen any of the module.
2. **The pin-drift module map was forgotten.** It was found by reading the script, not by a guard run, because the two network guards were not in the earlier guard list. Without it the CI `pin-drift` job would have been red on the first push. Fixed: `appshell` joined the map and the inventory today.
3. **The nightly govulncheck matrix and the root README table were forgotten** and added late. Fixed today.
4. **The lint output cap hid findings for several rounds.** The config caps output at `max-same-issues: 10`. The untruncated run became the verdict late. Fixed: the untruncated run reports 0 issues.
5. **The art-dupl guard was red after the landing:** 11 clone groups in appshell at the gate setting. Fixed by two real extractions (`mobileNav` in `appshell/mobilenav.templ`, `applyNavEntry` in `appshell/freeze.go`; the goldens stayed byte-identical) and a re-baseline of ten noise groups (19 entries, was 8) with the justification in the snapshot file.
6. **One flash writer reported green on a work copy that did not compile.** No damage: every landing was re-verified in the integration copy.
7. **Two earlier writers ran a read-only `git diff` against the rule.** Nothing in the repository was touched by a writer.
8. **One flash writer failed on the provider's five-hour usage limit** at about 04:15. Its item was dispatched again at 05:43, after the limit reset.
9. **Four documents named the note at v4.1 after it had reached v4.2.** Corrected today (`appshell/CHANGELOG.md`, `docs/agents/module-details.md`, `FEATURES.md`, `AGENTS.md`).
10. **The documents state "on master" dated 2026-12-05**, which is false until the daemon commits the tree (decision 15).
11. **The module has no performance number and no CI evidence**, and it was never built on another machine.

## e) What we should improve

1. **An untruncated run is the only lint verdict.** The config's `max-same-issues: 10` hid findings for several rounds; every lint round of a managed build should run with `--max-same-issues 0 --max-issues-per-linter 0`.
2. **A subagent's report is not evidence.** One writer reported green on a work copy that did not compile; every landing must be re-verified in the integration copy, as was done here.
3. **Check a work copy against the integration copy before taking from it.** The r4 copy was older in 19 files; only its three files were taken.
4. **The guard list of a landing must include the network guards** (`check-pin-drift`, `check-gosum-canonical`), so that a missing module-map entry is found by a guard and not by reading a script.
5. **A contract revision must be propagated to every document that cites it in the same step.** Four documents named the note at v4.1 after it reached v4.2.
6. **dprint runs on a document when it is written, not at the end of the landing.** The appshell README and STACK tables were not dprint-clean until today.
7. **A new module gets a performance baseline before anyone tunes it.** None exists for appshell.

## f) Next 8

1. ~~Commit and push the tree, then read CI back on the final pushed commit (owner act; the other session's uncommitted work rides the same tree). Done when the first live runs are read: `test (./appshell)`, `templ-fresh`, `art-dupl-gate` against the new baseline, `fleet-lint` on appshell. High, S. **→ TODO P1 — appshell release train: commit, publish and the first tag**~~ done — the tree was committed and pushed and CI run 47695944491 read test (./appshell), templ-fresh, art-dupl-gate and fleet-lint green on their first live runs (TODO_LIST.md:56)

2. ~~Cut `appshell/v0.1.0` (owner act) with its same-train steps: date `appshell/CHANGELOG.md`; add `appshell v0.1.0` to the "Latest per module" line of `AGENTS.md` and replace the "UNRELEASED" wording in `AGENTS.md`, `FEATURES.md`, `docs/agents/module-details.md`, `ROADMAP.md`, `docs/CAPABILITIES.md`, `appshell/README.md` and the root `README.md` row; add `./appshell` to the proxy-smoke matrix (published modules only); `./scripts/pre-tag-checks.sh appshell/v0.1.0`; the fresh-consumer proxy check; after the push `./scripts/module-inventory.sh` turns the `(none)` row into `appshell/v0.1.0`. High, S. **→ TODO P1 — appshell release train: commit, publish and the first tag**~~ done — appshell/v0.1.0 cut with its same-train steps: dated changelog, unreleased wording replaced, proxy-smoke slot, green gate, proxy check, inventory row (TODO_LIST.md:56)

3. ~~The integration leg after the tag: `integration/go.mod` requires appshell at the published tag, `documentedPins` in `integration/doc.go` is extended, and an E2E mounts a shell on a core `Service` and asserts a document answer, a partial answer, the lock banner and `TestPartialsScriptFree`. High, M. **→ TODO P1 — appshell release train: commit, publish and the first tag**~~ done — integration leg landed: integration/go.mod pins the published tag, documentedPins lists it, integration/appshell_e2e_test.go covers document, partial, lock banner, TestPartialsScriptFree (TODO_LIST.md:56)

4. ~~The preset leg (leg 2 of the appshell module row): `preset.Assemble` and `preset.Mount(svc)` in one call, after the first tag because preset requires published siblings, plus appkit's own contributors (the health page and status pill, the endpoints listing page, the version and metrics pill). High, M. **→ TODO P2 — appshell module: the UI composition shell**~~ routed to TODO_LIST "appshell module: the UI composition shell" (TODO_LIST.md:68; judged 2026-12-09)

5. ~~The migration train (leg 3 of the appshell module row): browser-history first, then CV, bank-sync, dnsblockd, webphone, each proving one policy surface. High, L. **→ TODO P2 — appshell module: the UI composition shell**~~ routed to ROADMAP "appshell migration train (design note section 8)" (ROADMAP.md:194; judged 2026-12-09)

6. ~~templ-components#108 (the Datastar self-host ask, filed) and issue #105 (the htmx 2.0.11 move): when the ask ships upstream, switch the default of `Config.DatastarSrc` and close the ask in note section 7; when htmx 2.0.11 lands in templ-components, bump with a regenerated golden and an explained diff. Medium, S. **→ TODO P2 — appshell follow-ups after the landing**~~ routed to TODO_LIST "appshell follow-ups after the landing" (TODO_LIST.md:73; judged 2026-12-09)

7. ~~A performance baseline for the module: benchmarks for a document answer, a partial answer and `Shell.Nav`, measured under `scripts/quiet-run.sh`, recorded under "Performance Baselines" in `AGENTS.md`. Medium, S. **→ TODO P2 — appshell follow-ups after the landing**~~ routed to TODO_LIST "appshell follow-ups after the landing" (TODO_LIST.md:73; judged 2026-12-09)

8. ~~The follow-up spikes of the old TODO row "appshell follow-up spikes after note v4" (dnsblockd with `Runtimes: none` and hidden-input CSRF, webphone with `NoInline`, `Preload` and `PartialSwap`, `dashboardui` behind `Frame`) are folded into the first real migrations of the train; that old row is closed with a pointer. Medium, M. **→ TODO P2 — appshell follow-ups after the landing**~~ done — the old spike row was closed 2026-12-06 with a pointer to the follow-ups row, its cases folded into the real migrations (TODO_LIST.md:85)

## g) Questions I can not answer myself

1. Who commits and pushes this tree: the owner, or may the manager repair the daemon's build gate (the read-only Go cache the other session's 20:20 report names) first? Nothing has been committed since 02:07, and a push also carries the other session's uncommitted work.
2. Is `appshell/v0.1.0` the first tag the owner wants, cut right after the push?
3. Should the preset leg start right after the tag, or wait until the first migration (browser-history) has proved the module on a real app?

## Verification record

Hermetic prefix for Go commands: `GOWORK=off GOTOOLCHAIN=go1.27.4`. Logs live under `/home/lars/.cache/go-appkit/appshell-2026-12-05/logs/`.

| What                                                                  | Command                                                                                                                                                           | Result                                                                                                             |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| Module suite, scratch integration copy (after the last source change) | `go build ./... && go vet ./... && go test ./... -race -count=1` in the copy                                                                                      | exit 0, `ok` for both packages (`logs/m3m4-verify.txt`)                                                            |
| Lint, untruncated, tree                                               | `cd appshell && golangci-lint run ./... --max-same-issues 0 --max-issues-per-linter 0` (golangci-lint 2.15.0)                                                     | 0 issues, exit 0 (`logs/lint-10.txt`, after the last source change)                                                |
| verify-all, appshell                                                  | `./scripts/verify-all.sh appshell`                                                                                                                                | `ALL GREEN`, exit 0, 15 s (`logs/verify-all-appshell.txt`)                                                         |
| verify-all, the fifteen other modules                                 | `./scripts/verify-all.sh` over `. cqrs realtime security systemd otel health flightrecorder flightrecorderhealth errorpages config httpx preset docs integration` | `ALL GREEN`, exit 0, 387 s, run 04:16 (`logs/verify-all-others.txt`); no file of those modules changed afterwards  |
| Generator freshness (twice: before and after the `mobileNav` merge)   | sha256 of the five `*_templ.go`, then `go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate`, then sha256 again                                               | generator exit 0 with zero updates, all five checksums identical (`logs/templ-fresh*.{before,after,generate}.txt`) |
| govulncheck, appshell                                                 | `govulncheck ./...` in `appshell/`                                                                                                                                | `No vulnerabilities found.`, exit 0 (`logs/govulncheck.txt`)                                                       |
| Twenty guards, sequential, on the final tree at 08:11 CET             | each `./scripts/<guard>`                                                                                                                                          | all 20 exit 0 (`logs/guards/final/summary.txt`, one log per guard)                                                 |
| Markdown Go snippets                                                  | `md-go-validator .` from the repository root                                                                                                                      | Valid 165, Skipped 11, Errors 0 (`logs/md-go-validator-2.txt`)                                                     |
| dprint                                                                | `dprint check --config dprint.json` on every changed markdown file                                                                                                | exit 0 on each (`appshell/CHANGELOG.md` is excluded by `dprint.json`, so dprint reports no file for it)            |
| Stack record                                                          | `bash /home/lars/.agents/skills/stack-selection/scripts/stack-drift-check.sh appshell`                                                                            | `PASS: all go.mod first-party deps ⊆ STACK.md (appshell)` (`logs/stack-drift-2.txt`)                               |
| Lint config schema                                                    | `golangci-lint config verify` in `appshell/`                                                                                                                      | exit 0                                                                                                             |

The twenty guards of the final loop, all exit 0: check-git-mutation-in-substitution, check-go-directives, check-go-tidy-stable, check-agents-deps, check-pin-drift, check-foreign-tags, check-dependabot-parity, check-workspace-charter, check-routed-destinations, check-status-index, check-golangci-configs, check-consumer-claims, check-sse-protocol, check-gosum-canonical (every module on disk, against proxy and sumdb), check-art-dupl, check-module-licenses, check-features-claims, check-response-drain, check-module-inventory, check-structure-linter.

## Repo state at stop (2026-12-06 08:11 CET)

- HEAD `4f0331c31`, the daemon's auto-commit of 2026-12-05 02:07:49 CET, equal to `origin/master`; `git rev-list --count origin/master..HEAD` prints 0. The daemon has committed nothing since (31 hours before this report).
- `git status --short` lists 128 entries. 63 are under `appshell/`: one tracked file modified (`appshell/.golangci.yml`) and 79 untracked files, which git lists as 62 entries because the two all-untracked directories `appshell/appshelltest/` (3 files) and `appshell/testdata/` (16 files) collapse into one entry each; HEAD already carries `appshell/.golangci.yml` and `appshell/LICENSE` from the 2026-12-04 attempt (commit `5a97f0114`).
- This session's changes outside `appshell/`: `.github/dependabot.yml`, `.github/workflows/ci.yml`, `.github/workflows/govulncheck.yml`, `AGENTS.md`, `FEATURES.md`, `README.md`, `ROADMAP.md`, `docs/CAPABILITIES.md`, `docs/DOMAIN_LANGUAGE.md`, `docs/MODULE_INVENTORY.md`, `docs/agents/module-details.md`, the design note and the plan under `docs/planning/`, `docs/status/README.md` (shared: one index row of this session beside the other session's edits), `go.work`, `go.work.sum`, `scripts/art-dupl-baseline.json`, `scripts/module-inventory.sh`, `scripts/check-pin-drift.sh`; new files `scripts/art-dupl-gate-snapshot-2026-12-06.txt`, `docs/feedback/outgoing/2026-12-05_templ-components-datastar-self-host-ask.md`, the report of 21:12 and this report.
- The other session's uncommitted work shares the tree and is not this session's: test-file splits in cqrs, errorpages, flightrecorder, flightrecorderhealth, health, integration, otel, realtime and systemd (twelve modified test files plus sixteen new `*_test.go` files), its two reports of 2026-12-05, its annotations on twelve older reports (four of 2026-11-13 were still being annotated between 07:42 and 08:20 while this report was prepared), two routed rows in `TODO_LIST.md` (the integration re-pin row in P1 and the httpx fuzzing row in P2) and its root `CHANGELOG.md` edit.
- CI on `4f0331c31`, push run 47517169531 (2026-12-05 11:58 UTC): 47 jobs, 45 success, 1 failure (`ci-preflight`, designed red until the SSH secret is restored), 1 skipped (`structure-linter`). The nightly `flake` and `govulncheck` runs on the same commit succeeded. The new CI pieces have no live run.
- The module is uncommitted and unreleased. The first tag is the owner's act.

## Added at stop (2026-12-06 11:15 CET)

- Correction 2026-12-06 11:15 CET, verified against `git diff HEAD -- TODO_LIST.md`: the other session's uncommitted `TODO_LIST.md` work is larger than the "two routed rows" named above; by 09:13 it had added 22 rows (its annotate pass of 2026-12-06), all additions and none a change of an existing row. HEAD has 92 bullet rows and the working tree 116: 22 of the other session and 2 of this one.
- The six TODO lines of this report landed byte-exact: the batch pre-flight of `docs-gates freshness . --pre-flight` said SAFE on the third draft (the first flipped 14 historical items, the third none), `--land-parity` reported all six verbatim, and the corpus-wide `--audit-all` count went from 88 before the landing to 85 after (three historical items harvested, none flipped). Landed: the appshell module row keeps legs (2) and (3) open; the module-bay row, the spike-artifacts row (not recoverable: the `/tmp` clones were lost) and the follow-up-spikes row (superseded by the module) are closed with their verdicts; the release-train row in P1 and the follow-ups row in P2 are new. The routed marker of section f items 1 to 3 says "commit, publish and the first tag" to match the row title, because `push` sat on seven living lines.
- The index row of this report was added to `docs/status/README.md`; `./scripts/check-status-index.sh` is green.
- The final record on the final tree (10:42 to 10:56 CET): the twenty guards all exit 0 again; `md-go-validator .` reports Errors 0; `dprint check` on every changed markdown file exits 0; `docs-gates freshness .` is FRESH; `docs-gates annotate .` is CLEAN (228 files, 4839 struck items, 0 findings); `./scripts/verify-all.sh` over all sixteen modules prints `ALL GREEN` (exit 0, 644 s, finished 10:56:56 CET).
- `AGENTS.md` gained one sentence in its docs-gates gotcha (the batch shape of a pre-flight).
- The scratch root's work copies (93), drafts (57), briefs and the integration copy were trashed with `trash`; its `logs/` directory stays (1.7 MB) as the evidence this report cites.
- HEAD is still `4f0331c31`; nothing is committed, published or tagged.

## Outcome (appended 2026-12-07 17:40 CET)

Section f items 1 to 3 are done. The record with commands and results is the 11:34 report of
2026-12-07 and its outcome block.

- Item 1 (commit, push, read CI back): the daemon committed the tree on 2026-12-06 (`70d4174a0`
  to `7c6229976`) and the pushes landed. CI run `47695944491` on `7c6229976`: 49 jobs, 47
  success, `ci-preflight` red by design, `structure-linter` skipped; the first live runs of
  `test (./appshell)`, `templ-fresh`, `art-dupl-gate` and `fleet-lint` succeeded.
- Item 2 (the tag): `appshell/v0.1.0` was created at 13:40 CET on 2026-12-07, on commit
  `345398aa3`, and pushed at 13:54 by another session. The changelog is dated, the release-state
  wording, the `proxy-smoke` slot and the module inventory row (`docs/MODULE_INVENTORY.md`) carry
  the tag, the proxy serves it, and the fresh-consumer proxy check printed `PASS`.
- Item 3 (the integration leg): `integration/go.mod` requires the published tag, `documentedPins`
  in `integration/pin_drift_test.go` lists it, and `integration/appshell_e2e_test.go` mounts a
  shell on a core `Service` through `Shell.Mount`, exercises a `LockBanner` and runs
  `appshelltest.TestPartialsScriptFree`. Verified at 17:00 CET on `05f25db08`:
  `./scripts/check-go-tidy-stable.sh integration` exit 0, the integration suite `ok` under
  `-race`, and `TestAppshellMountsOnCoreServiceThroughPublishedTags` passes. CI run
  `47862015111` on `05f25db08`: `test (./integration)`, `go-tidy-stable`, `test (./appshell)`,
  `templ-fresh`, `proxy-smoke (appshell)`, `module-doc-claims`, `pin-drift` and `fleet-lint`
  success.
- The TODO row "appshell release train" was closed at 16:14 CET. Items 4 to 8 stay open where
  they were routed.
- The formatter fact behind the red `templ-fresh` job of 2026-12-07: the committed
  `appshell/frame.templ` form is the formatter's output (the template had landed unformatted),
  and the regenerated file landed at 12:26 CET as commit `10138ec1e`. Evidence: the 11:34 report
  and the errata of the 07:02 report.
