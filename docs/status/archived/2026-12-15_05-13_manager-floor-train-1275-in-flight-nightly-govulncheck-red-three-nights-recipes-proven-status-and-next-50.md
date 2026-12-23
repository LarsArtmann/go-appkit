> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Manager session status 2026-12-15 05:13: floor train go1.27.5 in flight, nightly govulncheck red since 12-12 on six stdlib vulnerabilities, recipes proven, three interrupted resumptions

Run: `date` → 2026-12-15 05:13:24 CET (load average 163 on 32 cores at report time).

> **Errata 2026-12-16 04:11 (verified against the job logs of run 49487520974):** section a item 16 and the index
> row say the GO-2026-7051 finding in `golang.org/x/net v0.62.0` is "imported without call paths" and "does not
> fail the job". That holds for the modules where the scanner lists it as informational only, and is wrong for
> otel and preset, where it has example traces and failed the job: the dispatched proof on `go1.27.5` came back 14
> of 16 green, not 16 of 16. The nightly matrix has 16 jobs (`.` plus 15 satellites), not 15. The dependency
> commits of 2026-12-15 15:28 CET moved x/net to `v0.64.0` in otel, preset, security, health and integration; the
> scan that proves the nightly green is still owed. Record:
> `docs/status/2026-12-16_04-11_manager-second-report-floor-train-on-origin-ci-green-on-go1275-govulncheck-14-of-16-then-x-net-swept-train-undocumented-tip-red-pin-drift-art-dupl-status-and-next-28.md`.
> Also open from that train: `flake.yml` has no `check-latest: true` on its setup-go step.

Scope: this manager session only, from the 2026-12-07 21:18 report (appshell v0.1.0 train) through now. The owner's
instruction came four times ("READ, UNDERSTAND, RESEARCH, REFLECT ... keep going until everything works"); between
the rounds the session was interrupted three times (2026-12-07 23:2x → 12-08 20:08, 12-08 21:55 → 12-10 06:12,
12-10 07:28 → 12-15 03:07), so the run has three working stretches: 12-07/08, 12-10, 12-15.

Pinned heads at report time:

| What                  | State                                                                                                                                                                                                                                            |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| origin/master         | `24cafa72b` (2026-12-11 20:15, daemon)                                                                                                                                                                                                           |
| local master          | `9ddc8bf0f`, 2 commits ahead of origin, unpushed (`5b85353af` the onramp session's seventh report, `9ddc8bf0f` `preset/README.md` after four idle days, both daemon commits of 03:40)                                                            |
| working tree          | 43 files modified, uncommitted: the floor train of this session (belts, CI, AGENTS, `.buildflow.yml`, five scripts) PLUS the strikes of a judge session in ten reports under `docs/status/` and in `docs/status/README.md` (not mine, untouched) |
| tags                  | 94 local = 94 on origin; newest `appshell/v0.1.1` (2026-12-09 23:26); no tag since                                                                                                                                                               |
| push CI on the tip    | run 48475308156 on `f972fce93` and the dynamic runs 48897443092 / 48897440831 on `24cafa72b`: every job green but the designed pair (`ci-preflight` red, `structure-linter` skipped)                                                             |
| nightly govulncheck   | RED on 15 of 15 module jobs for three nights: runs 48925322971 (12-12), 49061907525 (12-13), 49206148815 (12-14)                                                                                                                                 |
| background job        | `nice -n 10 ./scripts/verify-all.sh --skip-lint` on `go1.27.5`, started 04:50:24, 3 of 16 modules PASS at 05:13 (`.`, `appshell`, `config`), log `~/.cache/go-appkit/manager-2026-12-08/s65-verify-all-1275.log`                                 |
| other sessions active | the onramp session (seventh report 03:25 today; it leaves the govulncheck red to another session by default) and a judge session striking reports (among them this session's 21:18 report: 5 of 50 section-f items struck at 05:13)              |

## Self-review: what I forgot, what could be better, what to still improve

What I forgot:

1. **The nightly.** My state probe of 12-15 03:12 listed the scheduled runs and I read the daily
   success/failure pair as the designed `ci-preflight` pair before opening it. The failing run was the nightly
   `govulncheck`, red on every module since 12-12. A resume probe must open the failed jobs of every non-push run,
   not assume them.
2. **The CHANGELOG half of the 2026-12-08 dependency sweep.** I verified the sweep on 12-08 and computed the
   per-module deltas on 12-15; no `[Unreleased]` entry is written seven days later (the drift-tax rule of the
   release ritual: a sweep documents itself in the same session).
3. **The section-f verdicts of my own 21:18 report.** I built the truth table on 12-10 (50 items) and wrote none of
   the verdicts; a judge session is doing it now.

What could have been done better:

4. Heavy Go commands ran in the foreground of a machine at load 200: the single fixture test of 12-08 needed 51
   minutes of wall-clock for a 0.01 s test. Every heavy command since runs niced, in the background, into a log.
5. The four Z.ai dispatches of 12-08 all died (three after writing their edits, one before); I reviewed the three
   edits by reading, but the compile proof of the two README recipes landed only on 12-10. A subagent edit is not
   done until its verification command ran, and that command should have been the next step of the same hour.
6. The 12-10 stretch ended with a fact table and no report; five days passed before anyone looked at the tree
   again. A stretch that must stop writes its state into a report or a TODO claim, not only into the transcript.

What to still improve:

7. Finish a train in one stretch, or do not start it: the floor train sits half-documented in the working tree
   (belts and CI done, CHANGELOG, TODO row and the AGENTS record open).
8. One source for the toolchain belt (section e, item 2).
9. Make a red nightly loud (section e, item 3).

## a) Fully done (all verified in this session)

### 2026-12-07 stretch (appshell v0.1.0 train)

1. **Release verified and reported:** `appshell/v0.1.0` on `345398aa3`, gate green, tag pushed alone 13:54, proxy
   PASS, pkg.go.dev listed; the integration leg, `scripts/check-templ-fresh.sh` and the pre-push claims leg landed;
   CI runs 47856449248 and 47892975009 green apart from the designed pair; 93 of 93 tags equal to origin. Report
   `docs/status/2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md`
   written and indexed (`dprint`, `check-status-index.sh`, `check-routed-destinations.sh` green).
2. **`TODO_LIST.md` row 57:** item (3) half struck (the tag script sends tags, waits, sends master last), item (4)
   struck with the formatter evidence; docs-gates pre-flight SAFE, land-parity OK. Known defect: the claim
   timestamp on the row says 22:50, the edit landed 23:12.
3. **`FEATURES.md`:** the integration row for the appshell E2E; the appshell row split into "Integration E2E
   through published tags" (FULLY_FUNCTIONAL) and "Mount composition (cqrs-htmx) through published tags" (PLANNED).
4. **Second session's scripts read and self-tested:** `scripts/wait-for-proxy.sh` (both legs against the real
   proxy) and `scripts/tag-module.sh` (tags, wait, master).

### 2026-12-08 stretch (the daemon's dependency sweep)

5. **Sweep judged and kept** (newest published tags, 12 go.mod files): `./scripts/verify-all.sh --skip-lint` over
   16 modules (52 min) PASS everywhere except the integration fixture; the fixture realigned
   (`integration/pin_drift_test.go`: go-flightrecorder `v0.2.2`, go-health `v0.11.0`) and
   `TestGoModPinsMatchDocumentedPins` PASS (exit 0).
6. **Offline guards green on that tree:** pin-drift, go-directives, features-claims (11 claims), dependabot parity,
   workspace charter, module inventory, push-order (14 pins), foreign tags, response-drain, sse-protocol,
   routed-destinations (11 enforced, 0 dead), status-index, git-substitution.
7. **`AGENTS.md` dependency table** stale (`httputil v1.9.0`, `endpoints v0.1.0` against go.mod `v1.9.1`, `v0.2.0`):
   fixed by the other session's edit, committed 22:55; CI `agents-deps` and `test (./integration)` green since.

### 2026-12-10 stretch

8. **`scripts/install-hooks.sh --self-test` gained the two pre-push legs** (subagent-written, reviewed by reading):
   the fixture claim is `appshell **v0.0.0**` now, a version no module will release, so the born-red leg cannot turn
   green when a real tag appears; `bash -n` OK, shellcheck clean, 12 self-test legs OK (green exit 0, red exit 1),
   `--check` OK (3 hooks active). Commit `3f651a5cd`, on origin.
9. **`docs/MODULE_INVENTORY.md` regenerated** for `appshell/v0.1.1`, dprint, `module-inventory.sh --check` green.
10. **CI `templ-fresh` prints the full patch** of a stale regeneration (was `--stat`); actionlint green.
11. **`appshell/README.md` "Testing your shell"** points at `integration/appshell_e2e_test.go` as the reference;
    appshell vet and race tests green (2.9 s, 1.0 s).
12. **`md-go-validator .`** was red on one Go excerpt of the BuildFlow ask (a source quotation): marked
    `// skip-validate`; 172 valid, 12 skipped, 0 errors.
13. **The two README recipes proven** (written 12-08 by subagents that died before reporting, committed 22:55):
    health "Binary readiness for load balancers: WithStrictReadiness" and httpx "Success status: WithStatus and
    Status[T]". Read against the code (`NewProbe`, `New`, `RegisterRoutes`, `WithStrictReadiness`, both pinned test
    names, the 500 of `httpx.success_status_invalid`, the 204 rule, the default `/readyz`); compile proof in scratch
    modules against the published tags: tidy, build and vet exit 0 for both.
14. **Self-tests re-run:** claims guard (all legs, among them the four leg-4 variants of the fix-it-all session) and
    templ-fresh (three legs) green.
15. **Evidence housekeeping:** the 77 MB throwaway module cache of the 12-07 proxy check trashed; the logs kept.

### 2026-12-15 stretch (so far)

16. **The nightly triaged.** Six Go standard library vulnerabilities at `go1.27.4`, each fixed in `go1.27.5`
    (published 2026-12-04 21:51 UTC), each with call paths in this repository's code: GO-2026-7037 (`net/http`),
    GO-2026-7038 (`encoding/json`, `encoding/json/v2`), GO-2026-7039 (`mime/multipart`), GO-2026-7049
    (`net/http`), GO-2026-7051 (`net/http`), GO-2026-7052 (`net/http/internal/http2`). Per module the scanner
    reports "affected by 1 to 6 vulnerabilities from the Go standard library" (root 4, otel and preset 6). A seventh
    finding, GO-2026-7051 in `golang.org/x/net v0.62.0` (fixed in `v0.64.0`), is imported without call paths in the
    eight modules that resolve x/net and does not fail the job.
17. **Root cause of "CI never moved":** `actions/setup-go` with `go-version-file: go.mod` (`go 1.27`) and
    `check-latest: false` took the patch cached on the runner image and exported `GOTOOLCHAIN=local` (the log of
    every job: "Setup go version spec 1.27", "Found in cache @ /opt/hostedtoolcache/go/1.27.4/x64",
    "GOTOOLCHAIN: local"), so CI stayed on `go1.27.4` for ten days after the fix was published.
18. **Static half of the floor train, green:** 81 mentions of `go1.27.4` classified; the belts of 27 files bumped
    to `go1.27.5` and `APPKIT_TOOLCHAIN_PATCH=1.27.5` in `scripts/lib/toolchain.sh`; `check-latest: true` on all
    11 setup-go steps (10 in `ci.yml`, 1 in `govulncheck.yml`) with the reason in both headers; actionlint, dprint,
    `bash -n`, shellcheck (six changed scripts, 0 findings) and `check-go-directives.sh` green. The historical
    mentions stay verbatim (root `CHANGELOG.md`, `appshell/CHANGELOG.md`, three struck TODO rows, the gopls gotcha).

## b) Partially done

1. **Floor train go 1.27.4 → 1.27.5** (started 03:3x today, uncommitted except one belt):
   - In the working tree: the belts of `.agents/skills/appshell/references/templ-toolchain.md`, `.githooks/pre-commit`,
     `README.md`, 14 module READMEs, `appshell/appshell-classes.txt` with `appshell/classinventory_test.go` (the
     same regenerate command in both), `config/example/main.go`, `integration/main_test.go` (the README command it
     pins), `TODO_LIST.md` rows 49, 207 and 216, `AGENTS.md` lines 7, 23, 27, 50, 55, 99, 107, 148, the five
     scripts, the `.buildflow.yml` comment; `AGENTS.md` lines 7 and 55 also carry the train history and the
     re-measured directive counts (httpx sits at `go 1.27.4` since the 12-08 sweep: "eight modules 1.27.4").
   - Committed by the daemon at 03:40 with the onramp session's four-day-old edit: the belt of `preset/README.md`
     (`9ddc8bf0f`, unpushed).
   - Running: the build, vet and race sweep of all 16 modules on `go1.27.5` (3 of 16 PASS at 05:13; about 8 minutes
     per module at this load, so the end is near 07:00).
   - Open: lint on the new toolchain (the PATH binary is `2.15.0 built with go1.27.4`; whether it accepts a
     `go1.27.5` target is unproven), `check-templ-fresh.sh` on `go1.27.5`, the integration README test, the local
     govulncheck proof on all 15 module dirs, the govulncheck record in `AGENTS.md` line 47, the CHANGELOG and TODO
     rows, the push and the CI read-back.
2. **CHANGELOG `[Unreleased]` entries for the 2026-12-08 dependency sweep:** the per-module deltas against each
   newest tag are computed (11 released modules; root has no `[Unreleased]` section at all); no entry written.
   Preset's entry belongs to the onramp session, which is editing `preset/CHANGELOG.md`.
3. **Close-out of the 21:18 report:** a judge session is striking its 50 section-f items (5 struck at 05:13); this
   session wrote none and stays off the file.

## c) Not started

1. From the 12-10 list of this session: the API-diff check of release ritual step 1 as a repo script; a
   `scripts/purge-module-cache.sh` for the stale-cache repair; a release close-out checklist file; a metrics
   byte-identity assertion for `AggregatesOnly: false`; appshell benchmarks (frame, region, `Shell.Nav`); the mount
   composition (cqrs-htmx) E2E in integration.
2. `golang.org/x/net` `v0.62.0` → `v0.64.0` or newer in the eight modules that resolve it: the open dependabot
   PRs 127 to 131 are mergeable and are the owner's lane (the onramp report says so); this session did not touch a
   go.mod.
3. The AGENTS.md govulncheck record (line 47) and the TODO row of the train, both waiting on the proof.

## d) Totally fucked up

1. **Three red nights on a security gate.** The nightly `govulncheck` failed on 15 of 15 module jobs on 12-12,
   12-13 and 12-14 while every session of this repository was paused; nothing in the push CI showed it, because the
   push runs were green. The red is real (callable stdlib vulnerabilities) and the fix existed ten days earlier.
2. **One instruction, eight calendar days, three interruptions.** The stretch of 12-10 ended with a fact table and
   no durable note; `preset/README.md` sat uncommitted for four days until the daemon took it at 03:40 today; two
   local commits are unpushed right now.
3. **A half-documented train in a shared working tree.** If the daemon commits it and a sync pushes it before the
   lint, templ-fresh and govulncheck proofs, origin carries a consistent but under-documented train (no CHANGELOG
   line, no TODO row, no AGENTS record). The belts and the CI pin agree, so the exposure is documentation lag, not
   a break; the proof is still owed.
4. **The four dispatches of 12-08** died on the provider (three "context deadline exceeded" after writing, then
   "Usage limit reached for 5 hour"); the work was finished by hand over two days.
5. **Known defect, unfixed:** the claim timestamp of `TODO_LIST.md` row 57 says 22:50, the edit landed 23:12.

## e) What we should improve

1. **A resume probe that cannot skip a red.** After any pause: `date`, `git fetch`, ahead/behind, tags, the last
   ten runs of every workflow with the failed jobs of each non-green run opened by name. Reading a scheduled
   failure as "the designed pair" is how three nights were lost.
2. **One source for the toolchain belt.** 81 mentions in 31 files are 81 edits per train. `APPKIT_TOOLCHAIN_PATCH`
   already feeds the scripts; a guard that fails on any `go1.27.x` belt that differs from it (a grep, both
   directions, pre-commit and CI) would make the train a one-line change plus the guard's list.
3. **A loud nightly.** A failing scheduled scan should open or update an issue, or post a job summary that a
   session's probe prints; a red that lives only in the Actions list was invisible for three days.
4. **Floor trains belong in the session that finds them.** The recipe exists (TODO row 64); with `check-latest:
   true` CI now tracks the newest patch on its own, so the nightly is no longer the alarm for a lagging local belt,
   and a new patch needs a belt train without a red to announce it (the belt guard of item 2 is that alarm).
5. **Subagent edits are done when their verification ran,** not when the file changed: the brief of a dispatch
   names the verification command, and the manager runs it before anything else touches that file.
6. **A stretch that stops mid-train leaves a claim** on the shared ledger (`TODO_LIST.md`), so the next session
   reads the state from the file, not from a transcript.

## f) Up to 50 things to do next

1. ~~Wait for the `go1.27.5` sweep (log above) and read every module's verdict; fix whatever is red.~~ done — the go1.27.5 sweep finished green: verify-all --skip-lint ran all 16 modules plus templ-fresh PASS and exit 0 on 2026-12-15 04:50-06:55 CET — 2026-12-16_04-11_manager-second-report-floor-train-on-origin-ci-green-on-go1275-govulncheck-14-of-16-then-x-net-swept-train-undocumented-tip-red-pin-drift-art-dupl-status-and-next-28.md:68
2. ~~Lint on `go1.27.5` (one module first, then the fleet loop): if `2.15.0 built with go1.27.4` refuses the target,~~ done — lint proved green on go1.27.5 without needing the rebuild: the fleet-lint CI job built the pinned v2.15.0 on the new toolchain and passed 16 of 16 — 2026-12-16_04-11_manager-second-report-floor-train-on-origin-ci-green-on-go1275-govulncheck-14-of-16-then-x-net-swept-train-undocumented-tip-red-pin-drift-art-dupl-status-and-next-28.md:73
   ~~build the pin with `GOLANGCI_LINT_BIN` on `go1.27.5`.~~
3. ~~`./scripts/check-templ-fresh.sh` on `go1.27.5`: the generator's output must not change with the toolchain patch.~~ done — check-templ-fresh.sh ran on go1.27.5 inside the same sweep and passed, so the generator output did not change with the toolchain patch — 2026-12-16_04-11_manager-second-report-floor-train-on-origin-ci-green-on-go1275-govulncheck-14-of-16-then-x-net-swept-train-undocumented-tip-red-pin-drift-art-dupl-status-and-next-28.md:69
4. ~~The integration README test (`integration/main_test.go` pins the belt of the README command): run it hermetically.~~ done — The integration suite (guarded by main_test.go's hermetic contract) ran hermetically green: full suite 7.8s at the cqrs-htmx v4.20.0 re-pin and -race through published preset/v0.2.0 — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:3
5. ~~Local govulncheck on `go1.27.5` over the 15 module dirs: expect zero "Your code is affected" lines; record the~~ not-do — the govulncheck record still claims the 2026-11-13 train; the 1.27.5 clearance is on record only in AGENTS.md:7 and the 12-16 report, and no TODO row owns the rewrite — declined on record 2026-12-23 (AGENTS.md:47)
   ~~run in `AGENTS.md` line 47 (the sentence is drafted, it waits for the proof).~~
6. ~~Push master (two daemon commits plus the train) once the hooks pass; read CI back on the pushed sha: the matrix~~ done — the train was pushed to origin by a sync at 06:35 CET on 2026-12-15 and the pushed tip read back green on go1.27.5 (run 49472223546: 48 success, only the designed ci-preflight red) — 2026-12-16_04-11_manager-second-report-floor-train-on-origin-ci-green-on-go1275-govulncheck-14-of-16-then-x-net-swept-train-undocumented-tip-red-pin-drift-art-dupl-status-and-next-28.md:67
   ~~on `go1.27.5` ("Attempting to download 1.27.5" or the toolcache line of every job) and a dispatched~~
   ~~`govulncheck` run green on 15 of 15.~~
7. ~~`CHANGELOG.md` (root): open `## [Unreleased]` with the toolchain belt, the dependency sweep (`httputil v1.9.1`,~~ superseded — the root Unreleased section exists again carrying the 2026-12-16 Shutdown race fix while the belt record went to the AGENTS.md:7 train history, and the sweep bullets live in the satellite CHANGELOGs per the split-brain note (CHANGELOG.md:3)
   ~~`httputil/endpoints v0.2.0`), the example route listing and `skill_refs_test.go`.~~
8. ~~Satellite CHANGELOG `[Unreleased]` sweep entries: cqrs (go-flightrecorder `v0.2.2`, the package split of 12-04),~~ not-do — only otel, security and systemd carry Unreleased sweep bullets; the modules the ask named with deltas carry none and no TODO row owns the remainder — declined on record 2026-12-23 (otel/CHANGELOG.md:3)
   ~~errorpages, flightrecorder, flightrecorderhealth, health (go-health `v0.11.0`, dashboard `v0.15.0`), httpx~~
   ~~(`go 1.27.4`, errorpages `v0.1.4`), otel, security, systemd (new bullets under the existing sections).~~
9. ~~The preset sweep entry goes to its owner: one ask sentence on the onramp row of `TODO_LIST.md` (a-h/templ~~ done — the owner's session documented the sweep itself: preset v0.2.0 shipped 2026-12-19 with a dependency-sweep bullet covering core v0.14.0, errorpages v0.1.4, health v0.4.0, otel v0.4.1, realtime v0.2.1, security v0.3.1 and systemd v0.2.1 — preset/CHANGELOG.md:118
   ~~`v0.3.1118`, go-health `v0.11.0`, httputil `v1.9.1`, `httputil/endpoints v0.2.0`, the dashboard and datastar~~
   ~~indirects).~~
10. ~~The TODO row of the floor train: a claim now, a struck done-row with the evidence after the CI read-back;~~ superseded — the train's permanent record landed as the AGENTS.md toolchain train-history line (1.27.5 floor 2026-12-15, with the six GO IDs) instead of a TODO_LIST row (AGENTS.md:55)
    ~~docs-gates pre-flight before it lands.~~
11. ~~Merge the dependabot PRs 127 to 131 (owner): they carry the `x/net` `v0.64.0`+ bump that removes the~~ done — the x/net exposure is gone repo-wide: the five modules that resolved x/net now pin the fixed v0.64.0 and the other five go.mods no longer resolve it at all, clearing the GO-2026-7051 finding — otel/go.mod:59
    ~~informational GO-2026-7051 finding; this train touches no go.mod, so nothing conflicts.~~
12. ~~`scripts/check-toolchain-belts.sh`: one belt source, a guard in pre-commit and CI (section e, item 2).~~ routed to TODO_LIST "Toolchain belt, four legs" (TODO_LIST.md:155; judged 2026-12-22)
13. ~~A loud nightly: an issue or summary step on a failing scheduled scan (section e, item 3).~~ not-do — the nightly still has only checkout, setup-go, install and scan steps, no issue creation or job summary, and no TODO row owns the loudness ask — declined on record 2026-12-23 (.github/workflows/govulncheck.yml:66)
14. ~~Fix the claim timestamp of `TODO_LIST.md` row 57 (23:12, not 22:50) at its next edit.~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-22)
15. ~~The API-diff check of release ritual step 1 as `scripts/check-api-diff.sh`.~~ routed to TODO_LIST "Release ritual step 1: file the `go doc -all` diff" (TODO_LIST.md:55; judged 2026-12-22)
16. ~~`scripts/purge-module-cache.sh` for the stale-cache repair of the re-tag gotcha.~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-22)
17. ~~A release close-out checklist file under `docs/recipes/`.~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-22)
18. ~~A metrics byte-identity assertion for `AggregatesOnly: false`.~~ routed to TODO_LIST "Metrics: a byte-identity assertion for `AggregatesOnly: fals" (TODO_LIST.md:175; judged 2026-12-22)
19. ~~appshell benchmarks (frame, region, `Shell.Nav`) under `scripts/quiet-run.sh`, recorded in AGENTS.md.~~ not-do — no Benchmark functions exist anywhere under appshell/ and no TODO row owns the frame/region/Shell.Nav benchmark ask — declined on record 2026-12-23 (appshell/README.md:1)
20. ~~The mount composition (cqrs-htmx) E2E in integration.~~ routed to TODO_LIST "integration: a cqrs-htmx mount-composition E2E" (TODO_LIST.md:183; judged 2026-12-22)
21. ~~The fleet: every repository pinned at `go1.27.4` belts carries the same six findings; one floor train per repo~~ not-do — only the template-first leg is on record; the per-repo belt trains across the rest of the fleet are foreign checkouts with no in-repo evidence — declined on record 2026-12-23 (docs/status/archived/2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:16)
    ~~(the template first: `go-service-template` stamp and belts).~~
22. ~~`go-service-template`: bump its stamp for appshell `v0.1.1` and core `v0.14.0` while there.~~ done — the go-service-template stamp was bumped past the asked appshell v0.1.1 and core v0.14.0 pins to preset v0.2.0, their go.mod moved onto the new tag, build and tests green — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:16
23. ~~Re-verify the `preset` UI leg against `go1.27.5` once the onramp session resumes (its tests ran on 1.27.4).~~ done — the preset UI leg was re-verified on the go1.27.5 belts: the release-train gate battery and the -race integration suite, including the new preset UI E2E through the published tag, ran green at the preset v0.2.0 train — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:8
24. ~~After the judge session finishes the 21:18 report: archive it per the ritual (banner, manifest row, index).~~ done — the 21-18 report is archived with its live-remainder banner and its manifest row in the status index — docs/status/README.md:298
25. ~~`docs-gates freshness . --audit-all` once the judge session's strikes are committed.~~ done — the audit ran after the judge strikes committed: docs-gates on 2026-12-15 07:28 recorded freshness PASS with annotate CLEAN and routing PASS — 2026-12-15_07-48_full-status-judge-session-147-strikes-harvest-batch-landed-562-citations-repaired-self-review-and-next-34.md:17
26. ~~The stale-cache gotcha in AGENTS.md: add the local re-cut variant (one sentence, next AGENTS edit).~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-22)
27. ~~The decision record for the format pass (report 21:18 item 16): the CI step and `check-templ-fresh.sh` are the~~ done — the CI-net decision was taken and recorded: templ-fresh in CI runs templ fmt -fail before regenerating with check-templ-fresh.sh as the local format leg — 2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:260
    ~~accepted net.~~
28. ~~Re-run the appshell golden tests on `go1.27.5` only if the templ-fresh check of item 3 moves anything.~~ moot — the condition never fired: the sweep's templ-fresh leg passed on go1.27.5 (16 PASS, templ-fresh PASS, exit 0), so nothing moved and no golden re-run was owed
29. ~~Record in `docs/agents/module-details.md` that httpx sits at `go 1.27.4` (if that file carries the count).~~ moot — docs/agents/module-details.md carries no per-module go-directive count (its only floor prose is errorpages history), so the conditional recording ask has no anchor
30. ~~Check the two lint pins of `ci.yml` (`go install ...golangci-lint@v2.15.0`) on the new runner toolchain: the~~ done — the check ran: the fleet-lint job built the pinned v2.15.0 on go1.27.5 and passed 16 of 16, and both pins still agree at v2.15.0 — .github/workflows/ci.yml:404
    ~~job built with 1.27.5, the local binary with 1.27.4; align `scripts/lib/golangci.sh` if item 2 says so.~~

## g) Questions I cannot answer myself

1. **May this session push master?** After the proofs of items 1 to 5 the tree holds two daemon commits and the
   train, and the daemon does not push. My default without an answer: I do not push and the train waits.
2. **Does the floor train raise the `go` directives too?** The 2026-11-13 train set all go.mods and go.work to
   `1.27.4`; the policy of 2026-11-23 made directives tidy-stable minimums, so this train moves belts and CI only
   and leaves every go.mod and go.work at their current lines. Say if you want the literal `1.27.5` floor.
3. **Who owns the fleet?** The same six findings stand in every repository built on `go1.27.4`; with
   `check-latest: true` being a one-line change per workflow, do you want one session to sweep the fleet's CI files
   (and belts) now, or repo by repo?

## How to verify

```bash
cd /home/lars/projects/go-appkit
date                                          # 2026-12-15 05:13 CET at report time
git status --short | wc -l                    # 43 at report time; a judge session keeps adding report strikes
git rev-list --left-right --count origin/master...HEAD   # 0 2 (two daemon commits unpushed)
git grep -n 'go1\.27\.4' -- . ':!docs/status' ':!docs/planning' ':!docs/review' ':!docs/research'
# nine lines, all history: .buildflow.yml 53, govulncheck.yml 16, AGENTS.md 47 and 104, CHANGELOG.md 66,
# appshell/CHANGELOG.md 27, TODO_LIST.md 64, 88, 130
grep -c 'check-latest: true' .github/workflows/ci.yml .github/workflows/govulncheck.yml   # 11 and 2 (10 and 1 steps, plus one comment each)
grep -n APPKIT_TOOLCHAIN_PATCH scripts/lib/toolchain.sh                                  # 1.27.5
actionlint .github/workflows/ci.yml .github/workflows/govulncheck.yml                     # exit 0
./scripts/check-go-directives.sh                                                          # exit 0
tail -n 40 ~/.cache/go-appkit/manager-2026-12-08/s65-verify-all-1275.log                   # the sweep, in flight
gh run view 49206148815 --repo LarsArtmann/go-appkit --json jobs --jq '.jobs[] | .conclusion' | sort | uniq -c
# 15 failure: the nightly of 12-14, every job "affected by N vulnerabilities from the Go standard library"
./scripts/install-hooks.sh --self-test              # 12 legs OK, last run 12-10 06:12
./scripts/module-inventory.sh --check              # OK
./scripts/check-claims-before-push.sh --self-test   # all legs behave
./scripts/check-templ-fresh.sh --self-test         # three legs OK
md-go-validator .                                  # 172 valid, 12 skipped, 0 errors
```

Evidence: `~/.cache/go-appkit/manager-2026-12-08/` (logs `s34` to `s68`, the nightly logs `s61-vuln-*.log`, the
finding table `s62-vuln-by-job.tsv`, the belt lists `s60-belts.txt`, `s63-belts-before.txt`, the scratch modules of
the recipe proof under `readme-snippets/`); the 12-07 logs under `~/.cache/go-appkit/appshell-train-2026-12-07/`.
