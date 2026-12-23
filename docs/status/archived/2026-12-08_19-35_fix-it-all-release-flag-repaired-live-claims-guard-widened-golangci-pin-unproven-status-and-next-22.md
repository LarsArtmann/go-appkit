> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# "Fix it all" on a green tree: the release flag repaired live, the claims guard widened, the pin audit half proven — status and next 22

- **Date:** 2026-12-08 19:35 CET (session 14:25 to 19:35 CET)
- **Session:** one agent, prompt "fix it all", no further instruction until the report request
- **Scope:** what was broken in this repository at session start, read as: the open, unowned items of the newest status report (`2026-12-08_11-48`, section f) that need no owner decision, no push and no tag
- **Tree at report time:** `master` even with origin at `e0166c836`; five changed or new files, none committed by this session (the daemon commits):

| File                                  | Change                                                                    | Verified                             |
| ------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------ |
| `scripts/tag-module.sh`               | `--tidy-integration` repaired (reordered, rewired, commits)               | live, in a private clone             |
| `scripts/check-claims-before-push.sh` | judges the agent notes' "Latest per module" sentence too; self-test leg 3 | self-test 3/3, live run green        |
| `scripts/lib/golangci.sh`             | new: the pinned golangci-lint for every script                            | NOT proven (timed out, section d 1)  |
| `scripts/check-golangci-configs.sh`   | runs the pin through that lib                                             | PATH mode green, pin mode NOT proven |
| `scripts/verify-all.sh`               | same, lint loop                                                           | lint of the script only              |

## Self-review in three answers

1. **What did I forget?** The CI reading first: I opened the session calling CI "red" before I had read its jobs; the only red job is the designed `ci-preflight`. I said so in the next line, but the first sentence was wrong. I also left the repository carrying an unproven change (the pinned golangci-lint path) when the report request arrived; it is named below, not hidden.
2. **What could I have done better?** The golangci-lint pin should have been probed with ONE `go run` call under a timer before two scripts were rewired to it; a 15 minute timeout under load 116 was foreseeable from the `uptime` I read in the first command. And my first multiedit into `tag-module.sh` was malformed (a truncated JSON argument landed in the file); `bash -n` caught it in the same step, but the edit should have been one whole-block replacement.
3. **What can still be improved?** The pinned linter needs a build-once strategy (section e 1). The `--tidy-integration` commit is made by the script and depends on wired hooks (section e 3). The hot-token list, the templ three-place rule and this session's script facts are not in the agent notes yet (section f).

## Scope

In, as read from the prompt and the newest report: everything red or half done that one session can fix, prove and leave in the tree without pushing, tagging, merging a dependabot pull request or deciding for the owner.

Out: pushes, tags, GitHub Releases, the dependabot pull requests (`#120`, `#126`, `#122`), the preset leg, the browser-history migration, the automation repository (the daemon's stall), the failed user unit `go-cqrs-nightly-bench.service`. Each of those is the owner's act or another repository's.

## 0. What actually happened

1. Read the tree: clean, `master` even with origin, load 116 on 32 cores.
2. Read CI: the newest run `48068519299` is green on every job except `ci-preflight` (designed red), `structure-linter` skipped by design. **CI is not broken.** The older failures are the same one job.
3. Read the newest status report (section b partial, c not started, f next 24) and took its unowned items.
4. Item f 5 (`--tidy-integration`): read the script, found three defects, not two (section a 1). Probed the repair in a private clone under `~/.cache/go-appkit/fix-ci-2026-12-08/clone`, with a throwaway tag `health/v0.9.9` that never left the clone and is deleted.
5. Item f 8 (claims guard): widened it, wrote a born-red leg, which then caught a dead leg in my own first version (section d 2).
6. Item f 9 (PATH audit): found two scripts that take golangci-lint from `PATH`; wrote the pin library and rewired both; the PATH-mode run is green, the pin-mode run timed out at 15 minutes (section d 1).
7. Item f 16 (scratch cleanup): done.
8. Items f 23 and f 24 (`/endpoints` E2E, example-smoke against `Endpoints`): read the surfaces, wrote nothing.
9. The report request arrived; the session stopped here.

## a) FULLY DONE

1. **`--tidy-integration` in `scripts/tag-module.sh` is repaired and proven live.** The header of the old version called the flag broken for two reasons; the reading found a third: it ran `go mod tidy` without `go get`, so it could not have bumped the pin at all. The new order: refuse a dirty tree, create the tags, THEN bump integration against the tags that now exist locally (`go get <module>@<version>` plus `go mod tidy`, hermetic), re-pin the fixture row in `integration/pin_drift_test.go` and `gofmt` it, and make ONE commit (`chore(deps): pin integration to <tags>`); the tags stay on the commit before, which is right because integration is never part of a module's tag. The insteadOf rewrite travels as `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_0`/`GIT_CONFIG_VALUE_0` environment for the two go commands only: nothing is written to any git config, and it reaches the git the module cache runs, which the old `git config --local` rewrite did not. A tag whose module has no fixture row stops the script with a named instruction instead of tagging on. Proof (private clone, `--no-push`, log `probe2.log`): tag created, `go.mod` health v0.4.0 to v0.9.9, `go.sum` two hashes, fixture row moved, commit `8574c6b83` with exactly three files, tag still on the prior commit, no `url.*appkit` config left, then the gate stopped at `check-pin-drift.sh` with "AGENTS claims v0.4.0 but the newest tag is health/v0.9.9", which is the correct verdict for a probe tag. `bash -n` and `shellcheck -x` clean.
2. **The probe left nothing behind.** `health/v0.9.9` is deleted from the clone; the module cache entries `v0.9.9.{info,lock,mod,zip,ziphash}` under `/mnt/buildcache/go-mod/cache/download/github.com/larsartmann/go-appkit/health/@v/` are trashed (count 0 afterwards); `git ls-remote --tags origin` shows none; the real checkout never had the tag.
3. **`scripts/check-claims-before-push.sh` judges two surfaces.** The "Latest per module:" sentence of the pushed commit's `AGENTS.md` is turned into `Shipped through <name> **vX.Y.Z**` lines and judged with the FEATURES claims through the same guard, allowlist and offline rule unchanged. Live run on `HEAD`: 25 claims green (11 from FEATURES, 14 from the agent notes). Self-test legs: 1 green, 2 born-red on FEATURES, 3 NEW born-red on the agent notes alone (one version set to v0.0.0, FEATURES untouched). `shellcheck -x` clean. The pre-push hook's message still says "a FEATURES claim" (cosmetic, section f).
4. **PATH audit, the reading half (item f 9).** Every `scripts/*.sh`, `scripts/lib/*.sh` and `.githooks/*` searched for `cqrs-lint`, `go-structure-linter`, `govulncheck`, `golangci-lint`, `art-dupl`:
   - `art-dupl`: `check-art-dupl.sh` already runs its pin (`go run …@v0.9.1-0.20261017225421-93432fd910fb`), fixed by the previous session.
   - `golangci-lint`: two PATH sites, `check-golangci-configs.sh` and `verify-all.sh` (lint loop). CI pins v2.15.0. Rewired, see b 1.
   - `go-structure-linter`: `check-structure-linter.sh` runs the PATH binary; CI installs `@latest`, so there is NO pin to diverge from. A version guard would have to pin CI first. Recorded, not changed.
   - `cqrs-lint`, `govulncheck`: no guard script runs them (CI jobs only: `cqrs-lint` v4.21.0, `govulncheck` v1.9.0). Local binaries: `cqrs-lint version dev` (a nix build, not the CI version), `govulncheck` reports only its Go version. Nothing to fix in a guard; a local `cqrs-lint` run is not the CI verdict.
   - `check-golangci-configs.sh` with `GOLANGCI_LINT=1` (PATH binary, v2.15.0 on this machine): green, `path_exit=0`.
5. **Scratch cleanup (item f 16).** `fmtprobe2/`, `waitprobe/`, `artdupl-pin/` under `~/.cache/go-appkit/appshell-release-2026-12-06/` trashed; `logs/` kept.
6. **Evidence is off `/tmp`** per the agent notes: every log of this session is under `~/.cache/go-appkit/fix-ci-2026-12-08/` (`probe1.log`, `probe2.log`, `golangci-path.log`, `golangci-pin.log`, `clone/`).

## b) PARTIALLY DONE

1. **The golangci-lint pin (`scripts/lib/golangci.sh`, two rewired scripts).** `GOLANGCI_LINT_VERSION` defaults to `2.15.0`; `golangci_lint` is a `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` array; `GOLANGCI_LINT=1` selects the PATH binary for a local comparison. `shellcheck -x` clean on both scripts; the PATH mode of the config guard is green. **The pin mode has no green run**: `go run` builds golangci-lint from source, and under load 116 the run hit my 900 second timeout (`pin_exit=124`, zero lines of output). The design is right (same version as CI, no PATH trust); the cost is not yet acceptable or measured. Until section f 1 is done, the pre-tag gate and `verify-all.sh` are slower by one build, or red on a timeout, on a loaded box. Effort: S. Not blocked.
2. **Items f 23 and f 24** (`GET /endpoints` E2E in integration; example-smoke against the `Endpoints` config): surfaces read (`endpoints.go` config and doc, `example/main.go`, the `server_timing_e2e_test.go` pattern with `testkit.Serve`), no code written. Effort: S each.

## c) NOT STARTED

1. Agent notes updates owed by this session: the `--tidy-integration` repair (the release ritual step 6 text and the "Known limitation" it no longer has), the claims guard's second surface, the pin library and its build cost, the hot-token list (item f 17), the templ three-place rule (item f 19).
2. The pre-push hook message (`.githooks/pre-push` line 87) and the AGENTS gotcha sentence "every `Shipped through` claim of the PUSHED commit's `FEATURES.md`" still describe one surface.
3. The other session's 10 unharvested section f items of the 21:18 report (item f 10).
4. `docs-gates`: BuildFlow reported `audit-all`, `cadence` and `freshness` red in your run at 14:22; I ran no docs-gates command this session and do not know how much of that red this report adds to. This report's own section f items are unharvested by design.
5. The owner decisions, unchanged: GitHub Releases policy, preset leg timing, `ci-preflight`, the dependabot pull requests.

## d) TOTALLY FUCKED UP

1. **Two scripts now depend on a pin path that has never completed.** Severity: medium while unproven. `check-golangci-configs.sh` is wired into the pre-tag gate and CI (`golangci-config-verify`); if `go run` of golangci-lint is this slow in CI too, the next tag gate and the CI job go red on a timeout with nothing wrong in the tree. CI installs v2.15.0 with `go install` first, so the module cache there has the sources, but the build still has to happen. Mitigation available in one line (`GOLANGCI_LINT=1`); the right fix is section f 1. Root cause: I rewired before I had timed one build.
2. **The claims guard's first agent-notes leg read zero claims and the green run said "green".** Severity: low, caught by the new self-test leg 3 within one command. Root cause: `for pair in $(…)` word-split "core v0.14.0" on the space; the run mode also redirected the "claims read: 0" line away with `2>/dev/null` after the rewrite, so a silent zero is still possible if the sentence's format drifts in a way the regex skips (the missing-sentence case is a FAIL; a malformed pair is skipped). Section f 3.
3. **A malformed edit landed in `tag-module.sh`.** Severity: none in the end. A truncated tool argument was written into the file; `bash -n` failed in the same command and the block was rewritten. Lesson: one whole-block replacement per edit for a 40 line region.
4. **Two probe commands hit a destructive-command hook** (`git checkout -- integration` in the private clone) and I switched to `git stash`. Correct behaviour by the hook; noting it because the clone was mine and the files were probe output.
5. **The session's first sentence said CI was red.** Severity: none, corrected one message later. The reading of "fix it all" as "the newest report's unowned items" is my interpretation; if you meant the BuildFlow findings you pasted, section f 14 names which of them are real work and which are policy noise.

## e) WHAT WE SHOULD IMPROVE

1. **A pinned tool is built once, then reused.** `go run pkg@version` rebuilds nothing after the first build, but the first build of golangci-lint under load is minutes. Options: (a) build to a cache path with `go build -o ~/.cache/go-appkit/bin/golangci-lint-v2.15.0` when absent or stale, then run that; (b) keep `go run` and accept the first cost; (c) a version check of the PATH binary against the pin with a FAIL and the install hint. (a) is the best: exact version, no PATH trust, fast after once. Impact: the next tag gate. Fix: section f 1.
2. **A guard's self-test needs a leg per surface it claims to judge.** The agent-notes leg would have been silently empty without leg 3. Impact: one dead leg, caught. Rule for the agent notes.
3. **`--tidy-integration` commits, so it inherits the hooks question.** With hooks inert (the state of this checkout before 2026-12-04, and any fresh clone), the script's commit runs no guard. The script says so in its header; the pre-tag gate still runs right after, so nothing reaches origin ungated. Acceptable; record it.
4. **"Fix it all" needs a referent.** I chose the newest report's items. A prompt that names the report or the list saves one interpretation step.
5. **The BuildFlow output you pasted is mostly not fixable in this repository:** `erraudit` wants `error` signatures to disappear from public APIs (`Shutdown`, `run`) and `errors.Join`/`fmt.Errorf %w` replaced, which is a contract change for released modules; `go-auto-upgrade` wants `lo` imports in modules that do not require `lo` (the boundary is hand-curated by the agent notes); `branching-flow` struct-field counts on released config structs; `library-policy` wants `charm.land/log/v2` and `encoding/json/v2` (the latter is default-on already per the agent notes); `module-inventory` on `/integration` is a recorded deliberate non-fix. The three real signals in it: `docs-gates` red (three gates), `art-dupl` 133 info findings against a baselined gate that is green (different tool settings), and the 301/368 count.

## f) UP TO 50 THINGS TO GET DONE NEXT

Ranked. 1 to 3 close what this session opened; nothing here needs a push, a tag or a merge.

~~1. Give `scripts/lib/golangci.sh` a build-once binary (option a of e 1): `go build` to `~/.cache/go-appkit/bin/` keyed by version, run that; time the first build and the second run under `uptime`, record both in the lib's header. Then run `./scripts/check-golangci-configs.sh` in pin mode to a green exit. Critical, S, Quality.~~ done 2026-12-09 — scripts/lib/golangci.sh resolves GOLANGCI_LINT_BIN, then a PATH binary whose --version names the pin, else one go install build per version under ~/.cache/go-appkit/bin (built in 3m17s at load ~230, instant after, cached re-run and the failing build both proven); all 16 configs verify in pin mode and with the built binary.
~~2. Run `./scripts/verify-all.sh --skip-tests` once in pin mode (lint loop over all modules) and read the exit; it is the second rewired site and has no run at all. Critical, M, Quality.~~ done 2026-12-09 — one run at load ~230 came back with three lint exits (root 1, otel and preset 4) whose logs under /tmp were gone before they were read; all three lint clean in under a minute at load ~125 with a 30m timeout; verify-all.sh now lints with a 30m timeout and writes its logs under ~/.cache/go-appkit/verify-all.
~~3. Make a skipped pair in the claims guard loud: in `agents_claims`, a pair that does not match the shape FAILs instead of being skipped, and a count of zero FAILs when the sentence exists. Re-run the self-test. High, S, Quality.~~ done 2026-12-09 — a pair of another shape, a pre-release version and a sentence without a version all FAIL; self-test legs 1 to 4 green, live run on HEAD 26 claims green.
~~4. Update the agent notes with this session's facts: the `--tidy-integration` repair (release ritual step 6 and the script's header no longer carry the limitation), the claims guard's second surface, the pin library, the "one self-test leg per surface" rule (e 2), the golangci pin cost. Keep the 220 line cap. High, S, Documentation.~~ done 2026-12-09 — AGENTS.md carries the pin library's resolution order, the claims guard's hard fails and the self-test rule; the release ritual step 6 text carries the repaired flag.
~~5. Reword the pre-push hook's line 87 and the AGENTS claims-gotcha sentence to "a version claim of FEATURES.md or the agent notes". Low, S, Documentation.~~ done 2026-12-09 — .githooks/pre-push and AGENTS.md name both surfaces.
~~6. Write `integration/endpoints_e2e_test.go` (item f 23 of the previous report): a core `Service` with `Endpoints` Basic Auth through `testkit.Serve`; assert 401 without credentials, 200 JSON with them listing the consumer route registered through `svc.HandleFunc` and the framework routes, an HTML table for a browser `Accept`, a route mounted on `svc.Mux` directly being served but absent, and `AllowUnauthenticated` without a config being a construction Rejection. Pattern: `server_timing_e2e_test.go`. Medium, S, Feature.~~ done 2026-12-09 — integration/endpoints_e2e_test.go, five tests, hermetic -race run green.
~~7. Extend `scripts/example-smoke.sh` to probe `GET /endpoints` once the example sets `Endpoints` (item f 24): either a second example binary or an env switch in `example/main.go`. Medium, S, Feature.~~ done 2026-12-09 — example/main.go sets Endpoints with Basic Auth, scripts/example-smoke.sh probes 401 without and 200 with credentials, the full eight-example run is green.
~~8. Hot-token list for TODO drafts (item f 17): one `docs-gates freshness . --margins` run, written into the agent notes' docs-gates gotcha. Low, S, Documentation.~~ done 2026-12-09 — the culprit token list is in the AGENTS.md docs-gates gotcha.
~~9. Templ three-place rule in the agent notes (item f 19): a templ version bump moves the module `go.mod`, the CI job's named version and a regeneration together. Low, S, Documentation.~~ done 2026-12-09 — the three-place rule is in the AGENTS.md appshell bullet.
10. ~~Harvest this report's section f into `TODO_LIST.md` rows with `--pre-flight` first (the agent notes' docs-gates gotcha); at least items 1 to 3 and 6 to 7. Medium, S, Documentation.~~ done — the harvest ran with a pre-flight: the remaining asks of this report's section f are one open TODO row (2026-12-09_20-31_fix-it-all-continued-linter-pin-proven-claims-hardened-route-listing-under-e2e-and-smoke-structure-linter-pin-unproven-status-and-next-27.md:40)
11. ~~Run `docs-gates freshness . --audit-all` and compare with the BuildFlow result you pasted (three red gates); decide which red is this report's and which is the 21:18 report's ten open items. Medium, M, Documentation.~~ done — the audit-all run was made and the red decided: the plain freshness gate is red on one report only, the other session's 18:55 one (2026-12-09_20-31_fix-it-all-continued-linter-pin-proven-claims-hardened-route-listing-under-e2e-and-smoke-structure-linter-pin-unproven-status-and-next-27.md:41)
12. ~~Re-run `./scripts/check-claims-before-push.sh --self-test` after any change to `AGENTS.md`'s "Latest per module" sentence; it is now a claim surface. Low, S, Habit.~~ routed to AGENTS "Commit hooks live in .githooks/ and run only when wired" (AGENTS.md:101; judged 2026-12-09)
13. ~~Pin CI's `go-structure-linter` install (ci.yml line 475 is `@latest`) so that `check-structure-linter.sh` has a version to be held to, then give the script the same lib treatment. Low, S, Quality.~~ routed to TODO_LIST "Guard tooling, remaining asks (routed 2026-12-09 from" (TODO_LIST.md:167; judged 2026-12-09)
14. ~~Give a verdict per BuildFlow tool for this repository, written once in `.buildflow.yml` or the agent notes: `erraudit` (public `error` returns are the modules' contract), `go-auto-upgrade` (the `lo` boundary is hand-curated), `branching-flow` (released config structs), `library-policy` (charm v2 and json v2 are decisions, not omissions). Without it every full run prints the same 284 findings and hides a new one. Medium, S, Process.~~ routed to TODO_LIST "BuildFlow: a verdict per tool for this repository" (TODO_LIST.md:171; judged 2026-12-22)
15. ~~The pre-tag gate's `check-golangci-configs.sh` leg under `go run`: confirm the CI job `golangci-config-verify` still passes after item 1 lands (its install step becomes redundant for the script but feeds the build cache). Low, S, Quality.~~ done — master was pushed on 2026-12-10 09:30 UTC as d17916217 and CI read back on that tip: 48 jobs success, one failure (ci-preflight, designed red), one skipped (structure-linter, needs the secret), golangci-config-verify among the green (2026-12-10_18-09_superb-ui-ux-onramp-fifth-report-branch-moved-onto-v1-29-0-nine-hours-lost-to-the-provider-limit-ci-green-on-the-pushed-tip-two-subagents-running.md:60)

````16. Trash the private clone `~/.cache/go-appkit/fix-ci-2026-12-08/clone` once items 1 and 2 no longer need it; keep the logs. Low, S, Cleanup.~~ done 2026-12-09 — the private clone is trashed, the logs stay.~~
17. ~~Next tag of any module: run it through `scripts/tag-module.sh --tidy-integration` and record the log (the previous report's item f 2, now with a repaired flag). High, S, Release; the tag is the owner's act.~~ routed to AGENTS "Release ordering when integration already pins" (AGENTS.md:153; judged 2026-12-09)
18. ~~Decide whether `--tidy-integration` should refuse when `./scripts/install-hooks.sh --check` exits 1 (its commit would run no pre-commit guard). Low, S, Decision.~~ routed to TODO_LIST "Guard tooling, remaining asks (routed 2026-12-09 from" (TODO_LIST.md:167; judged 2026-12-09)
19. ~~Add the self-test for `tag-module.sh`'s tag-to-module mapping (`module_path_and_version`: core, satellite, a malformed tag) as `--self-test`, so the mapping is proven without a clone. Medium, S, Quality.~~ routed to TODO_LIST "Guard tooling, remaining asks (routed 2026-12-09 from" (TODO_LIST.md:167; judged 2026-12-09)
20. ~~Owner decisions carried over unchanged: GitHub Releases policy, preset leg timing, `ci-preflight`, dependabot `#120`/`#126`/`#122`. Decision.~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-09)

```21. The other session's 10 open section f items of the 21:18 report (carried over). Medium, M, Documentation.~~ duplicate, verified against `docs-gates freshness . --audit-all` on 2026-12-09 — they are the 21:18 report's own items, nine of them still open there.~~
22. ~~Push master once the daemon has committed this session's five files and read CI back: expect every job green but `ci-preflight`. The push is the owner's act. High, S, Release.~~ done — master was pushed on 2026-12-10 09:30 UTC as d17916217 and CI read back on that tip: 48 jobs success, one failure (ci-preflight, designed red), one skipped (structure-linter, needs the secret) (2026-12-10_18-09_superb-ui-ux-onramp-fifth-report-branch-moved-onto-v1-29-0-nine-hours-lost-to-the-provider-limit-ci-green-on-the-pushed-tip-two-subagents-running.md:60)

## Follow-up 2026-12-09 (the same session, continued by instruction)

Verified against the tree and the logs under `~/.cache/go-appkit/fix-ci-2026-12-08/`. Section f items 1 to 10 and 16 are done above; 13, 18 and 19 are one open row in `TODO_LIST.md`; 15 waits for the next CI run; 17, 20 and 22 are the owner's acts; 11 is answered below; 12 is a habit, written into the agent notes; 21 stays with the other session; 14 is not done.

- **Section b 1 and d 1 are resolved:** the pin is proven three ways (PATH version check, build once, failing build). `go run pkg@version` is gone from the library.
- **Section c 4 (item 11):** `docs-gates freshness . --audit-all` on 2026-12-09 replays 175 reports with 80 unharvested open items; five of them are the two reports of 2026-12-08 (items 10, 13, 14, 23, 24 of the 11:48 report and item 21 of this one). Which of the three red BuildFlow gates they cause was not read from the gate source.
- **Two defects met on the way, both fixed in the tree:** `verify-all.sh` lost its failure logs under `/tmp` (now under the cache directory); `example-smoke.sh` ran `go run` per readiness poll (now one build per run).
- **Not done, with the reason:** the structure-linter pin (item 13). Its newest tag was listed but the scratch install was blocked by the session's command permission, so no tag is proven and nothing is pinned.

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **What did "fix it all" refer to?** I took the newest status report's unowned items. If you meant the BuildFlow findings you pasted (the `erraudit`, `go-auto-upgrade`, `branching-flow`, `library-policy` lines), say so: fixing those means changing released module contracts and the hand-curated `lo` boundary, which I did not do unasked. The BuildFlow log arrived after the session had started.
2. **May I push master myself when the tree and the gate are green?** Same question as the previous report's g 1, still unanswered; I did not push and did not commit (the daemon commits).
3. **For a pinned tool, build-once binary or PATH version check?** (e 1: option a or c.) Option a is exact and costs disk plus one build; option c is instant and trusts that an installed binary reports its version honestly. I would take a; it changes what every guard runs, so it is your call.

## How this report was produced

Written by the session it reports on, from its own commands and their logs under `~/.cache/go-appkit/fix-ci-2026-12-08/`. Every claim marked "live", "green" or "proven" names the command or log it rests on in section a. Items marked NOT proven are exactly that. No docs-gates command was run for this report; its section f items are unharvested.

```
```

```
```
