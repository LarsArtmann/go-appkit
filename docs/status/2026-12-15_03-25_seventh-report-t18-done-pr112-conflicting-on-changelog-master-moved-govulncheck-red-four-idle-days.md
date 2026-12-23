# Seventh status report: T18 done, PR 112 conflicting on CHANGELOG, master moved, govulncheck red, four idle days

Scope: the 2026-12-11 night leg (owner answers Q1 yes / Q2 yes / Q3 cut at 02:41 via the question tool) through this report at 2026-12-15 03:25 CET. This session's run only, per the owner's instruction.

Pinned heads: go-appkit master `24cafa72` (local == origin, tree carries one uncommitted file: `preset/README.md`); templ-components `feat/tc-css-companion-inventories` at `82d2f0cb` (PR 112, open), templ-components master at `36f10b30` (3 commits past the branch point `ff4581a7`).

## Self-review: what I forgot, what could be better, what to improve

What I forgot:

1. **PR 112 sat unmonitored for four idle days.** Master moved three commits under a green PR and the PR went CONFLICTING on 2026-12-1x. I never set a monitor (`gh event listen --timeout`) or a re-check cadence; the conflict surfaced only when this report's fact gathering looked. A green PR is not a merged PR.
2. **My preset README edit has sat uncommitted for four days.** Every other daemon sweep landed within minutes during the 12-11 night; this one never did, and I never asked why. I have no explanation, only the fact (`git status`: `M preset/README.md`, HEAD `24cafa72`).
3. ~~**I never verified whether templ-components' own CI runs on pull requests.**~~ done — resolved 2026-12-16 as Actions queue lag, not a trigger gap: the close-outs record the check appearing late and the PR going green after the wait (2026-12-16_05-23_eighth-report-t19-done-pr112-green-three-master-tip-drifts-repaired-t20-docs-e2e-held.md:13, 2026-12-16_08-25_manager-session-report-t19-done-pr112-green-master-tip-red-on-my-clone-groups-what-i-forgot.md:14); annotated 2026-12-22. **I never verified whether templ-components' own CI runs on pull requests.** PR 112 shows exactly three checks (GitGuardian, CodeRabbit, DontMergeMeYet); no ci.yaml or website.yml run ever appeared. If those workflows trigger on master pushes only, the merge commit is the first code proof the repo's CI gives, and my local ritual is the only pre-merge code gate.

What could have been done better:

4. The first ci-repro run used the PATH templ (v0.3.1123) and died on stamp drift that the script's own header documents ("pinned templ via PATH; use nix develop for the pinned binary"). Reading the header first was five seconds; the failed run cost one cycle plus a 153-file restore.
5. Two of the three T18 test agents drifted for about three hours (96 and 83 tool calls) into linter and nix-store internals before my refocus messages. The prompts carried no tooling-research boundary, and I checked in three hours late. A checkpoint every 45 minutes is the right cadence.
6. The conflict-matrix prompt handed the agent line refs (`:13-17`, `:67-80`) that point at `conflict_test.go`, not at the design note; the agent had to diagnose my bad refs. Verify refs before handing them over.
7. One vet invocation reported exit 0 through a pipe (`go vet ./preset/ | head`), briefly manufacturing a false green; the real verdict (run from the module dir) was green too, but the pattern is banned by my own house rules.
8. The old-css diagnostic compared selectors against an empty file (redirect fallback bug) and used `xxd`, which is not on PATH, before producing the one-rule diff. Two sloppy rounds before clean evidence.
9. One ledger row was written from memory with hour 06:45 when the actual time was 07:15 (caught and corrected in place). `date` before every row, always.

What to still improve:

10. Budget the subagent pool against the known z.ai 5-hour window: three glm-5.4 agents in the small hours exhausted it mid-leg (tessa died on the README). Sequence the dispatches or move small items to the manager earlier.
11. Set an explicit watch on every open PR I own, and re-verify PR state before any report claims "checks green".
12. Keep CI evidence fresh in reports: my "all visible checks pass" statements were true on 12-11 and stale by 12-15; reports should carry the check date.

## 0. Timeline

| When        | What                                                                                                                                                                                                                                                                                                                                 |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 12-11 02:41 | Owner answers via the question tool: Q1 yes (commit, push, PR), Q2 yes (T18 starts), Q3 cut a release after the PR lands                                                                                                                                                                                                             |
| 02:47       | Commit `cac11b28` (eleven files) lands through the pre-commit hook (guards + BuildFlow staged-only, 55s), tree clean                                                                                                                                                                                                                 |
| 02:56       | ci-repro attempt 1 (5s): PATH templ v0.3.1123 re-stamped 153 generated files against the committed v0.3.1118 pins; mutations restored (`ALLOW_GIT_DESTRUCTIVE=1`, own side effect)                                                                                                                                                   |
| 03:13       | Attempt 2 under `nix develop` (17m21s): templ leg clean; CSS Freshness leg red: committed app.css stale by exactly one rule, `.min-h-48`                                                                                                                                                                                             |
| 03:3x       | Root cause proven mine: `examples/demo/demo.css` scans every repo `.go` file by design, so my test canary fed the demo stylesheet. Fix: `@source not "../../cmd/**/*.go"` + CHANGELOG Fixed bullet; recompile byte-identical to HEAD; commit `82d2f0cb`                                                                              |
| 06:11       | Attempt 3 at `82d2f0cb`: `VERDICT: PASS (exit 0)` (22m47s, website leg first run)                                                                                                                                                                                                                                                    |
| 06:16       | Branch pushed, PR 112 opened (house-voice body, checker 0 FAIL 0 WARN); GitGuardian, DontMergeMeYet, CodeRabbit all pass                                                                                                                                                                                                             |
| 03:0x-06:5x | T18 tests: nora (env_test.go, +28), petra (conflict_test.go, +127, 12 subtests), iris (ui_test.go, 636 lines, seven tests) after refocus nudges; manager fixes: unused `body` kept as a drain, gocognit 46>30 split into `runGuardChainRow` + `assertPolicyOutermost`, `slices.Concat` for the prealloc                              |
| 07:0x       | Battery green: gofmt/gofumpt clean, golangci-lint 0 issues, `GOWORK=off go test ./... -race -count=1` ok 32.0s; the six uiguards symbols produce no lint finding (IDE noise)                                                                                                                                                         |
| 08:1x       | T18 docs: vera (CHANGELOG entry), uma (doc.go four to five switches); tessa (README) dies on the z.ai 5-hour limit (resets 12-12 03:40:48); manager writes the README directly; dprint and module vet green; T18 complete                                                                                                            |
| 08:3x       | Ledger row 08:3x; session idles awaiting instructions                                                                                                                                                                                                                                                                                |
| 12-15 03:25 | This report. Master moved 3 commits (`8c2acebe` SearchResults region fix, `3417760c` class-inventory carry, `36f10b30` CI vuln gate); PR 112 is CONFLICTING on CHANGELOG.md only (`git merge-tree --write-tree origin/master 82d2f0cb`, one conflicted file); go-appkit tip CI: flake success, govulncheck failure (run 49206148815) |

## a) Fully done

1. **T10 step 8**: commit `cac11b28` (eleven files) through the hook; branch pushed; PR 112 open to master; PR body drafted in the house voice and checker-clean (0 FAIL, 0 WARN).
2. **The demo stylesheet leak, fixed at the root**: `@source not "../../cmd/**/*.go"` in `examples/demo/demo.css` with the house-style comment and a CHANGELOG Fixed bullet; the recompiled artifact is byte-identical to master, so the PR carries the one-line fix, not a 141 KB artifact diff.
3. **The full pre-push ritual at `82d2f0cb`**: `scripts/ci-repro.sh --lint --css --website` under the nix dev shell (pinned templ v0.3.1118) printed `VERDICT: PASS (exit 0)`; the website leg ran for the first time in this chain.
4. **T18 tests**: `preset/ui_test.go` (seven `TestUI_*` tests), the `ui` case in `preset/env_test.go` (resolver rows plus the invalid-values row), `TestConflictMatrix_UI` (six house rows times dashboard and NoDashboard); green under `-race` hermetically, lint 0 issues. Manager fixes are in the ledger and the battery logs.
5. **T18 docs**: `preset/README.md` (intro four to five switches, fifth grammar row, invalid-env nuance aligned with doc.go, new UI leg section with the add-a-UI recipe, UI design-note pointer), `preset/doc.go` (five-switch grammar, compact UI paragraph), `preset/CHANGELOG.md` (UI leg entry under `[Unreleased]`); dprint fmt+check exit 0, module vet exit 0, zero em dashes on every line this session wrote.
6. **The uiguards question from the sixth report**: answered. No golangci finding on the six symbols; the IDE `unused` list was LSP-local noise (`applyUIGuards` calls `uiGuardChain`).

## b) Partially done

1. **PR 112**: open with all three visible checks green, but mergeState CONFLICTING: master's `3417760c` and this branch both grew `CHANGELOG.md`, and that is the only conflicted file. Resolution needs either a master-merge into the branch (plain push, no force-push) or a rebase (force-push territory). My standing authorization covered commit, push and PR creation; a conflict rewrite is new state, so it waits for your word. After resolution the ritual should re-run at the new tip.
2. **T11 step 5 and T14**: blocked on the templ-components release that carries the companion (Q3: you cut after the PR lands; the PR has not landed).
3. **Plan progress**: 15 of 24 done (T01-T09, T12, T16, T17, T22, plus T18 as of this leg).
4. **The preset README commit**: the edit is finished and verified but sits uncommitted in the tree (see d2).

## c) Not started

1. T13, T14, T15, T19, T20, T21, T23, T24 (unchanged from the sixth report).
2. T19 (`preset/uicontributors.go`, the note's appkit pages) is the next dispatch; the z.ai window reset on 2026-12-12 03:40:48, so dispatching is available again. No dispatch happened since the reset because the session was idle awaiting instructions.

## d) Totally fucked up

1. **The z.ai pool drained mid-T18**: the 5-hour window closed while the README item was in flight; tessa died with "Usage limit reached for 5 hour" (reset 2026-12-12 03:40:48). Handled per your standing rule (no provider switch, the manager did the item directly), but the exhaustion was foreseeable: three glm-5.4 agents ran in the window's last hours.
2. **PR 112 cannot merge**: four unmonitored days let master move under it, and the CHANGELOG conflict now blocks your Q3 release chain until someone resolves it. The failure is not the conflict itself (normal git) but the missing watch.
3. **go-appkit nightly govulncheck is red on the current master tip `24cafa72`** (run 49206148815; flake is green on the same sha). This session's master changes are preset tests and docs, so the red is not from this leg, but it is the standing red on your tip and I did not triage it (your instruction: no unrelated research).

## e) What we should improve

1. Every PR I open gets a monitor (`gh event listen --timeout 60m` in a loop or a scheduled re-check), and any "green" claim in a report carries its check date.
2. Agent prompts carry an explicit no-tooling-research boundary ("do not read linter internals, nix store, or module caches; ask instead"), and the manager checkpoints agents at 45 minutes of silence.
3. Verify every line ref in an agent prompt against the target document before dispatch.
4. Exit codes never travel through pipes; verify/guard output goes to a file and the file is read (already house law; this leg produced one violation and one near-violation).
5. Script headers are read before the first run (ci-repro's nix-develop note was in the file the whole time).
6. `[Unreleased]` collisions: when a feature branch edits CHANGELOG `[Unreleased]` and master is moving, either rebase frequently or state in the PR body that CHANGELOG conflicts are expected; this conflict was predictable on day one.
7. Small manager-sized items (the README doc was ~40 lines) go to the manager when the subagent pool is near exhaustion, not to a fourth dispatch.

## f) Up to 50 things to do next

1. Resolve PR 112's CHANGELOG.md conflict: merge `origin/master` into `feat/tc-css-companion-inventories` (a merge commit, plain push, no force-push), keep both `[Unreleased]` bullet sets, needs your go (question 1).
2. ~~Re-run the full ritual at the resolved tip before pushing.~~ done — The full ritual was re-run at the resolved tip: PR 112's final head 5e8fe7bc carries every check green (11 pass / 0 fail) — 2026-12-16_05-23_eighth-report-t19-done-pr112-green-three-master-tip-drifts-repaired-t20-docs-e2e-held.md:8
3. You rebase-merge PR 112 per the repo's house flow once green.
4. You cut the templ-components release (Q3); I record the tag the moment it exists (T11 step 5).
5. After the merge: drop `stash@{0}` ("T10 css companion WIP") in the worktree.
6. ~~After the merge: trash the two T10 backup directories under the evidence tree.~~ routed to TODO_LIST "t10-backup dirs and the tc-css-companion stash: cleanup once" (TODO_LIST.md:250; judged 2026-12-22)
7. T14: the shipped-companion work the tag unblocks (per the plan's definition).
8. Resume dispatching (z.ai reset 2026-12-12 03:40): T19, one agent per file.
9. T19: `preset/uicontributors.go` (the design note's appkit pages: status page, routes page, version pill).
10. T19 test: `preset/uicontributors_test.go` (each contributor alone and together, NoDashboard, without Version, with Endpoints).
11. ~~`appshelltest.TestPartialsScriptFree` over every preset page.~~ done — preset/uicompose_test.go runs appshelltest.TestPartialsScriptFree over the composed shell after asserting both appkit pages exist — preset/uicompose_test.go:103
12. ~~T20: `integration/preset_ui_e2e_test.go` after T21's re-pin.~~ done — T20's held E2E landed after the re-pin: integration/preset_ui_e2e_test.go green through the published preset/v0.2.0 tag — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:9
13. ~~T21: the integration re-pin wave (published tags only).~~ done — The integration re-pin wave landed: integration re-pinned onto cqrs-htmx v4.20.0 (da5acf17a) with the fixture bumped together — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:7
14. ~~T12 claims: the preset UI leg claims ride the preset tag (note section 6: claims follow the tag).~~ done — The preset UI claims rode the tag: AGENTS release state + Latest-per-module at v0.2.0, unreleased markers dropped, 26 claims green — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:8
15. ~~T13, T15, T23, T24 per the plan of record.~~ routed to TODO_LIST "Scaffold decision + template" (TODO_LIST.md:102; judged 2026-12-22)
16. Triage the go-appkit govulncheck red on `24cafa72` (run 49206148815): which finding, stdlib or dependency, callable or not (question 2).
17. Verify whether templ-components ci.yaml/website.yml run on pull_request at all (PR 112 showed only three non-CI checks); if merge-time CI is the first code proof, say so in the merge checklist.
18. Investigate why the auto-commit daemon never swept `preset/README.md` in four days (journal first, per the go-appkit gotcha).
19. Set a standing conflict watch on my open PRs (event listen or a periodic re-check command).
20. When the release lands, run the fresh-consumer proxy check for the companion on the published templ-components tag (the recipe pattern from go-appkit).
21. Re-verify the T11 proof numbers against the released artifact (127743/128215 byte pair, Tailwind version) once the tag exists.
22. Consider carrying the appshell companion inventory pointer into go-appkit's appshell docs once the release ships (the discoverability leg of T14).
23. Re-run `scripts/count-adopters.sh --baseline` at the six-month gate (2027-05; standing ritual, not this quarter).
24. The preset.New complexity budget (sixth report f-12): still at 12 of 12, revisit after T19 lands.
25. An eval of the appshell skill (sixth report f-13).
26. ~~The seven open dependabot PRs on go-appkit (113, 120, 127-131): yours, per the sixth report.~~ routed to TODO_LIST "Dependabot's open updates against the pins of 2026-12-07" (TODO_LIST.md:166; judged 2026-12-22)
27. Check whether preset/UIConfig needs a CSRF override test pinning `Secure: true` as the default (vera's entry omitted the detail; the tests cover the guard, not the cookie attributes).
28. The invalid-env-with-non-nil-code row: read-from-code only today (uma's line 5); decide whether env_test.go gains it (nora left it out deliberately).
29. `TestUI_OtelSpanKeepsPattern` depends on one exported span after shutdown; pin it against core's middleware forks in a follow-up if the assumption ever breaks.
30. conflict_test.go's env-on row asserts a boot error without pinning the Rejection code (petra's row 2 decision); consider pinning `preset.ui_no_pages` there once ui_test.go owns the constant.
31. The note's stale line refs (doc.go `:7-12`, conflict rows `:13-17`) deserve a dated errata line in the design note when it is next revised.
32. preset/doc.go still leaves guard and config detail to the README (uma's decision): sanity-check the split reads well after T19 adds its contributor.
33. CHANGELOG `[Unreleased]` in preset now carries the UI entry; sweep it against the sixth report's drift-tax rule (loudness) when the preset release train opens.
34. The six `uiguards.go` IDE warnings: record the "LSP-local noise, CLI lint is the verdict" verdict in the preset README build notes if the warnings confuse a future session.
35. demo.css: consider also excluding `tools/` from the scan before a tools tree ever carries class-like strings (prevention, one line).
36. Add the `@source not` pattern to the demo docs (docs/cli.md or the demo README) if one exists, so the exclusion is discoverable.
37. Backport the scan-exclusion gotcha into templ-components AGENTS.md's Tailwind section (one bullet: Go fixtures under cmd feed the demo stylesheet unless excluded).
38. Verify the PR 112 body's proof numbers against the final tree (byte counts, versions) before merge, since the body was written pre-resolution.
39. After merge, confirm the demo stylesheet on master still byte-matches a fresh `nix run .#css` (the CI CSS Freshness job on master is the mechanical check; watch its first run).
40. Keep `GOTOOLCHAIN=go1.27.4` belts synchronized if templ-components bumps its CI Go pin (36f10b30 touched the vuln gate's Go patch handling; check whether the local belt needs the same bump).
41. go-appkit: the preset module's `[Unreleased]` entry waits for the preset release train; date it in the same step as the tag (the 2026-11-27 lesson).
42. go-appkit: after the preset tag, update AGENTS release state, FEATURES, MODULE_INVENTORY and the integration pin in the same train.
43. Consider pinning the exact Rejection codes in conflict_test's env rows as part of T19's test wave (consistency with ui_test.go).
44. The T18 docs' UI leg section shows `appshell.Contributor` in the recipe; verify the import path renders correctly in the rendered docs once docs are regenerated.
45. Decide whether preset's README should carry the nonce/policy/CSRF guard order diagram from the note (section 3.3) or keep the compact bullets it has now.
46. ~~Sweep the sixth report's f list (items 14-50) against this list and retire duplicates after this report's items 1-15 land.~~ done — The 2026-12-22 full-corpus sweep judged every unharvested item of the sixth (2026-12-11_00-39) and seventh (2026-12-15_03-25) reports and closed the duplicate-retirement ask by superset: every open §f item of both reports now carries a verdict, so no open duplicate remains — 2026-12-11_00-39_superb-ui-ux-onramp-sixth-report-t10-green-and-uncommitted-waiting-for-three-answers-status-self-review-and-next-50.md:133
47. Re-check `git status` of the go-appkit tree at next session start: the daemon skipped `preset/README.md` for four days; if it is still uncommitted, commit it in the next authorized train or investigate the daemon.
48. When the preset release train opens, run the module-inventory refresh so MODULE_INVENTORY lands with the new tags (the post-push deferred-leg slot).
49. Keep the evidence tree (`~/.cache/go-appkit/ui-onramp-2026-12-09/exec/`) as the single proof location; all logs cited above live there (r10-*, r11-mergetree2.log).
50. After the release and merge: close out the T10 chain in the ledger (stash dropped, backups trashed, tag recorded) and mark T11 step 5 done.

## g) Questions I can not figure out myself

1. **PR 112's conflict.** May I merge `origin/master` into `feat/tc-css-companion-inventories` (a merge commit, plain push, no force-push), re-run the full ritual at the resolved tip, and push? Or do you prefer to resolve it yourself? Default without an answer: the PR waits unresolved.
2. **The govulncheck red on go-appkit master `24cafa72`** (nightly run 49206148815, flake green on the same sha). Do you want this session to triage and fix it, or is it another session's or yours? Default without an answer: I leave it red and untouched.
3. **The templ-components release mechanics.** Q3 says you cut a release after the PR lands. After the merge, do you want me to run the repo's `scripts/release.sh` for the version triple-bump and tag creation (it does not push; the tags stay local for your review and push), or is the entire cut, review and push yours hands-off? Default without an answer: yours hands-off; I only record the tag.

## How to verify

1. `cd /home/lars/.cache/worktrees/tc-css-companion && gh pr view 112 --repo LarsArtmann/templ-components --json mergeStateStatus` (ran 03:25: CONFLICTING).
2. `cd /home/lars/.cache/worktrees/tc-css-companion && git merge-tree --write-tree origin/master 82d2f0cb` (ran 03:26: exit 1, CHANGELOG.md the only conflict; log at `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/r11-mergetree2.log`).
3. `cd /home/lars/projects/go-appkit && git log --oneline ff4581a7..origin/master` in the templ worktree (ran: three commits, `8c2acebe`, `3417760c`, `36f10b30`).
4. `gh run list --repo LarsArtmann/go-appkit --limit 3` (ran 03:25: flake success, govulncheck failure on `24cafa72`).
5. `cd /home/lars/projects/go-appkit && git status --porcelain` (ran 03:25: `M preset/README.md` only).
6. T18 evidence: `cd /home/lars/projects/go-appkit/preset && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` (ran 07:0x: ok 32.0s) and `golangci-lint run ./...` from the same directory (ran: 0 issues); battery logs at `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/r10-preset-battery2.log`.
