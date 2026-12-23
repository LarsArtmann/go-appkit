> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status report: native query log + client tracking (SUPERB v2), 2026-11-27 05:23 CET

> **Scope:** the execution session of 2026-11-27 01:00 to 05:23 CET, the second execution
> session of the plan
> [`2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md`](../planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md).
> Previous report:
> [`2026-11-26_23-42_SUPERB-native-query-log-full-status-and-self-review.md`](2026-11-26_23-42_SUPERB-native-query-log-full-status-and-self-review.md).
> **State at writing:** STOPPED on owner request. Every uncommitted item below is on disk and
> is listed with its exact location; nothing uncommitted is lost.

## 0. Headline

- The three reds this work had put on the cqrs-htmx tip are fixed and on origin. CI run
  45918251601 on `5afc85fd`: `test`, `lint (dashboardui)`, `lint (setup)` green. The three
  remaining reds are foreign (section d).
- The four reds on the go-appkit tip are fixed locally and every one was verified against the
  exact tool the CI job runs. They are in daemon commits `cd24a16` to `385212d`, which were not
  pushed at 05:23 (`origin/master` was still `bb7e26c`), so CI has not confirmed them yet.
- The go-cqrs-lite branch is split into the two commits its own checklist demands, rebased onto
  master `56d1a5f9b`, and green on every changed module and every consumer module. It is NOT on
  master and NOT pushed.
- Client tracking: the server endpoint (T14) is written and tested. The tracker script (T15) is
  written but has no test file. The setup wiring (T17) is half written and was never compiled.
  T18 to T21 are not started.
- Two things went wrong in this session and both are mine: I over-deleted a validation check
  and restored it; and a subagent was cut off mid-run by a session restart.

## a) Fully done and verified

| Task                         | What                                                                                                                                                                                                                                                                                                          | Evidence                                                                                                                                                 |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Pipeline test fix            | `TestDispatchPipeline_QueryCarriesClientID` served through `App.Middleware()`                                                                                                                                                                                                                                 | daemon commit `1d17ecd9`; CI `test` job green on `5afc85fd`                                                                                              |
| dashboardui lint             | import order, `BeforeEach` for the user ID, blank line                                                                                                                                                                                                                                                        | `b7f42483`; `golangci-lint` from `dashboardui/` 0 issues; 4 of 4 specs ran; CI green                                                                     |
| setup cyclop                 | audit-store rejection moved into `validateAuditStores`; `validateDisableService` is byte-identical to its pre-audit-trail state (diffed against `0fb2e591`)                                                                                                                                                   | `5afc85fd`; lint 0 issues; 4 audit-store tests green; CI green                                                                                           |
| Commit gates in worktrees    | `check-conflict-markers.sh` and `check-debug-files.sh` tested `.git` as a directory, so every authored commit from a linked worktree died in the first hook block. Both now ask git. Each new self-test case was run red against the old gate first                                                           | `d30a728f`; conflict-markers self-test 14/14, debug-files 10/10, shellcheck clean                                                                        |
| Private worktree             | `/home/lars/.cache/ch-tracking/wt` on `feat/client-tracking`; master was fast-forwarded to it and pushed (`cc14b195..5afc85fd`), pre-push gates green                                                                                                                                                         | `git ls-remote origin master` = `5afc85fd`                                                                                                               |
| go-appkit T07.3              | audit-wiring Notes line in `docs/agents/module-details.md`                                                                                                                                                                                                                                                    | on disk, daemon commit                                                                                                                                   |
| go-appkit art-dupl           | `//art-dupl:accept` on the nil-logger guard in `cqrs/audit.go`. The red was caused by my own T02 rewrite: the same job was green on `2476d39`                                                                                                                                                                 | gate green locally with art-dupl 0.10.0; also green with a binary built from the CI pin `93432fd9`, and red with the directive removed in a scratch copy |
| go-appkit cqrs-lint          | F032 and A016 are now config-level disables in the root `.cqrs-lint.json`; two inline directives removed. The inline form had drifted twice in one package because both rules anchor on "first import" / "first Use call"                                                                                     | `GOWORK=off cqrs-lint .` from root: "No findings. Clean!", zero warnings; cqrs tests `-race`, vet, lint green                                            |
| go-appkit core v0.13.1 truth | integration pin bumped with `go get` (one line plus two sum lines), `documentedPins`, FEATURES claim, root CHANGELOG `[0.13.1]` dated 2026-11-24, AGENTS release state, `docs/MODULE_INVENTORY.md` regenerated. Verified the tag delta myself: the module differs from v0.13.0 by exactly one line (`go.mod`) | `check-pin-drift`, `check-features-claims`, module-inventory, routed, directives, status-index all rc 0                                                  |
| go-cqrs-lite T13 split       | `a76ded1c7` became `2d1818232` (v4 train + docs, golden regenerated with the core/v5 stash held out) and `35fa58baf` (core/v5 + golden), rebased onto `56d1a5f9b`                                                                                                                                             | lockstep test, core/v5 build/vet/tests green                                                                                                             |
| go-cqrs-lite blast radius    | full tests: query/v4, core/v5, system/v4, metaengine/v4, sqliteengine/v4, tursoengine/v4; `-short`: systemscenario, systemtest, systemcatalog, system/integration, benchkit, scheduling/engine, api-stability, cqrs-lint, doc-check, cqrs-upgrade, cqrs-gen                                                   | all rc 0. `system/v4` failed once under load 55 with a snapshot deadline, then passed 3/3 and full at load 19                                            |
| T14 TrackHandler             | `tracking.go` (types, caps, same-origin guard before the body read, `MaxBytesReader`, attribution from context or header, sink write on `context.WithoutCancel` + 5 s), `tracking_embed.go`, `tracking_test.go`                                                                                               | `go test -run 'Track\|TrackedEvent'` rc 0; 16 top-level tests                                                                                            |
| Signals-journal feasibility  | a scratch module against PUBLISHED pins (system v4.19.1, sqliteengine v4.9.2): an undeclared `"signals"` collection accepts `StreamAppend`, reads back per stream and whole-journal, and survives close and reopen; the event adapter has `Serialize=true`                                                    | probe output in the session log, `/tmp/sigprobe`                                                                                                         |

## b) Partially done

| Task                            | On disk                                                                                                                                                                                                                                                                                                              | Missing                                                                                                                                                                                                                                                                              |
| ------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| T15 tracker.js                  | `/home/lars/.cache/ch-tracking/wt/tracking/tracker.js`, 520 lines, `node --check` passes. Written by a subagent to the spec I gave it (fetchLater with `activateAfter`, abort-and-resend, local keepalive shim, four signals, three opt-outs, shared device key)                                                     | **I have not read it.** No review against the spec yet                                                                                                                                                                                                                               |
| T16 JS tests                    | nothing                                                                                                                                                                                                                                                                                                              | `tracking/jstests/tracker.test.js` was never written: the session restarted and cut the subagent off; I resumed it but no report arrived before this stop                                                                                                                            |
| T16 Go wrapper                  | nothing                                                                                                                                                                                                                                                                                                              | the shared `runJSSuite` helper and `TestTrackerJSSuite`                                                                                                                                                                                                                              |
| T16 API pins                    | nothing                                                                                                                                                                                                                                                                                                              | `api_surface_compat_test.go` rows                                                                                                                                                                                                                                                    |
| T17 setup wiring                | `setup/tracking.go` (journal on `system.AdapterCore`, `Record`, `ForUser`, `ForClient`, `All`, sink resolution, mount, postures); edits in `setup/config.go`, `bundle.go`, `setup.go`, `mount.go`, `route_postures.go`, `config_paths.go`; `setup/go.mod` has `system/v4 v4.19.1` (via `go get`, +15 indirect lines) | **Never compiled, never formatted, no tests.** A missing comma I introduced in `setup.go` was fixed at 05:23; nothing else was checked. `metaengine/v4` is still marked indirect until tidy runs. Dep budget, footprint table, README rows, CHANGELOG, posture golden: all untouched |
| T13 landing                     | two commits ready on the branch                                                                                                                                                                                                                                                                                      | heavy gates (`#verify`, coverage, erraudit, gosec, cycles, arch, test-runtime), fast-forward of master, push                                                                                                                                                                         |
| T23 plan file                   | nothing this session                                                                                                                                                                                                                                                                                                 | section 10 log, section 8 table, deviations record, header                                                                                                                                                                                                                           |
| Root lint of the tracking files | nothing                                                                                                                                                                                                                                                                                                              | `golangci-lint run` on the root module was started as job 293 and its result was never read                                                                                                                                                                                          |

## c) Not started

T18 Playwright e2e. T19 tracking-demo example. T20 gate battery. T21 skill section (cqrs-htmx
and the go-cqrs-lite module row). T22 for the tracking work. The plan file close-out.

## d) What went wrong

1. **I deleted a check I did not own.** While moving the audit-store rejection out of
   `validateDisableService`, my edit also swallowed the `AuthHandlerConfig` rejection. I caught it
   by re-reading the region and restored it; the final file is byte-identical to its
   pre-audit-trail state. It would have shipped silently if I had not looked.
2. **A subagent was lost to the session restart.** Its script survived, its tests did not.
3. **Two misreadings cost time.** The previous report called the art-dupl and cqrs-lint reds
   "foreign, proven". They were consequences of my own T02 rewrite: CI was green on `2476d39`
   and red on the first commit that carried the rewrite. I only saw it when I compared runs.
   And a self-built copy of the CI-pinned art-dupl seemed to find no clones at all; the cause was
   my own "directive disabled" probe, which left a space-variant the tool still honours.
4. **BuildFlow's pre-commit hook fails in the cqrs-htmx main checkout.** `nix-fmt:detect` tried to
   read the git-ignored `.crush` symlink as a file. It passed from the worktree. I did not chase
   the root cause; it is a BuildFlow matter.
5. **The hook's `go-generate` step rewrites nine `adminui/*_templ.go` files in the worktree** with
   templ v0.3.1123 against the committed v0.3.1118. I restored them after every commit.
6. **Box load reached 55 to 67.** One deadline test failed under it and passed alone. I added to
   that load by running two heavy suites at the same time.

## Foreign reds, seen and not touched

- cqrs-htmx tip: `checks` (`docs/review/libs/index.render.png` 1.47 MB over the 1 MB gate),
  `lint (identity-model)` (`FoldUser` gocyclo 34 over 30), `module-architecture`
  (`.docs-gates-preflight.json` not in the root-files baseline).
- go-cqrs-lite master: `cmd/cqrs-bench/v4` tests do not build (`noFlagsForTest`, `errImpossible`
  undefined); my branch does not touch that module.
- go-cqrs-lite `go-generate` hook step: `cqrs-gen` is not on my PATH, so 103 steps reported
  "failed" in the worktree; the commits still went through.

## e) What I could have done better

- Read a test's or gate's failure against the last green run before labelling it foreign.
- Edit with smaller anchors. Both of my bad edits were large multi-line replacements.
- Compile after every wiring edit. The setup tree sat broken for the whole design phase.
- Dispatch the tracker script work earlier and review it the moment it landed, instead of
  assuming the subagent's report would arrive.
- Keep one heavy job at a time.

## f) Next, in order

1. ~~Compile, format, vet and lint the setup wiring; run `go mod tidy` hermetically.~~ done — setup wiring compiles and is formatted (gofmt, gofumpt, golines), go vet clean, hermetic go mod tidy done, setup suite ok and lint 0 issues (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:36)
2. ~~Read `tracker.js` line by line against the spec and the two retrieved guides.~~ done — tracker.js reviewed line by line against T15.1 to T15.9 and the five cached guides; all six named deviations ruled (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:41)
3. ~~Write `tracking/jstests/tracker.test.js` (cases a to s from the spec) and get it green.~~ done — the Node suite of the tracker landed on cqrs-htmx master as d5405139 (the commit resolves in that checkout and carries tracking/jstests/tracker.test.js) and passed with 23 of 23 tests (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:255)
4. ~~Add the shared `runJSSuite` helper; point the sync test at it; add `TestTrackerJSSuite`.~~ done — the Go harness for the tracker's JavaScript suite (the js suite test file and the tracking js test: the helper, TestTrackerJSSuite and the sync test) landed on cqrs-htmx master as d5405139 (the commit resolves in that checkout), and the suite it runs passed with 23 of 23 tests (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:255)
5. ~~Add the API signature pins for every new root symbol.~~ done — the API compatibility pins for every new tracking symbol, the TrackingSink method set included, landed on cqrs-htmx master as d5405139, the commit that carries the API surface compatibility test (resolves in that checkout) (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:255)
6. ~~Read job 293's lint output and fix what it names.~~ done — root lint of the tracking files re-run: 14 issues at first, 4 after the rewrite, then 0 issues (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:245)
7. ~~Setup tests: journal streams per subject, `ForUser`/`ForClient`/`All`, off-by-default with~~ done — 16 setup tests green in workspace mode: journal per subject in a transaction, bundle off with one log line, sink wins, posture rows (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:37)
   ~~one log line, `TrackingSink` and `TrackingBackend` both set is rejected, posture rows.~~
8. ~~Update the route-posture golden and its opt-in test.~~ done — the opt-in route-postures test of the cqrs-htmx setup module now expects POST /-/track public and GET /-/tracker.js public; the default golden is unchanged (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:38)
9. ~~Dep budget 25 to 27, `dep-footprint.sh` regeneration, root-size and root-clusters baselines.~~ done — The ask belonged to the cqrs-htmx sibling and its dependency budget row moved 25 to 27 there same-change with ginkgo and gomega (checked in the cqrs-htmx checkout: scripts/checks/check-dep-budgets.sh, the setup row at 27, and that repository's 2026-12-09 02-14 status report line 91)
10. ~~Run the setup and root suites in workspace mode AND `GOWORK=off` (workspace mode resolves~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root tag" (cqrs-htmx checkout, TODO_LIST.md line 182; judged 2026-12-07)
    ~~go-cqrs-lite from the local checkout, which carries unreleased code).~~
11. ~~Commit T14, T16 and T17 as separate authored commits; fast-forward master; check CI.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root tag" (cqrs-htmx checkout, TODO_LIST.md line 182; judged 2026-12-07)
12. ~~go-cqrs-lite heavy gates, then fast-forward master and push per plan decision D10.~~ done — the heavy gates of go-cqrs-lite ran, then the branch went to its master as a pure fast-forward, 9e1c62d7f..9d5d3014c (which resolves in that checkout), with CI read (2026-11-28_19-17_SUPERB-native-query-log-landing-and-close-out-pass-status-and-next-50.md:53)
13. ~~Push go-appkit master; confirm `art-dupl-gate`, `cqrs-lint`, `pin-drift`,~~ done — go-appkit master pushed (f0e0437, then 92adc07); cqrs-lint green on 92adc07 (2026-11-28_04-53_SUPERB-native-query-log-fifth-session-status-and-next-50.md:50); pin-drift and module-doc-claims success in the later all-green master run 47856449248 (2026-12-07_07-02_appshell-train-published-ahead-of-its-tag-three-ci-guards-red-templ-stale-status-and-next-50.md:123)
    ~~`module-doc-claims` green on `385212d` or later.~~
14. ~~Playwright e2e: page view, dwell, click, impression arrive attributed; GPC and~~ done — e2e/tests/tracker.spec.ts with three tests (page view and dwell, click and impression, GPC and data-tracking=off) passes in Chromium and Firefox (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:46)
    ~~`data-tracking="off"` send nothing.~~
15. ~~`examples/tracking-demo` with a read-your-signals page; boot, probe, graceful stop.~~ done — examples/tracking-demo smoke on port 8094: /health 200, tracker tag, POST /-/track 202, /signals lists the rows, SIGTERM exit 0 (2026-11-28_19-17_SUPERB-native-query-log-landing-and-close-out-pass-status-and-next-50.md:44)
16. ~~cqrs-htmx README section, setup README rows, CHANGELOG entries, `examples/README.md`.~~ done — Docs committed: root README section "Client tracking", setup README rows, FEATURES rows, three CHANGELOG entries, skill section (2026-11-27_22-53_SUPERB-native-query-log-fourth-session-status-and-next-50.md:44)
17. ~~Skill section for cqrs-htmx; module row for the go-cqrs-lite audit writer; snippet gates.~~ done — Skill section written and snippet gates green (skill-claims 98, skill-snippets 49 fences); go-cqrs-lite skill rows for the audit writer written in c1966db57 (2026-11-27_22-53_SUPERB-native-query-log-fourth-session-status-and-next-50.md:44)
18. ~~Plan file section 10, section 8, a deviations record, header status.~~ done — Plan of record closed out 2026-11-29: header status line, section 8 results table, section 9.5 deviations record, section 10 execution log with the T23 row done (2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md:730; 2026-11-28_19-17_SUPERB-native-query-log-landing-and-close-out-pass-status-and-next-50.md:147)
19. ~~TODO rows in go-appkit and cqrs-htmx for the follow-ups.~~ done at `8c1e679`
20. ~~Decide and record whether `anonymous` needs its own read accessor.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)
21. ~~Sweep the `[Unreleased]` sections of cqrs-htmx root, dashboardui and go-appkit cqrs.~~ done — The three Unreleased sections were swept in release prep: cqrs-htmx root restructured and dated v4.20.0 (2026-12-02_07-42_SUPERB-native-query-log-ninth-pass-release-wave-started-status-and-next-50.md:23), go-appkit cqrs dated 0.11.0 with the known-limit sentence replaced (2026-12-03_20-33_SUPERB-native-query-log-eleventh-pass-gcl-wave-complete-appkit-cqrs-written-status-and-next-50.md:32), and the dashboardui audit entry present (cqrs-htmx checkout, CHANGELOG.md line 15)
22. ~~Re-run the full root suite at quiet load; `TestServeDomainEvents_HeartbeatEmission`~~ done — cqrs-htmx root suite re-run green: every package ok under -race three times, and master CI green in every job on 64ea7092 (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:44; 2026-11-28_13-58_SUPERB-native-query-log-landing-pass-status-and-next-50.md:17)
    ~~failed once under load 55 and passed 5/5 alone.~~
23. ~~File the BuildFlow `.crush` finding upstream after a clean repro.~~ routed to TODO_LIST "Automation asks, six legs (repo: BuildFlow and projects-mana" (TODO_LIST.md:169; judged 2026-12-22)
24. ~~Record the templ-version rewrite in the cqrs-htmx hook as a known worktree side effect.~~ done — The side effect is on record: the hook generator is the owner system templ v0.3.1123 against the committed v0.3.1118 era (cqrs-htmx checkout, AGENTS.md line 112), and the nine-file rewrite with its restore recipe is written up as known churn (2026-12-02_07-42_SUPERB-native-query-log-ninth-pass-release-wave-started-status-and-next-50.md:52)
25. ~~Re-run the adoption census baseline only at its six-month gate (about 2027-05).~~ routed to AGENTS "Adoption census (SUPERB v17 T19, standing): re-run" (AGENTS.md:161; judged 2026-12-08)
26. ~~Recommendation read models: not in this plan; first app that asks.~~ **Superseded — 2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md.**
27. ~~`System.TrimQueryLogBefore` / `TrimCommandLogBefore`: needs the owner ruling (question 1).~~ done — Ruling settled by building: System.TrimQueryLogBefore and System.TrimCommandLogBefore landed on go-cqrs-lite origin master with tests, ratchet 235 to 237 (2026-12-02_07-42_SUPERB-native-query-log-ninth-pass-release-wave-started-status-and-next-50.md:17), and shipped in system/v4 v4.20.0 (2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md:16)
28. ~~`WithQueryAudit` / `UseQueryMiddleware`: same ruling.~~ done — Ruling recorded and the option shipped in another shape: DomainConfig.QueryAudit instead of WithQueryAudit / UseQueryMiddleware, published in system/v4 v4.20.0 (2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md:672; 2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:229)
29. ~~`JournalSweeper` on engines other than SQLite and Turso: first consumer that needs it.~~ **Superseded — 2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md.**
30. ~~Upstream `command.AuditMiddleware`, so appkit's `commandAuditor` can go.~~ **Superseded — 2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md.**
31. ~~Device key on commands: when a consumer needs pre-login command attribution.~~ **Superseded — 2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md.**
32. ~~Subject-keyed layout for the query log at about 100,000 rows.~~ **Superseded — 2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md.**
33. ~~The three foreign cqrs-htmx reds, each a small change in an area another session owns.~~ done — The three foreign reds are gone: the preflight stamp is untracked and ignored, the PNG is 470 KB, and cqrs-htmx master CI is green in every job on 64ea7092 (2026-11-28_13-58_SUPERB-native-query-log-landing-pass-status-and-next-50.md:17)
34. ~~`cmd/cqrs-bench/v4` test build on go-cqrs-lite master.~~ done — The test compile is fixed: go vet ./... is clean in cmd/cqrs-bench/v4 (go-cqrs-lite checkout, 2026-12-02_06-36_art-dupl-gate-26-new-clones-cleared-five-real-dedups-twin-directives-baseline-pins-uncommitted-self-review.md line 21)
35. ~~`cqrs-gen` on PATH for the go-cqrs-lite pre-commit hook.~~ moot — cqrs-gen now resolves on PATH (/run/current-system/sw/bin/cqrs-gen, checked with command -v), so the go-generate step of the go-cqrs-lite pre-commit hook has its binary and nothing remains to track
36. ~~Fold-over-signals in a dedicated event collection: when folds are wanted.~~ moot — Demand-gated ask: the plan of record defers events in a dedicated collection to the first app that asks for folds over signals (docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md:662) and no consumer has asked; no TODO_LIST row owns it
37. ~~Sweep the remaining stale cqrs-lint warning at `cqrs/commands.go:187` (documented noise).~~ done — the stale warning is swept: cqrs/.cqrs-lint.json disables F032 for the module scope, on origin at 92adc07, and the cqrs-lint CI job is green (2026-11-27_22-53_SUPERB-native-query-log-fourth-session-status-and-next-50.md:56; 2026-11-28_04-53_SUPERB-native-query-log-fifth-session-status-and-next-50.md:50)
38. ~~Formal deep-dive for the native query log: none required.~~ **NOT-DO — 2026-11-26_12-36_SUPERB-native-query-log-honest-status-self-review-and-50-next.md:259 formal HTML deep-dive recorded NOT-DO, none required.**
39. ~~Owner question 3 below: query strings in tracked paths.~~ done — ruling recorded: tracked paths stay pathname only, no per-path opt-in for the query string (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:229)
40. ~~Retention for the `signals` collection: the SQLite typed-WAL change makes audit rows~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)
    ~~sweepable, but nothing sweeps `signals` yet.~~
41. ~~Docs for the `TrackedEvent` JSON shape as a wire contract for consumers' own sinks.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)
42. ~~Confirm the tracker under a nonce-only CSP in the e2e.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)
43. ~~Hermetic build of the tracking-demo as an example module in `check-module-isolation~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after" (cqrs-htmx checkout, TODO_LIST.md line 182; judged 2026-12-07)
    ~~--examples`.~~
44. ~~Register the demo in every example gate (dependabot, workspace, examples table).~~ done — demo registered in go.work, the examples table, the root README and AGENTS (14 demos) on feat/client-tracking-setup (2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md:47)
45. ~~Status of the `fetchLater` quota on long-lived tabs: nothing measured yet.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)
46. ~~Update `docs/DOMAIN_LANGUAGE.md` with signal, signals journal, tracked event.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)
47. ~~Update go-appkit `FEATURES.md` when cqrs next tags (audit trail row exists, unreleased).~~ done — FEATURES.md is level with the cqrs v0.11.0 tag of 2026-12-03: the cqrs section says shipped through v0.11.0 and the audit-trail row is FULLY_FUNCTIONAL (FEATURES.md:86; FEATURES.md:118)
48. ~~Re-pin go-appkit and cqrs-htmx onto the go-cqrs-lite tags that carry T08 to T12.~~ done — go-appkit cqrs re-pinned onto query/v4 v4.11.0, system/v4 v4.20.0, metaengine/v4 v4.27.0 and sqliteengine/v4 v4.10.0, shipped as cqrs v0.11.0 (TODO_LIST.md:91); cqrs-htmx master pins query/v4 v4.11.0 (cqrs-htmx checkout, go.mod line 16)
49. ~~`docs/MODULE_INVENTORY.md` and AGENTS.md were uncommitted at 05:23; confirm the daemon~~ moot — both files are tracked and clean in the working tree now (git status --porcelain prints nothing for them), so the uncommitted-at-05:23 state is gone and there is nothing left to confirm
    ~~committed them before judging the tip CI.~~
50. ~~Close this report's rows into TODO_LIST (docs-health HARVEST) before the next session.~~ done — the plan follow-ups behind the rows of this report were closed into TODO rows in go-appkit and cqrs-htmx on 2026-11-28 (T23 close-out) (TODO_LIST.md:91; 2026-11-28_19-17_SUPERB-native-query-log-landing-and-close-out-pass-status-and-next-50.md:56)

## Addendum, 2026-11-27 05:25 CET

The tracker test suite landed after section b was written. Verified by me, not only reported:
`cd /home/lars/.cache/ch-tracking/wt && node --test --test-reporter=tap ./tracking/jstests/tracker.test.js`
gives 23 tests, 23 pass, 0 fail; `node --check tracking/tracker.js` passes;
`tracking/jstests/tracker.test.js` is 824 lines. T16's JS-test row (cases a to s plus four
extras) is therefore done. Still open and unchanged: nobody has read `tracker.js` against the
spec yet (520 lines, over the 450 target), the Go wrapper, the API pins, and every real-browser
check. The subagent named its deviations from the spec; they are unreviewed: `enable()` emits a
page view, `disable()` ends a page view without an engagement signal, bfcache `pageshow` starts
a new page view, `pagehide` counts as hidden for the shim, and engagement signals carry the
page view's referrer. Item 2 of section f is now "review", not "read first time".

## g) Questions only the owner can answer

1. **go-cqrs-lite surface.** `scripts/check-package-surface.sh` fails on ANY growth of
   `system/v4` (235 symbols, 53 files). Keep the zero-growth shapes I shipped
   (`DomainConfig.QueryAudit` as a field; retention only through the documented
   `TrimJournalBefore` recipe), or raise the ratchet to add `System.TrimQueryLogBefore` /
   `TrimCommandLogBefore` (237) and `WithQueryAudit` / `UseQueryMiddleware` (239)?
2. **Landing go-cqrs-lite.** Plan decision D10 says "master pushes only". May I fast-forward
   go-cqrs-lite master to `35fa58baf` and push, knowing master currently carries a foreign red
   (`cmd/cqrs-bench/v4` tests do not build) and the other session is active there? Or hold
   until the tag wave?
3. **Query strings in tracked paths.** The tracker and the handler both keep `pathname` only,
   so a page like `/search?q=shoes` records `/search`. Keep that (privacy by default), or should
   an app be able to opt a path into keeping its query?

## Verification record

Every claim in section a was run in this session; commands and rc values are in the session
log. Not verified: anything in section b, the pushed state of go-appkit (`origin/master`
`bb7e26c` at 05:23), and the tracker script's behaviour in a real browser.
