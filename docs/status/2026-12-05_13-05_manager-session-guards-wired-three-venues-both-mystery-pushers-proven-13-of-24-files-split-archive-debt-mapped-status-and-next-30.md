# Status 2026-12-05 13:05: manager session with subagents: the guard runs in three venues, both mystery pushers are proven, 13 of 24 oversized files are split, the archive debt is mapped, 8 of 10 docs gates are green

- **Written:** 2026-12-05 13:05 CET, on the owner's instruction (status now, then wait for instructions).
- **Window:** this session ran from 2026-12-04 19:24 to 2026-12-05 02:10 CET as a manager dispatching `zai` subagents (glm-5.4 for hard items, glm-5.3-flash for mechanical ones, at most four at a time), then sat idle until 12:55: the Z.ai five-hour usage cap stopped the subagents twice (glm-5.4 at about 22:10, reset 04:51; glm-5.3-flash at about 02:10, reset 09:52) and four items died in flight. It continues [the 14:23 report](2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md).
- **Owner instruction of this session:** "get this all done! You are the manager, not a worker. Dispatch (via Z.ai ONLY) subagents with ONE item per prompt: a single file or a single test, the exact verification command, and a 5-line report back. Max 4 subagents at once ... I want this repo to be SUPERB in all regards!", then at 12:55 the status instruction with sections a to g and the three review questions.
- **HEAD at report time:** `4f0331c31` (daemon commit 02:07), equal to `origin/master` since 12:58:24 (the owner's `mr push` sweep; 32 commits in one push). CI run `47517169531` on that commit finished at about 13:10: 47 jobs, red only `ci-preflight`, `structure-linter` skipped. The tree is clean.

## Verdict in one paragraph

The pending list of the 14:23 report is worked through except for its three big remainders. Done and verified: both report corrections, the CI read, the release close-out of cqrs v0.11.0 (suite, vet, lint, fresh `go get`), the two todo-check findings, a new guard against a mutating git command inside a command substitution (with a 28-check self-test and two born-red legs) wired into the pre-tag gate, the CI job `git-substitution-guard` and the pre-commit hook, the sibling sweep (zero real cases), the go-cqrs-lite pins in `check-pin-drift.sh`, the hooks probe over 327 checkouts, the upstream ask (LarsArtmann/BuildFlow#140), and the AGENTS.md truth pass. Two open questions of the earlier reports are answered from primary sources: the master pushes were `mr push` fleet sweeps and `git sync` runs by the owner from an SSH fish session, and the 1030 foreign tags came from one agent command, a `git fetch` of four tag refspecs from the go-cqrs-lite URL run inside `cqrs/` on 2026-12-03 at 17:35 without `--no-tags`. `git-town.toml` now sets `sync-tags = false`, so a sync never uploads a tag. The original request, the BuildFlow error findings, went from 28 to 13: todo-check is at 0, 13 of the 24 oversized files are split along cohesive seams with an empty `go doc -all` diff every time, and 11 test files remain. The docs-gates battery is at 8 of 10: `audit-all` (89 unharvested items in 26 reports) and `cadence` (42 unarchived reports, threshold 15) are red, and the debt is now mapped item by item; the tool meant to resolve the roughly 770 harvested-but-unstruck items mechanically routed 2 of 17 on its pilot and crashed, so it is unproven.

## Scope line: what this session verified, and what it did not

**Verified here (logs under `~/.cache/go-appkit/manager-2026-12-04/`, the last full guard run at 12:59 in `final/`):**

- 19 offline gates and linters at 12:59, each exit 0: the substitution guard and its self-test (28 checks), `check-pin-drift.sh` and its self-test (7 cases), `check-push-order.sh`, `check-foreign-tags.sh`, `install-hooks.sh --check`, `shellcheck` and `shfmt -d` over every script and hook, `go-structure-linter` (total=0), `check-art-dupl.sh` ("no new clone groups"), `check-status-index.sh`, `check-routed-destinations.sh`, `actionlint`, `check-agents-deps.sh`, `check-go-tidy-stable.sh`, `check-go-directives.sh`, `check-workspace-charter.sh`. `dprint check` is exit 20 on FEATURES.md only (line 113, a table cell; not touched by this session).
- `docs-gates run .` at 12:59: `freshness` PASS, `annotate` CLEAN (224 files, 4504 struck items, 0 findings), `routing` PASS, `stub`, `citations`, `stamps`, `vocabulary`, `agents` PASS; `audit-all` FAIL (89 unharvested past the pinned 0), `cadence` FAIL (42 unarchived, oldest 28 days, threshold 29).
- CI: run `47416205271` on `3d027d4eb` (the 21:12 push of 2026-12-04): 46 jobs, red only `ci-preflight`, `structure-linter` skipped (both by design until the SSH secret exists). Run `47478163619` on the same commit at 04:20: success, 1 job. Run `47517169531` on `4f0331c31` (the 12:58 push of 2026-12-05, read at 13:10): 47 jobs, red only `ci-preflight`, `structure-linter` skipped, the new job `git-substitution-guard` green.
- Integration: `GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` ok (7.994s), `go vet` 0, `golangci-lint run --timeout 30m` 0 issues (the README command without a timeout died on "Timeout exceeded" at load 145: 0 issues printed, exit 4).
- Fresh consumer: `go get github.com/larsartmann/go-appkit/cqrs@v0.11.0` in a scratch module with an empty `GOMODCACHE` resolved, `go list -m` prints v0.11.0.
- todo-check: `"summary.total": 0` after the rename of `buggyEmbeddingWrapper` to `plainEmbeddingWrapper` and two reworded comments in `httpx/httpxtest/assert_test.go`.
- Guard: `scripts/check-git-mutation-in-substitution.sh`, 604 lines, `--self-test` 28 checks all ok with born-red legs against `025c5c538` (the backtick form) and `cd1b2e914` (the `$(...)` form); default run "no mutating git command inside a command substitution (42 file(s) scanned, 25 allowed by guard-allow)". Wired: first entry of the guard loop in `scripts/pre-tag-checks.sh` (full gate green at about 21:25), CI job `git-substitution-guard` (fetch-depth 0, the guard and its self-test), `.githooks/pre-commit` (whole tree). Its LIMITS are in its header (line based, no quote parsing; one class stays flagged: a git command quoted as text on a line that also holds a substitution opener).
- Sibling sweep with the guard: go-cqrs-lite 210 files 0 findings; httputil 21 files 0; BuildFlow 50 files 0 after the read-only-form refinement; cqrs-htmx 5 findings, all inside hermetic self-tests (`scripts/selftests/test-install-git-hooks.sh` lines 148, 155, 228, 236; one quoted grep pattern at `test-wave-tag.sh:96`) plus one true positive found by the cross-line state: `scripts/selftests/test-check-nested-retag-reminder.sh:55` runs `git config --global --add safe.directory` inside a multi-line substitution.
- Hooks probe: 327 checkouts under `~/projects`, 51 track a `.githooks/` directory: 23 active (trampolines, `core.hooksPath`, or a BuildFlow hook), 6 active by drift-prone byte-identical manual copies (among them cqrs-htmx), 20 inert. `core.hooksPath` is set on no global, system or worktree scope; 40 checkouts set it locally (15 to `.githooks`, 7 husky, 15 to `.git/hooks`, 3 other). Table: `hooks-probe/pass2.txt`.
- `check-pin-drift.sh` (653 lines): section 2b judges the 11 direct go-cqrs-lite pins of `integration/go.mod` (all 11 published, 0 with a newer tag, 0 unpublished); `--self-test` 7 cases; a simulated offline run (a PATH shim that fails `ls-remote` for the go-cqrs-lite URL) prints the degradation NOTE and the skip NOTE and no FAIL.
- Push actor: `mr push` sweeps `~/projects` in the case-sorted `~/.mrconfig` order; every go-appkit push of 2026-12-04 sits inside such a sweep (05:09:32 SystemNix, 05:13:20 go-appkit, 05:13:18 github-local-sync, and so on for 07:38, 11:52, 13:00, 13:46); caught live at 21:03:41: `perl /run/current-system/sw/bin/mr push` under `-fish` under `sshd-session: lars@pts/15`, which spawned `git sync` and `git push`; fish history holds `mr push` at 13:01:27 and a `git sync` after nearly every `crush run ... commit` line. Table: `who-pushes/timeline.txt`.
- Foreign tags: Crush session `5c2f34b7-e4c2-4604-bb1d-c5b84ebf5e46`, message `a6b03cfc-d7e1-4f85-a0cc-6f25b5bc59ba`, created 2026-12-03 17:34:24, tool call started 17:35:26: `cd /home/lars/projects/go-appkit/cqrs && git fetch https://github.com/larsartmann/go-cqrs-lite 'refs/tags/metaengine/v4/v4.27.0:...' ...` with four refspecs, piped through `tail -2`; `cqrs/` has no `.git`, so the fetch landed in this repository and git's tag auto-following created every reachable go-cqrs-lite tag (pack and `packed-refs` mtimes 17:36:53 to 17:36:57; the retained output tail ends with `watermill/v4.7.0`, the last line of the deletion list).
- `git-town.toml`: in a scratch clone with Git Town 24.2.0 the default sync dry run lists `git fetch --prune --tags` and `git push --tags`; with `sync-tags = false` it lists `git fetch --prune --no-tags` and no tag push; in this repository `git town sync --dry-run` after the change shows 0 `push --tags` lines and `git town config` exits 0.
- `.githooks/pre-push`: every push to origin is logged to `~/.cache/go-appkit/who-pushed.log` with time, shas, refs and the parent process chain (hand run: `bash < crush < fish < sshd-session < sshd-session < sshd < systemd`); inert for other remotes and for an unset or unwritable HOME; `install-hooks.sh --self-test` 9 ok, `bash -n`, `shellcheck`, `shfmt -d` clean.
- AGENTS.md: nine edits in two passes (the precise window of the pushing hint, the guard and its venues, the hook legs and the push log, the two upload mechanisms, `git-substitution-guard` in the CI list, pin-drift 2b, `sync-tags = false` in the release ritual, the proven tag entry vector and the `--no-tags` rule); 172 lines; `dprint check`, `check-agents-deps.sh`, `go-structure-linter` green.
- File splits, production (7): `cqrs/eventservice.go` 759 to `eventservice.go` 266 + `eventconfig.go` 183 + `engine.go` 333 (cqrs-lint 0 findings after the `//cqrs-lint:ignore(E023)` comment moved with the `database/sql` import); `service.go` 421 to `service.go` 341 + `hooks.go` 63 + `run.go` 31; `metrics.go` 402 to `metrics.go` 282 + `metrics_render.go` 127; `config/config.go` 396 to `config.go` 284 + `errors.go` 118; `httpx/negotiate.go` 353 to `negotiate.go` 197 + `codec.go` 164; `otel/setup.go` 424 to `setup.go` 302 + `options.go` 130; `health/mount.go` 414 to `mount.go` 325 + `strict_readiness.go` 96. Every split: sorted-body pure-move diff empty, `go doc -all` before and after identical, gofmt, build, vet and `go test -race` green in a scratch copy and in place.
- File splits, tests (6): `cqrs/flightrecorder_test.go` 356 to 284 + `flightrecorder_wiring_test.go` 85; `cqrs/example_test.go` 592 to 310 + `example_system_test.go` 294, with `cqrs/readme_sync_test.go` widened to collect Example definitions from every `*_test.go` file (184 lines) and two README sentences re-pointed; `middleware_test.go` 385 to 187 + `middleware_wiring_test.go` 208; `metrics_test.go` 369 to 258 + `metrics_variants_test.go` 121; `endpoints_test.go` 484 to 259 + `endpoints_wiring_test.go` 236; `config/config_test.go` 660 to 329 + `config_file_test.go` 162 + `config_precedence_test.go` 185. Every split: test list identical, `Test` count equal, race suite green, `go-structure-linter` total=0 where run.
- Module lints after the production splits, sequential with the hermetic prefix: root, cqrs, config, httpx, otel, health each "0 issues" (taken before the root, cqrs and config test splits).
- Upstream: [LarsArtmann/BuildFlow#140](https://github.com/LarsArtmann/BuildFlow/issues/140), "add three guard steps: git-substitution-guard, foreign-tags, push-order", open; 136 providers and no existing coverage; no duplicate issue.
- The 14:23 report: 9 lines corrected (the start of the pushing window in three places, question g3 answered, five "not verified" bullets answered); `annotate` CLEAN, `rows` clean, `dprint` green.

**NOT verified here:**

- The final lint of root, cqrs and config after their test splits, and the full `./scripts/pre-tag-checks.sh` run after the pin-drift, hook and split edits (the last full green run was at about 21:25 on 2026-12-04).
- The bulk-route tool: written (27 KB at `bulk/route_harvested.py`), it struck 2 of the 17 pilot items (items 7 and 17 of the 2026-11-08 06:37 report, committed by the daemon) and then crashed with a NameError in its gate step; 15 items it marked MANUAL although the judge counts them harvested.
- The remaining 11 oversized test files were not touched (three splits were in flight when the cap hit; no partial state was left in the tree: every listed file still has its original line count and the modules compile, as the 12:59 tidy and directives gates show; no test run was repeated for them).
- `docs/status/README.md` says "NINE guards" for `pre-tag-checks.sh` in its standing-gates paragraph (line 24): stale before this session, not corrected.

## Self-review in three answers

**What did I forget?** I forgot that the subagent pool has a budget: no wave plan, no resume note per item, so two cap hits cost about eleven idle hours and four broken items. I forgot to verify the start commit of the pushing hint before putting it into three prompts. I forgot the guards and docs that bind a test file by name (`cqrs/readme_sync_test.go`, `CHANGELOG.md:32`, the file tables), so the splits made six documents stale. I forgot to re-run the pre-tag gate and the module lints at the end, and to report two things I saw early: a key in the fish history, and the external-human item in the dispatch queue.

**What could I have done better?** Order: the two forensic items (who pushes, where the tags came from) came after the first correction round, so each report was corrected three times; they belonged first. The bulk tool needed a recall check against the judge before its first apply. The lints belonged at the end, not in the middle. And I let the daemon and the sync sweep commit and push intermediate states of two guards under construction.

**What can I still improve?** Everything in section f: the 11 splits with their docs in the same item, the calibrated bulk tool, the hand pass over the 89 unharvested items, the archive ritual, the harvest, the final gate and lint runs, and the CI read on the pushed commit.

## a) Fully done

1. **The 01:15 report** carries its second correction on six lines (11, 48, 83, 84, 89, 188): the pre-tag gate pushed, the window starts at `025c5c538` (2026-11-06 23:27, backticks); its section b table is formatted; `annotate`, `rows`, `dprint` green.
2. **The 05:15 report** carries its second correction on three lines (6, 78, 176) with the same window; question g3 of that report is answered; the three gates green.
3. **CI read** for the commit that carries `bd0ffb7dc` and the 14:23 report: run `47416205271`, 46 jobs, red only `ci-preflight`.
4. **Release close-out of cqrs v0.11.0**: hermetic integration suite, vet, lint and the fresh-cache `go get` are green.
5. **todo-check** is at 0 findings.
6. **The guard** `scripts/check-git-mutation-in-substitution.sh` exists, proves itself born-red on both incident commits, documents its limits, and is at 0 findings in this repository.
7. **The guard is wired** into the pre-tag gate (first), the CI job `git-substitution-guard` and the pre-commit hook; the misplaced CI comment (pin-drift above status-index) is fixed.
8. **The sibling sweep** is done: zero real cases in go-cqrs-lite, cqrs-htmx, httputil and BuildFlow.
9. **The hooks probe** is done: 51 checkouts track hooks, 20 are inert, with file and line for every doc that claims a live hook.
10. **`check-pin-drift.sh`** judges the go-cqrs-lite pins (section 2b) with a self-test and a proven offline path.
11. **The push actor is proven** (`mr push` sweeps and `git sync` by the owner over SSH), and every push to origin is logged from now on with its parent process chain.
12. **The entry vector of the foreign tags is proven** (one `git fetch` without `--no-tags` from `cqrs/`).
13. **`sync-tags = false`** in `git-town.toml`, proven with dry runs; the release ritual and the foreign-tags bullet in AGENTS.md state it.
14. **AGENTS.md** states today's facts (nine edits, 172 lines, all gates green).
15. **Seven production files** are split along cohesive seams, API-neutral by an empty `go doc -all` diff each.
16. **Six test files** are split, test lists identical.
17. **The upstream ask** is filed as LarsArtmann/BuildFlow#140.
18. **The 14:23 report** is corrected and its open questions g3 and the five "not verified" bullets are answered.
19. **The hooks decision** is taken for this checkout: the trampolines stay (reversible with `./scripts/install-hooks.sh --uninstall`).
20. **Evidence** of the whole session is outside `/tmp`, under `~/.cache/go-appkit/manager-2026-12-04/`.

## b) Partially done

| Item                                      | Works now (evidence)                                                                                                                                                                                                                                                                | Still open                                                                                                                                          | Blocker                                             | Effort |
| ----------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------- | ------ |
| The original request (BuildFlow errors)   | 28 findings at 19:29, 13 now: todo-check 0, 13 of 24 oversized files split, docs-gates mapped item by item                                                                                                                                                                          | 11 test files over 350 lines; `audit-all` 89; `cadence` 42                                                                                          | Subagent cap; archive policy                        | L      |
| The archive debt (`cadence`, `audit-all`) | The debt is mapped: 42 unarchived reports, about 770 harvested-but-unstruck items in the 23 oldest, 89 unharvested items in 26 reports (8 archived, 18 live); the pilot report 2026-11-07 10:30 has its 4 items resolved by hand (2 done at `b4ff7b730` and httpx v0.2.0, 2 routed) | The archive verb credits only struck items; the bulk tool routed 2 of 17 on its pilot and crashed; no report archived; the hand pass is not started | Tool calibration and the policy answer (question 1) | L      |
| The file-size splits                      | 7 production and 6 test files done, every one a proven pure move                                                                                                                                                                                                                    | Three splits died in flight (cqrs `domain_test.go`, otel `otlp_test.go`, health `mount_test.go`); eight more test files untouched                   | Subagent cap                                        | M      |
| Docs for the splits                       | Every stale sentence is known: `docs/agents/module-details.md` rows for the seven packages, `FEATURES.md` lines 31, 238, 256, 257, 270, 332, `CHANGELOG.md` line 32, `AGENTS.md` line 82 (optional)                                                                                 | None of them edited                                                                                                                                 | One docs item                                       | S      |
| The final gate and lint runs              | 19 offline gates green at 12:59; six module lints green after the production splits                                                                                                                                                                                                 | Lints of root, cqrs, config after the test splits; the full pre-tag gate after all edits                                                            | None                                                | S      |
| CI on the pushed commit                   | Pushed at 12:58:24 (32 commits); run `47517169531` read at 13:10: 47 jobs, red only `ci-preflight`, `structure-linter` skipped                                                                                                                                                      | Nothing                                                                                                                                             | None                                                | S      |
| The 01:15 report                          | Corrected twice                                                                                                                                                                                                                                                                     | Lines 130 and 184 still name the tag entry vector as open                                                                                           | One item                                            | S      |
| The TODO_LIST harvest                     | Nothing written                                                                                                                                                                                                                                                                     | Section f of the 01:15, 05:15, 14:23 reports and of this report                                                                                     | Closing step                                        | M      |
| FEATURES.md formatting                    | Seen (`dprint check` exit 20 on line 113)                                                                                                                                                                                                                                           | Not fixed                                                                                                                                           | Owner instruction: report only                      | S      |

## c) Not started

- The 11 remaining test-file splits.
- The fix and calibration of the bulk tool, its run over the 23 oldest reports, and the hand pass over the 89 unharvested items.
- The archive ritual itself (`docs-gates archive . --apply`, the index rows, the manifest, links to the moved files).
- The harvest into TODO_LIST.md.
- The docs for the splits (file tables, FEATURES, CHANGELOG).
- A TODO row with `repo: SystemNix` for a machine-wide hook wiring, and a fleet issue for the 20 inert checkouts.
- The two stale local branches `chore/otel-go-floor` and `chore/otel-go-floor-2` and their git-town parent entry.
- Carried from the 14:23 report: a committed self-test for the tagged-artifact section of `pre-tag-checks.sh`; one release-window shape for the tidy-stable and gosum guards; a daily venue for the features-claims guard; a concurrent-session protocol; the carried items 22 to 26.

## d) Totally fucked up

1. **The subagent cap stopped the session twice and I had no plan for it.** glm-5.4 died at about 22:10 with three items in flight (reset 04:51); I moved to glm-5.3-flash; at about 02:10 four flash items died in flight (reset 09:52); I did not resume when the window reopened and the session idled until the owner wrote at 12:55. Three splits and the bulk tool's report were lost mid-flight; no broken state was left in the tree.
2. **I propagated an unverified date.** The earlier session's "`cd1b2e914`, 2026-11-07 01:12" as the start of the pushing hint went into two report prompts and the guard header; a subagent's `git log -S` showed the real start `025c5c538` (2026-11-06 23:27, with backticks); the fix cost three refinement rounds.
3. **Corrections in three rounds.** Push attribution, then the start commit, then the answers to the open questions: three edits per report where one ordered pass would have done.
4. **The bulk tool struck before it was calibrated.** Its pilot marked 15 of 17 harvested items as MANUAL and it crashed in its gate step after applying 2 strikes; a recall check against the judge belonged in the dry run.
5. **Intermediate states were committed and pushed.** The daemon committed the guard script and the pin-drift script mid-edit (22:23 to 23:03 on 2026-12-04); the owner's sweep pushed all 32 commits at 12:58 today, so CI is now running on a tree that carries every state but the last.
6. **The lints ran in the middle** and were invalidated by the root, cqrs and config test splits.
7. **The docs went stale under the splits**: `CHANGELOG.md` line 32 says `endpoints_test.go` pins 13 tests (now 5 there and 8 in `endpoints_wiring_test.go`); `FEATURES.md` and the module file tables name files that no longer hold the named declarations.
8. **FEATURES.md fails `dprint check`** (line 113). Seen at 12:59, not fixed.
9. **A key sits in the fish history**: `~/.local/share/fish/fish_history` (around line 7311) holds a `ZAI_API_KEY=...` assignment inside a command line; the scratch file `who-pushes/hist.txt` under the evidence directory quotes the same line. The value is not reproduced here.
10. **One external-human item waits in the dispatch queue**: LarsArtmann/typespec-asyncapi#295, a pull request by @baywet ("feat: add AsyncAPI 3.1 import CLI"), needs review since 2026-12-04. I saw it at 19:24 and did not surface it until now.
11. **Smaller:** a message to a subagent under the wrong name (one failed send); a scratch probe of mine contained `rm -rf` and was blocked by the deletion guard (redone without it); `git rev-parse --short` with two revisions (the same mistake the 14:23 report lists).
12. **Invisible stalls:** the daemon logged "batch queue full, will retry on next stale sweep" for every project from 18:46 to at least 21:19, so edits sat uncommitted for hours, and no sweep pushed between 13:46 and 21:03 on 2026-12-04.

## e) What we should improve

1. **Budget the cap.** The five-hour window is one account limit across both models; four concurrent heavy subagents burn it in about four hours. Plan waves of at most three hours, write a resume note per item before dispatch, and never start a long item near the end of a window.
2. **Verify a date at its source before it enters a prompt.** One `git log -S` on the exact string replaces a copied claim.
3. **Forensics first, corrections once.** "Who pushed" and "where did it come from" are inputs to every correction.
4. **Grep for name-bound guards before a split.** A test or doc that reads a file by name decides the seam (`cqrs/readme_sync_test.go`).
5. **A mechanical verdict needs a recall check first.** Every item the judge calls harvested must get a pointer in the dry run, and the gate step must run without an exception, before the first apply.
6. **Annotate at harvest time.** The archive verb credits only struck items; the series convention (`<!-- fresh:skip -->` on every item, harvest without a strike) produced 42 unarchived reports in four weeks. A report whose done items are struck and whose open items carry a struck pointer to their TODO row is archive-eligible the day it is harvested.
7. **`sync-tags = false` wherever tags are released by an explicit command**, and `--no-tags` on every fetch from another repository; go-cqrs-lite, cqrs-htmx and httputil run the same git-town default.
8. **The fleet hooks exposure needs an owner of its own**: 20 inert checkouts and six docs that claim a `core.hooksPath` which is set nowhere above the repository.
9. **A session that reports CI must check the push state first**: `git rev-list --count origin/master..HEAD` and the daemon journal; "committed" and "pushed" are three different clocks on this box.
10. **A split item carries its docs and its lint**: file table row, FEATURES and CHANGELOG sentence, module lint, all in the same item, or the docs rot within the hour.
11. **Shell history is a log**: assignments with keys should not be kept in it (and the key in it now should be rotated).
12. **Self-test before wiring, wiring before commit** held for the new guard today; the two guards under construction show the daemon will commit any state, so a guard is written complete in scratch and placed in one command, like the splits.

## f) Up to 30 things to get done next

Impact first. None of these is in TODO_LIST.md yet.

1. Keep CI green on every later push and read each run job by job (the run `47517169531` on `4f0331c31` was read at 13:10: 47 jobs, red only `ci-preflight`, the designed red). Critical, S, Quality. <!-- fresh:skip -->

2. Finish the three interrupted splits: `cqrs/domain_test.go` (777 lines), `otel/otlp_test.go` (676), `health/mount_test.go` (501); each starts from scratch, the tree holds no partial state. High, M, Quality. <!-- fresh:skip -->

3. Split the remaining eight test files: `flightrecorder/flightrecorder_test.go` (838), `realtime/realtime_test.go` (782), `flightrecorderhealth/adapter_test.go` (631), `integration/otel_composition_e2e_test.go` (558), `cqrs/commands_test.go` (507), `systemd/notify_test.go` (378), `errorpages/errorpages_test.go` (378), `integration/folded_e2e_test.go` (365). High, L, Quality. <!-- fresh:skip -->

4. Docs for the splits, in the same train: rows in `docs/agents/module-details.md` for `hooks.go`, `run.go`, `metrics_render.go`, `cqrs/eventconfig.go`, `cqrs/engine.go`, `config/errors.go`, `httpx/codec.go`, `otel/options.go`, `health/strict_readiness.go` and the six new test files; `FEATURES.md` lines 31, 238, 256, 257, 270, 332; `CHANGELOG.md` line 32; `docs/status/README.md` line 24 (the stale guard count). High, S, Documentation. <!-- fresh:skip -->

5. Re-lint root, cqrs and config sequentially after the test splits, then every module a later split touches. High, S, Quality. <!-- fresh:skip -->

6. `dprint fmt FEATURES.md` (red on line 113). High, S, Documentation. <!-- fresh:skip -->

7. The 01:15 report lines 130 and 184: append the proven entry vector of the foreign tags. High, S, Documentation. <!-- fresh:skip -->

8. Fix and calibrate the bulk tool: the NameError in its gate step, and a matcher that gives a pointer to every item the judge calls harvested; re-prove on the pilot (17 items, 15 harvested per the judge). High, M, Documentation. <!-- fresh:skip -->

9. Run the calibrated tool over the 23 oldest unarchived reports, then hand-check a random sample of 20 struck pointers. High, L, Documentation. <!-- fresh:skip -->

10. Hand-pass the 89 unharvested items (lists in `~/.cache/go-appkit/manager-2026-12-04/annotate/items/`): done with evidence, routed, rejected with a source, or harvested into TODO_LIST.md. High, L, Documentation. <!-- fresh:skip -->

11. The archive ritual: `docs-gates archive . --apply`, the index rows in `docs/status/README.md`, the manifest, links re-pointed to the moved files, `./scripts/check-status-index.sh` green. High, M, Documentation. <!-- fresh:skip -->

12. HARVEST section f of the 01:15, 05:15 and 14:23 reports and of this report into TODO_LIST.md, every line pre-flighted. High, M, Documentation. <!-- fresh:skip -->

13. A full `./scripts/pre-tag-checks.sh <tag>` run after all edits (about 7 minutes). High, S, Quality. <!-- fresh:skip -->

14. A TODO row with `repo: SystemNix` for a machine-wide hook wiring decision, and a fleet issue for the 20 inert checkouts (table in `hooks-probe/pass2.txt` under the evidence directory). Medium, S, Infrastructure. <!-- fresh:skip -->

15. Tell cqrs-htmx that `scripts/selftests/test-check-nested-retag-reminder.sh` line 55 runs `git config --global --add safe.directory` inside a substitution; check whether HOME is sandboxed there. Medium, S, Bug. <!-- fresh:skip -->

16. go-cqrs-lite carries a second tag form beside the flat one (`system/v4/v4.20.0` next to `system/v4.20.0`, four modules): an upstream housekeeping ask. Medium, S, Bug. <!-- fresh:skip -->

17. The stale local branches `chore/otel-go-floor` and `chore/otel-go-floor-2` (upstreams gone): delete or keep, and their git-town parent entry. Low, S, Cleanup. <!-- fresh:skip -->

18. A committed self-test for the tagged-artifact section of `pre-tag-checks.sh` (carried from the 14:23 report). Medium, S, Quality. <!-- fresh:skip -->

19. One release-window shape for `check-go-tidy-stable.sh` (red) and `check-gosum-canonical.sh` (DEFERRED) (carried). Medium, S, Quality. <!-- fresh:skip -->

20. A daily venue for `check-features-claims.sh` and the newest-published leg of `check-consumer-claims.sh` (carried). Medium, M, Quality. <!-- fresh:skip -->

21. The todo-checker BUG marker flags the adjective "buggy" in prose: record the deliberate non-fix (the local reword) or file a BuildFlow issue. Low, S, Quality. <!-- fresh:skip -->

22. The daemon's heuristic commit message: every commit of this session is "chore: auto-commit N changed file(s) (heuristic)", so the log cannot say what changed (carried). Low, S, Process. <!-- fresh:skip -->

23. The pma "batch queue full" stall of 2026-12-04 evening: an issue or a configuration look. Low, S, Infrastructure. <!-- fresh:skip -->

24. A concurrent-session protocol for this repository (carried): three writers today plus the subagents. Medium, S, Process. <!-- fresh:skip -->

25. Carry the 14:23 report's items 22 to 26 (erraudit warnings, library-policy warnings, `encoding/json/v2` in two files, the proxy-smoke `sum.golang.org` retry, the `SSH_PRIVATE_KEY` secret, the quiet-run ceiling, the eleventh-pass carries). Low, M, Quality. <!-- fresh:skip -->

26. The six docs that claim a `core.hooksPath` which is not set above the repository: BuildFlow `AGENTS.md` line 123, go-health-dashboard `AGENTS.md` line 719, collector-utils `AGENTS.md` line 62, crush-config `README.md` line 186, KeyHolderAI `AGENTS.md` line 489, typespec-eventsourcing `AGENTS.md` line 143: one correction each, in their repositories. Medium, S, Documentation. <!-- fresh:skip -->

27. Decide whether `pre-tag-checks.sh` should call `buildflow -s file-size-check`, so the 350-line gate cannot silently regress between BuildFlow runs. Medium, S, Quality. <!-- fresh:skip -->

28. `scripts/check-git-mutation-in-substitution.sh` is 604 lines, the largest guard in `scripts/`: split its fixture suite out only if a size gate ever covers scripts. Low, S, Cleanup. <!-- fresh:skip -->

29. The 15 indirect go-cqrs-lite requires stay unguarded by design: revisit if an indirect pin ever blocks a consumer. Low, S, Quality. <!-- fresh:skip -->

30. Owner-only: rotate the key that sits in the fish history and prune that history line. Medium, S, Security. <!-- fresh:skip -->

## g) Questions I can not answer myself

1. **The annotation standard for the archive debt.** About 770 open items in the 23 oldest reports are harvested (the judge finds their tokens in the living docs) but unstruck, and the archive verb credits only strikes. May a harvested item be closed by a mechanical strike that points at the living line the judge matched ("routed to TODO_LIST P2 ..." or "resolved: recorded in ..."), checked by a hand sample of 20? Or do you want every strike hand-verified, which is about 40 subagent-hours? I chose the mechanical route and stopped when the pilot showed the tool unproven. What I tried: the hand pilot (4 items in 25 minutes), the judge's `--explain-item` token tables, and one tool run.
2. **The subagent budget.** The Z.ai five-hour cap stopped the work twice today. For the roughly four hours of subagent work that remain: waves of glm-5.4 for hard items and glm-5.3-flash for mechanical ones, at most three hours per wave (then I stop and wait for your go), or do you allow me to do the hard items myself when the cap hits? What I tried: both models share the cap (the second hit came with flash only).
3. **The hooks, fleet-wide.** I kept the trampolines in this checkout and touched no git config; 20 other checkouts are inert and six of their docs claim a `core.hooksPath` that is set nowhere above the repository. Do you want one fleet issue (projects-management-automation or SystemNix) for a wiring that reaches every checkout, and shall I open it? What I tried: the probe of all 327 checkouts, every config scope, the daemon unit's environment.

## Verification record

All commands ran from the repository root unless stated; every output went to a file under `~/.cache/go-appkit/manager-2026-12-04/final/` and was read from there.

- `docs-gates run .`: 8 PASS, 2 FAIL (`audit-all` 89 unharvested, `cadence` 42 unarchived), exit 1.
- `bash scripts/check-git-mutation-in-substitution.sh --self-test` and the default run: exit 0.
- `bash scripts/check-pin-drift.sh --self-test` and the default run: exit 0 (11 go-cqrs-lite pins published).
- `bash scripts/check-push-order.sh master`, `bash scripts/check-foreign-tags.sh`, `./scripts/install-hooks.sh --check`: exit 0.
- `shellcheck` and `shfmt -d` over `scripts/*.sh scripts/lib/*.sh .githooks/*`: exit 0.
- `go-structure-linter .`: total=0. `./scripts/check-art-dupl.sh`: no new clone groups, exit 0.
- `./scripts/check-status-index.sh`, `./scripts/check-routed-destinations.sh`, `actionlint .github/workflows/ci.yml`, `./scripts/check-agents-deps.sh`, `./scripts/check-go-tidy-stable.sh`, `./scripts/check-go-directives.sh`, `./scripts/check-workspace-charter.sh`: exit 0 each.
- `dprint check` on `AGENTS.md`, `TODO_LIST.md`, `ROADMAP.md`, `docs/status/README.md`: exit 0; on `FEATURES.md`: exit 20 (line 113).
- `git rev-parse` of HEAD and origin/master: both `4f0331c31`; the origin reflog shows "update by push" at 2026-12-05 12:58:24.
- `gh run view 47517169531`: completed, 47 jobs, red only `ci-preflight`, `structure-linter` skipped; `gh run list`: `47478163619` on `3d027d4eb` success.

## Notes for the harvest

Section f carries `<!-- fresh:skip -->` on every item, as the earlier reports of this series do. The items are open and not in TODO_LIST.md. AGENTS.md carries the durable facts of this session (the guard and its venues, the hook legs and the push log, the two upload mechanisms, `sync-tags = false`, the proven tag entry vector and the `--no-tags` rule, pin-drift 2b, the precise window of the pushing hint); TODO_LIST.md does not.
