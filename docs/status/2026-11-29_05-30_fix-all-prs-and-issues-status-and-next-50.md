# Fix-all pass: 15 open PRs and 6 open issues — status and next 50

> **CLOSED 2026-11-29 06:55 CET:** everything below is resolved. The whole change set landed on master as `7adc8f3` (+ FEATURES/TODO pass `5aca449`, `9c7ac95`), pushed; CI on `9c7ac95` = 44 green, `pin-drift` green, the only red is the designed `ci-preflight` SSH-secret gate (`structure-linter` now skips there instead of failing). All 14 open PRs closed as superseded (#99 included) and all 6 issues closed with fix references; go-sse/cqrs-htmx hold lifted; nextd queue marked done.

**2026-11-29 05:30 CET · Executor: Crush (fix-all session, started 2026-11-28 19:15) ·
Input:** the owner's `gh pr list` / `gh issue list` output and "fix all".

**Headline:** every fix for the PR queue and five of the six issues is written and
verified locally, and NOTHING has reached origin master. All of it sits in a scratch
worktree (`/home/lars/projects/go-appkit-fixall`, detached, auto-committed by the daemon
as junk-message commits). Issue #83 (cqrs audit) is not started. No PR is merged or
closed, no issue is closed. The session lost its first working copy when `/tmp` was
wiped overnight and rebuilt everything from scratch.

## Scope and what was found

| Item                                | Verdict                                                                                                                                                                        |
| ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Master CI                           | red on every push since at least 2026-11-24: `pin-drift` (integration pins httputil v1.9.0, v1.9.1 is published)                                                               |
| Every open PR                       | shows `structure-linter` FAILURE: the job ran on pull requests and died installing the private binary (no SSH on PR events by design) — no PR could go green                   |
| PR #106                             | merged by the owner at 19:40 CET (otel `go 1.27` floor) while this session was in recon                                                                                        |
| PR #99                              | sibling of #106 carrying 13 more files (pin bump, shfmt quoting, seven `// skip-validate` fences, link fixes, AGENTS/TODO lines) under a misleading title                      |
| PR #98 / #104                       | `test (./health)` red: go-health v0.10.0 panics registering `GET /version` on an unstamped probe (same class as issue #85)                                                     |
| PR #102 / #98                       | `test (./preset)` red: go-sse v0.7.0 pulls a-h/templ v0.3.1100, preset still had templ-components v1.26.0 (the recorded go-sse hold's root cause)                              |
| PR #98                              | `agents-deps` red: AGENTS.md table said httputil v1.8.0                                                                                                                        |
| PR #97                              | `test (./integration)` red only on `TestGoModPinsMatchDocumentedPins`                                                                                                          |
| go-sse hold                         | recorded unblock trigger is MET: catalog v4.15.1 requires templ v0.3.1100 with zero `ResolveAttributeValue` uses; integration suite green on cqrs-htmx v4.19.1 + go-sse v0.7.0 |
| `scripts/check-module-inventory.sh` | pre-existing red: separator/blank-line formatting drift and a degraded-mode bug (origin unreachable marks every tag local-only)                                                |

## a) Fully done (in the worktree, verified)

1. Dependency wave, PR #98 content merged onto master (14 modules' go.mod/go.sum + go.work.sum).
2. Issue #85 fix, two halves:
   - health: dashboard-less default route set is `DefaultRoutes()` with `Version` cleared (`probeOnlyRoutes`); explicit `WithProbeRoutes` keeps go-health's boot-time panic. Tests: `TestMount_ProbeOnlyRegistersKubeletRoutes` (+ `/version` 404), new `TestMount_ExplicitVersionRouteKeepsGoHealthContract`.
   - preset: probe stamped with `Config.Version` (go-health now a direct require of preset); dashboard-less mount requests the probe routes without the version endpoint (works against the PUBLISHED health v0.3.2 too). `TestNew_NoDashboard` asserts `/version` and the `/readyz` stamp.
3. Issue #84 fix: resolved profile now reaches the middleware builder (`applySecurity(..., legs.security)`, `securityMiddlewares(cfg, profile)`); `APPKIT_SECURITY=strict` without origins rejects with `preset.strict_origins_missing` naming the `Config.Security` remedy. Ruling recorded: `Enabled: false` leaves the profile inert. Tests: `TestSecurity_EnvStrict_RejectsWithoutOrigins` (written, NOT yet run).
4. Issue #61 fix: `httpx.WithStatus(code, body)` + `httpx.Status[T]`; non-2xx answers 500 (`httpx.success_status_invalid`, Corruption family). Tests pass (`TestResultHandler_WithStatus`, `...RejectsNon2xx`); httpx suite green.
5. Issue #60 fix: `MetricsConfig.AggregatesOnly` drops method/route labels, folds status into `status_class`. Root suite green (`TestMetrics_AggregatesOnly`).
6. Issue #59 fix: `health.WithStrictReadiness(path)` regrades go-health's readiness response (503 on anything but pass). Health suite green (two new tests).
7. Integration wave, PR #97 content + httputil v1.9.1 + `documentedPins` + hold removed from `check-pin-drift.sh`; integration suite green; local `pin-drift` guard green.
8. CI fix: `structure-linter` gated on new `ci-preflight` output `ssh_key_present`, SSH setup steps added; actionlint green.
9. PR #99 non-floor content: shfmt quoting, seven skip-validate fences, CAPABILITIES/planning link fixes, AGENTS shfmt gotcha. `md-go-validator` 0 errors.
10. `check-module-inventory.sh` normalization + degraded-mode fix; guard green.
11. Docs: AGENTS.md deps table and five stale claims; module-details dependency lines; health README; CHANGELOG `[Unreleased]` entries in 14 modules.

## b) Partially done

- Verification: `verify-all.sh` (build, vet, race, lint, all 15 module dirs) was ALL GREEN once, BEFORE the #84, #61, #60, #59 edits. After them only root, httpx and health suites were re-run. Preset (with the #84 change), lint on the four touched modules, `check-response-drain`, `check-art-dupl`, tidy-stable on the final tree: NOT re-run.
- Landing: not started. Plan was: `git diff origin/master` from the worktree applied to the main checkout in one batch so the daemon commits it.

## c) Not started

- Issue #83 (cqrs command/query audit + tracing metadata on by default): the largest item, untouched.
- Merging/closing the 14 open PRs; closing issues #85, #84, #61, #60, #59 with comments.
- FEATURES.md rows for the four new features; TODO_LIST harvest; annotating `docs/drafts/strict-env-degrades-to-standard.md`.
- `nextd done` for finished queue items.

## d) Totally fucked up

- **Nothing landed in 10 hours.** Recon alone burned most of the first session's context on raw CI logs.
- **Scratch in `/tmp`**: the whole first working copy was lost with the overnight `/tmp` wipe (the AGENTS load-flake note already warns about `/tmp` sweeps). Rebuilt in a sibling directory.
- **The daemon commits inside worktrees**: it auto-committed my uncommitted merges as detached commits (`10544a3`, `28320b2` and six more), so "uncommitted staging area" was a false assumption.
- **Sloppy scripted edits**: one script wrote the httpx test body into `httpx/doc.go` (recovered from git); three python passes aborted on wrong anchors; the metrics label join took four test rounds.
- **`gh pr view` hint spam** and `| head` on a guard log once (against the repo's own no-pipe rule; no verdict was affected).

## e) What we should improve

- Land in small verified batches instead of one 60-file big bang; the pin-drift fix alone could have been on master hours ago.
- Keep scratch outside `/tmp` and expect the daemon to commit anywhere; never rely on an "uncommitted" state.
- Read logs through grep, never raw; cap every tool output.
- The auto-commit daemon makes atomic landings impossible from a worktree; a branch-and-PR flow (like PR #99/#106 were made) is the right shape for multi-file fixes here.
- `check-module-inventory`, `md-go-validator` and `shfmt` were red on master unattended: none is wired into CI.

## f) Next 50

1. Re-run `verify-all.sh` on the final worktree; fix anything red.
2. Run `check-response-drain`, `check-art-dupl`, `check-go-tidy-stable`, `cqrs-lint`, `check-pin-drift` on the final tree.
3. Confirm master and origin did not move again; rebase the worktree diff.
4. Land batch 1 on master: integration pin v1.9.1 + `documentedPins` + CI fix + shfmt quoting (fixes the two standing reds).
5. Land batch 2: dependency wave + health/preset fixes + AGENTS table + CHANGELOGs.
6. Land batch 3: integration wave + hold removal.
7. ~~Land batch 4: #84, batch 5: #61, batch 6: #60, batch 7: #59, each with its CHANGELOG.~~ done — 76-file landing carries all four fixes + 14 module CHANGELOGs; shipped in the 2026-12-07 tag wave; commit 7adc8f3
8. Watch the CI run of the final pushed commit; rerun on the known post-tag race class.
9. Close #98, #104, #103, #102, #101, #100, #96, #95, #94, #87, #63, #105 with "landed in `<sha>`" comments.
10. ~~Close #97 after the integration batch is on origin.~~ done — Issue #97 closed on GitHub 2026-11-29 as superseded-by-master once the integration pin wave (httputil v1.9.1, cqrs-htmx v4.19.1, go-sse v0.7.0) landed in 7adc8f3 on origin — 2026-11-29_07-03_fix-all-close-out-what-shipped-what-went-wrong-and-next-30.md:28
11. ~~Close #99: floor shipped via #106, the rest landed in batch 1.~~ done — PR/issue #99 closed as superseded: the otel Go floor shipped through merged PR #106 (2026-11-28), the non-floor hunks rode master in 7adc8f3 — 2026-11-29_07-03_fix-all-close-out-what-shipped-what-went-wrong-and-next-30.md:29
12. ~~Close #85, #84, #61, #60, #59 with fix commit and test names.~~ done — All five issues closed on GitHub 2026-11-29 with named fixes and tests (TestNew_NoDashboard, TestSecurity_EnvStrict_RejectsWithoutOrigins, TestResultHandler_WithStatus*, TestMetrics_AggregatesOnly, TestWithStrictReadiness_*), each verified present in the tree — 2026-11-29_07-03_fix-all-close-out-what-shipped-what-went-wrong-and-next-30.md:32
13. ~~`nextd done` for each closed item.~~ done — Close-out row 13 records `nextd done` on the six issues; today's nextd queue holds no trace of the six, consistent with closure — 2026-11-29_07-03_fix-all-close-out-what-shipped-what-went-wrong-and-next-30.md:40
14. Issue #83: load the go-cqrs-lite skill, read `cqrs/commands.go`, `system/v4` stores, the v5 audit blueprint.
15. #83: command-audit middleware first in `DefaultCommandMiddleware`.
16. #83: correlation/request ID source order; causation only when real.
17. #83: query-audit middleware with Metadata default, Full opt-in.
18. ~~#83: expose the stores; cross-check `cqrs-lint` (zero-tracing, passive-store rules).~~ done — The audit stores are exposed as EventService.CommandStore()/QueryStore() (since f63f771cf, 2026-11-24) and the cqrs-lint cross-check ran clean ("No findings") — cqrs/commands.go:118
19. #83: race test + CHANGELOG + README cookbook; `cqrs-lint scorecard` delta.
20. FEATURES.md: rows for `WithStatus`, `AggregatesOnly`, `WithStrictReadiness`, preset fixes.
21. ~~TODO_LIST: drop rows for #59/#60/#61/#83/#84/#85.~~ done — TODO_LIST carries no open row for any of the six issues; the only mentions left are the [x]-done route-registry row and the release-wave header note — TODO_LIST.md:49
22. ~~Annotate the #84 draft as resolved.~~ done — The #84 draft doc carries a RESOLVED 2026-11-29 header naming go-appkit#84 and preset v0.1.2, added in commit 9c7ac95 — docs/drafts/strict-env-degrades-to-standard.md:3
23. Update FEATURES/dashboard notes for go-health v0.10.0 (method-qualified probe routes).
24. Check preset README for the strict-env wording.
25. ~~Add `md-go-validator` and `shfmt` to CI or pre-commit (they were red unattended).~~ routed to TODO_LIST "md-go-validator and shfmt wired into CI or the pre-commit ho" (TODO_LIST.md:180; judged 2026-12-22)
26. Wire `check-module-inventory` into CI now that it is deterministic.
27. Decide the `file-size-check` backlog row PR #99 drafted (21 Go files over 350 lines) — verify, then add to TODO_LIST or drop.
28. PR #99's "RE-MEASURED docs-gates" TODO sentence: re-measure, do not copy.
29. ~~Root README: check the metrics doc block still validates (`md-go-validator`).~~ done — The root README metrics block (incl. AggregatesOnly and status_class) validates: md-go-validator README.md re-run 2026-12-22 gives 17 valid fences, 0 errors — README.md:287
30. Release trains for the touched modules (health, preset, httpx, core) — owner's call; every fix is unreleased until tagged.
31. Template-repo stamp bump after any core/preset train (standing ritual).
32. Re-run `docs-gates` and the status-index guard after this report.
33. Health: consider a stamped-probe accessor so `Mounted` can show the version without `WithVersion` plumbing.
34. Preset: an env-carried origins list was declined (frozen grammar); revisit if a consumer asks.
35. httpx: `WithStatus` on `ResultHandlerWithValidation` (should work unchanged; add a test).
36. ~~httpx: document `Status[T]` in README's bind section.~~ done — Status[T]/WithStatus are documented in httpx/README.md as the "Success status" section directly after the bind section, with example, 2xx rules and pinning tests — httpx/README.md:62
37. Metrics: `status_class` naming vs webphone's `webphone_http_requests_total{status_class}` — confirm shape parity in a review.
38. Health strict readiness: add a godoc Example.
39. Integration: drop `versionlessProbeRoutes` once health's next tag ships the new default.
40. go-sse v0.7.0 in realtime: check `WithOnDrop`/`OnDisconnect` adoption (the 2026-11-03 watch row).
41. cqrs: re-verify README cookbook snippets against the go-cqrs-lite patch wave.
42. preset parked adoption (`Endpoints` passthrough): still parked until the next core tag.
43. Main checkout carries three unpushed local commits (go-directive change + revert + two `.ci-*.json` dumps) that are not mine — owner decides.
44. Remove the scratch worktree after landing (`git worktree remove`).
45. Session-close ritual: CI green on the final pushed commit, every new job had a live run.
46. Re-run `./scripts/count-adopters.sh` only at the six-month gate (not due).
47. Record the "daemon commits in worktrees" fact in AGENTS.md Gotchas.
48. Record "pin-drift red blocks every PR's merge ref" as a triage first step.
49. govulncheck on the bumped graph (nightly covers it; spot-check preset).
50. ~~Ask the owner about commit authorization for branch-and-PR landings (see Q1).~~ done — The ask stayed open until the owner granted a standing authorization covering commit, push and PR creation for branch-and-PR landings, recorded in the 2026-12-15 onramp report and used by PR #112 and later PRs — 2026-12-15_03-25_seventh-report-t18-done-pr112-conflicting-on-changelog-master-moved-govulncheck-red-four-idle-days.md:58

## g) Questions

1. **Landing mode.** The auto-commit daemon only produces junk-message commits on master. May I create branches, commit with real messages, and open PRs for the remaining landings (as PR #99/#106 were made), or must everything go through the working tree?
2. **Hold lift.** I removed the 2026-11-06 go-sse/cqrs-htmx hold because its recorded unblock trigger is verifiably met and the integration suite is green. Confirm, or keep the hold and I will drop the #97 part.
3. **Releases.** The fixes for #59/#60/#61/#84/#85 only reach consumers after health, httpx, preset and core tag. Do you want a release train cut in this session, or will you tag?

_Checking commands:_ `cd /home/lars/projects/go-appkit-fixall && ./scripts/verify-all.sh` (log, never piped); `git -C /home/lars/projects/go-appkit-fixall diff origin/master --stat`.
