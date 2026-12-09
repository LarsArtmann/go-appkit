# The SUPERB UI/UX onramp, executed as a manager run: nine of 24 tasks done, three half done, the `tc` companion logic green in a worktree, and a twelve hour commit stall I caused: status and next 40

- **Date:** 2026-12-09 14:13 CET (the `date` call; written until 14:30)
- **Session:** one manager agent, prompt "get this all done! You are the manager, not a worker", resumed by the owner at 12:28 with "resume Subagents and wait for all to be done"; no further instruction until this report request
- **Plan of record:** `docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md` (24 tasks, 149 steps). Nothing of it was executed before this run.
- **Scope line.** Verified here, each by a command or a file read in this session: every "evidence" column below names a file in the session's evidence directory `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/`. go-appkit `master` at `git rev-parse --short HEAD` = `4cd084ed8` (14:03:51, the daemon's first commits in twelve hours). NOT verified here: CI (nothing was pushed; origin is still at `5f4a65d63`, the plan commit), the pre-tag guards, the integration module, the templ-components worktree beyond `go test ./cmd/tc/` and `gofmt -l` (no lint, no full suite, no twins guard, no pull request), whether the skill triggers on the phrases its description names (no eval was run), the two asks still being written (BuildFlow, nextd), and nextd itself (read only, never edited).
- **Trees at report time:** go-appkit clean except the BuildFlow ask in progress. SKILLS `master` at `b6ab50c`, clean. templ-components: the live checkout `/home/lars/projects/templ-components` untouched by this session (another session's `flake.lock` edit aside); the feature worktree `~/.cache/worktrees/tc-css-companion` on `feat/tc-css-companion-inventories` off `d20c9aab`, two files uncommitted.

## Self-review in three answers

1. **What did I forget?** That a `.go` file inside a module tree has to compile. I put the recipe snippet at the path the plan names, inside the root module, without a package clause. `go list ./...` failed from 02:19 on, the daemon's build gate deferred every commit in the repository until 14:03, and twelve hours of work by two sessions sat uncommitted (section d 1). I also forgot to set a wake-up when three subagents died on the provider's five hour limit at 03:05: the reset was 11:30 and the session idled nine and a half hours until the owner resumed it. And I wrote a link with the wrong depth in the skill one hour after telling three subagents the same wrong depth; the link test caught mine.
2. **What could I have done better?** Run `go list ./...` after creating any Go file, and read a file that stays modified across two `git status` calls as a daemon stall instead of a cadence. Compile each subagent's Go the minute it lands: the companion file sat thirty minutes with three calls that did not match the standard library, because the load rule forbids subagents to build. Start the appshell v0.1.1 preparation in parallel: it needs the `tc` release only if the README claims an ordinal, and the README now names the capability instead.
3. **What can still be improved?** The companion inventories have logic and hooks but no test of their own and no compile proof (T10, T11). The README still carries three near-duplicate sentences between "Policies" and "Runtime and assets" that a reviewer named. The plan's execution log still says "not started" for all 24 tasks. The skill has never been loaded by an agent that was not told to. The rule that would have prevented the stall is not written down anywhere yet (section f 13).

## 0. What actually happened

- 01:08 to 03:05: four subagents at a time, one file or one test per prompt, every verification command run by the manager. Nine tasks closed (T01 to T09), the consumer script, the snippet, both stylesheet legs, the class inventory, the skill with its five references and its link test.
- 03:05: three subagents failed on the provider's usage limit (resets 11:30). None had written its file. The manager ended its turn and waited.
- 12:28: the owner resumed the session. The three were resumed with their sessions kept; the fourth slot took the STACK.md step.
- 12:30 to 14:03: T07 (stack-selection), the last two references, the link test green, the companion logic written and wired in a feature worktree, three more items dispatched.
- 14:00: found and fixed the cause of the daemon stall. 14:03: the daemon committed twelve files in twelve commits.
- 14:13: this report. Two subagents are still writing (the BuildFlow ask, 57 minutes in; the nextd ask, 42 minutes in).

Counters: 19 subagents ran in the execution (4 more belong to the planning part), 25 items were dispatched, 23 delivered, 2 in flight, about 20 US dollars in model cost. Manager-run commands: about 30, each logged to a file.

## a) FULLY DONE

| # | Task | What is on disk | Verified by |
| --- | --- | --- | --- |
| 1 | T01 | `appshell/README.md` gains "Stylesheets" (contract, both layouts with their lines, the never list, the gate, the `.min-h-48` proof) between "Errors on the wire" and "Testing your shell"; one sentence under Quick start; two Build-refusal cells link the runtime chapter. `appshell/STACK.md` gains step 6 of the wiring order. Daemon commits `af7aa0bcb`, `da0a27a03` | `dprint check` exit 0 (`t01-splice-check.log`); both chapters' commands ran as written in the CSS legs |
| 2 | T02 | "Runtime and assets": the four row runtime table, the htmx paragraph, the Datastar recipe, the assets paragraph; three duplicates trimmed on review | field names checked against `appshell/config.go` and `routes.go`; the Go block compiles (row 8) |
| 3 | T03 | "Nonce, CSP and CSRF": the nonce middleware, the CSRF block with both `Config` hooks, three rules quoting the design note, `TestMutationNeedsCSRFToken`, the paragraph for hosts outside appkit | all three Go blocks compile against the published tags (row 8) |
| 4 | T04 | `.agents/skills/appshell/SKILL.md` (104 lines, a router) and `skill_refs_test.go` at the repository root (429 lines); fan-out link `~/.config/crush/skills/appshell` | `go test -run TestSkill_ .` exit 0 (`t04-skill-test-run3.log`); born-red twice: 23 failing subtests before the targets existed (`run1`), one wrong link the manager wrote (`run2`); root lint 0 issues (`t04-root-lint.log`) |
| 5 | T05, T06 | five references beside the skill: `css-delivery.md` (129 lines), `templ-toolchain.md` (88), `hosts.md` (86), `guards.md` (95), `verify-and-ux.md` (91) | every link and fragment resolves through the same test; `dprint check` clean |
| 6 | T07 | stack-selection: an `appshell` row under "Server-rendered UI" in `references/capability-map.md` plus one header sentence, `appshell` in the owning-skill list and one new wiring bullet in `SKILL.md`, `appshell` in both one-off enumerations | SKILLS daemon commit `aa9c988`, HEAD `b6ab50c`; the repository's gate `scripts/check-skills.sh` reports no broken link and is red on one unrelated skill (section d 5, `t07-skills-gate.log`) |
| 7 | T08 | `scripts/verify-consumer.sh` gains a repeatable `--allow <import path>` (184 lines; a non-identifier alias exits 2 with the fix); `scripts/_consumer-snippets/appshell.go` holds the Quick start, runtime and guards blocks | old-style call exit 0 with the same two lines (`t08-allow-oldstyle.log`); snippet exit 0 against `appshell@v0.1.0` (`t08-snippet-run4.log`); a broken identifier in a copy exits 1 (`t08-snippet-bornred.log`) |
| 8 | T08 | The recipe is code: the three chapters' Go blocks compile from the published tag with core, security, httputil and go-datastar at their published versions | same logs as row 7 |
| 9 | T08 | The stylesheet gap reproduced, not assumed: `tc css check` passes in both layouts while appshell's classes are missing; a real compile carries `.min-h-48` only with appshell's line (vendored 105226 B with, 104524 B without; synced 126630 B with, 125894 B without) | `t08-css-legs.sh`, `t08-css-legs.log`, `t08-evidence.md` |
| 10 | T09 | `appshell/classinventory_test.go` (138 lines) and `appshell/appshell-classes.txt` (3199 lines, 97638 B, 21 sources, canary at line 3099); commits `4eb4b8684`, `123392ae5` and their neighbours | generate exit 0, verify exit 0, a planted line fails at line 3200 and regeneration restores it (`t09-inventory.log`, `t09-bornred.log`); module suite with `-race` green (`t09-appshell-suite.log`); lint 0 issues (`t09-appshell-lint.log`) |
| 11 | Ledger | `exec/execution-log.md`, one line per item, and `exec/t08-evidence.md`, eight findings that correct the plan | the files |

Owner questions Q1 to Q5 were answered by the plan's own recommendations, as recorded in the ledger before the first dispatch.

## b) PARTIALLY DONE

| # | Task | Works now (evidence) | What is open | Blocker | Effort |
| --- | --- | --- | --- | --- | --- |
| 1 | T10, the `tc` companion inventories (templ-components) | `cmd/tc/css_companion.go` (431 lines: the table, pins, directories, plan, sync, check, the version compare) and `cmd/tc/css.go` (+17 lines: the two call sites, the `isLibraryDirectory` fix, two usage sentences); `go test ./cmd/tc/` exit 0 (`t10-tc-tests-run3.log`); gofmt clean | no test of the new behaviour (six cases planned), no `docs/cli.md` paragraph, no CHANGELOG entry, no twins guard run, no lint, nothing committed, no pull request | none technical; it is uncommitted in a worktree this session created | M |
| 2 | T16, the BuildFlow ask | the file exists: `docs/feedback/outgoing/2026-12-09_buildflow-tc-css-check-and-doctor-steps-ask.md`; the subagent is still revising it (74 tool calls) | the manager's review against the five gates, dprint, indexing | the subagent is running | S |
| 3 | T22, the nextd conformance ask | research done (60 tool calls, nextd's `ui/` and CSS script read) | the file is not on disk yet; then review, dprint, indexing | the subagent is running | S |
| 4 | T12, the appshell v0.1.1 train | the README now names the capability instead of a release ordinal (four passages) | CHANGELOG entries and date, the Install and Release-state lines, the `go doc -all` diff, the tag, the pre-tag gate, `scripts/tag-module.sh`, the integration re-pin, the claims | a decision of the owner (section g 2) | M |
| 5 | The plan's execution log (section 10) | the ledger in the evidence directory has every verdict | the plan file still says "not started" for all 24 tasks | T24 | S |

## c) NOT STARTED

| Task | What is planned | Why not started | Still wanted? |
| --- | --- | --- | --- |
| T11 | the Tailwind compile proof of the companion leg (born-red without the line), then the templ-components pull request and release | waits on T10's tests | yes; the release needs the owner (g 1) |
| T13 | the service template's `views/` on appshell: shell constructor, one page in the frame, regenerated files, `Mount` | waits on the appshell v0.1.1 tag | yes |
| T14 | the template's stylesheet and its two gate legs | waits on T13 | yes |
| T15 | the template's guards, the refused-POST and nonce tests, the timed dogfood probe, the stamp | waits on T14 | yes |
| T17 to T21 | the preset UI leg: design note, config and mount, appkit's contributors, integration test and docs, the v0.2.0 train | the plan orders them after T15 (Q1); T18 also needs the preset route-registry row another session is landing (`integration/endpoints_e2e_test.go` appeared during this run) | yes |
| T23 | living docs: TODO rows, FEATURES, the agent notes, the domain language, the roadmap pointer | after the asks and the tags, per the plan | yes |
| T24 | close-out: verdicts in the plan, errata, CI on the final pushed commit | last | yes |

Six of 24 tasks not started, nine done, the rest partial: behind the plan's own sequence, ahead of its clock for the first tier (the plan budgets 255 minutes for T01 to T04; they took about two hours of wall-clock with four parallel writers).

## d) TOTALLY FUCKED UP

1. **Twelve hours of deferred commits, caused by this session.** From 02:19 `go list ./...` of the root module failed with `scripts/consumer-snippets/appshell.go:11:1: expected 'package', found 'func'`. The daemon's build gate treats that as a tree that does not build and holds every commit. The last commit before was `63ed993ff` at 02:00:17; the next twelve landed at 14:03:50. Affected: this session's README, STACK.md, skill, references and script changes, and another session's `.githooks/pre-push`, `AGENTS.md`, `scripts/check-claims-before-push.sh`, `scripts/lib/golangci.sh` and `integration/endpoints_e2e_test.go`. Severity: no data lost, but twelve hours of two sessions' work existed only in the working tree, and the owner's `git sync` habit could have pushed nothing of it. Root cause: the plan names `scripts/consumer-snippets/` and I followed it. Fixed at 14:00 by moving the file to `scripts/_consumer-snippets/` (the pattern of `docs/recipes/_proxycheck/`, a directory the Go tool ignores); `go list ./...` exit 0 afterwards; the daemon resumed three minutes later. The plan still names the old path (section f 15).
2. **Nine and a half idle hours after a provider limit.** Three subagents failed at 03:05 with "Usage limit reached for 5 hour"; the reset was 11:30:17. The manager had no wake-up and ended its turn. Mitigation for the rest of the train: a background `sleep` job that wakes the session at the reset.
3. **A companion file that did not compile.** `css_companion.go` arrived with three calls whose signatures did not exist as used (`strings.Cut` read as two values, `strings.SplitSeq` ranged with two variables). The first test run failed (`t10-tc-tests-run1.log`); the manager fixed two lines and the second run was green. No further damage: nothing was committed or published.
4. **The plan's fact F5 is wrong twice.** `Nonce: security.NonceFromContext` does not compile (the hook takes a request, the reader a context), and `CSRFHeaders: httputil.CSRFTokenHXHeaders` compiles but returns a whole attribute where the shell wants the attribute's value. A third rule was missing: pages must pass the CSRF middleware through `Config.Wrap`, or they render no token. The README has the right wiring; the plan's sections 1 and 7 still carry the wrong one-liners.
5. **The SKILLS repository's quality gate is red.** `scripts/check-skills.sh` fails on `go-release`: its SKILL.md is 508 lines against a limit of 500. Not touched by this plan, not fixed here. Its cost: the gate cannot certify any change to that repository until someone trims that skill.
6. **A pre-existing docs-gates failure.** `docs-gates freshness .` (default mode) exited 1 during the planning part on one carried-over item of the 2026-12-08 19:35 report. Unchanged, unfixed.
7. **The root module's suite was red by design for about forty minutes** (the link test existed before its targets): unpushed, so no harm, but a push by another session in that window would have shipped it.

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Fix |
| --- | --- | --- | --- |
| 1 | A non-compiling Go file anywhere inside a module tree stops every commit in the repository | twelve hours here | write the rule into the agent notes: snippets live in a directory the Go tool ignores (`_` prefix or a `//go:build ignore` file); run `go list ./...` after creating a `.go` file |
| 2 | Subagents may not build, so compile errors surface only at the manager's run | one fix loop per non-trivial Go file | keep the rule (the box cannot take four builders) but make the manager's first action after every Go delivery a `go build` of that package, before any dependent is dispatched |
| 3 | No wake-up on a provider limit | nine and a half hours | on a usage-limit failure, start a background job that sleeps until the reset and resumes the failed agents |
| 4 | Link depth was stated once for two different file locations | three files written wrong, one wrong edit by the manager, all caught by the test | prompts state the depth per file, or say "the link test is the judge; run nothing" and let the test drive the fix |
| 5 | A file that stays modified across two status reads was read as the daemon's cadence | the stall went unnoticed for eleven hours | treat an unmodified `git log` across two checks as a stall and look for a build break |
| 6 | The plan was followed where it was wrong | one incident (d 1), one wrong path | a manager reads a plan's paths against the repository's rules before dispatching them |
| 7 | The three asks of this plan are drafted but nobody is named to file them | they can age in the directory | the owner files (g 2), or names the sessions that own BuildFlow and nextd |
| 8 | The skill's description has never been tested against a real request | the first tier's whole value rests on it triggering | one eval with the phrases of its description (section f 22) |

## f) Next tasks

Ranked by impact. The first twelve finish the plan; the rest are what this run surfaced.

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | T10: write `cmd/tc/css_companion_test.go` with the six cases (companion absent, present, drifted; both layouts), plus the mixed case (an entry that scans only appshell's vendor tree) | Critical | M | Feature |
| 2 | T10: the companion paragraph and an example output in templ-components `docs/cli.md`; state that `tc init` cannot scaffold a foreign module's file | High | S | Documentation |
| 3 | T10: the CHANGELOG `[Unreleased]` entry, the twins guard `scripts/check-tc-sources-sync.sh` of that repository, lint of `./cmd/...`, one commit on `feat/tc-css-companion-inventories` | Critical | S | Quality |
| 4 | T11: `cmd/tc/css_companion_tailwind_test.go`: a scratch consumer requiring both modules, the synced layout, the real Tailwind binary, `.min-h-48` asserted present, absent without the companion line | Critical | M | Feature |
| 5 | T11: pull request, CI green, merge by the repository's rule, then the release (owner decision, g 1) | Critical | M | Feature |
| 6 | T12: CHANGELOG `[0.1.1]` entries (the three chapters, the class inventory and its test, the skill) and the date; the README Install and Release-state lines | Critical | S | Documentation |
| 7 | T12: the `go doc -all` diff from v0.1.0 (must be empty), the annotated tag, `scripts/pre-tag-checks.sh appshell/v0.1.1`, `scripts/tag-module.sh` (owner decision, g 2) | Critical | M | Feature |
| 8 | T12: integration re-pin to appshell v0.1.1 with the `documentedPins` fixture, then FEATURES, the agent notes' latest-version sentence and the module inventory, claims after the tag | High | S | Documentation |
| 9 | T13: the template pins appshell v0.1.1, `views/shell.go` with one page in the frame, `hello.templ` replaced, generated files regenerated, `views.Mount(svc)` without an error | High | M | Feature |
| 10 | T14: the template's stylesheet entry, the synced library files, the compiled and embedded artifact served with a fingerprinted URL, `tc css check` and the compile drift leg in the gate, born-red without appshell's line | High | M | Feature |
| 11 | T15: the template's nonce, CSP and CSRF wiring, the refused-POST and nonce tests, `tc lint` as a gate leg, the README rewrite, the timed dogfood probe (SC3 and SC4), the stamp bump | High | M | Feature |
| 12 | T17 to T21: the preset UI leg (design note first; confirm the preset route-registry row has landed before T18) | High | L | Feature |
| 13 | Write the no-snippet-in-a-module-tree rule and the daemon-stall lesson into the agent notes (under the 220 line cap) | High | S | Documentation |
| 14 | T23: land the TODO rows this plan opens, each pre-flighted with `docs-gates freshness . --pre-flight` | Medium | S | Documentation |
| 15 | T24: the plan's section 10 verdicts and section 11 errata (the two wrong one-liners of F5, the `Config.Wrap` rule, the snippet path, the release ordinal, the three design-note citations by section) | Medium | S | Documentation |
| 16 | Push master, then read CI on the final pushed commit: the skill directory and the root test file ride the root matrix; expect the designed `ci-preflight` red | High | S | Quality |
| 17 | Review the BuildFlow ask when its subagent reports; dprint; index it | Medium | S | Documentation |
| 18 | Review the nextd ask when its subagent reports; dprint; index it | Medium | S | Documentation |
| 19 | Trim the three remaining near-duplicates between "Policies" and "Runtime and assets" in the appshell README (the self-host sentence, the partial-carries-no-script sentence, the `Nonced` sentence) | Low | S | Documentation |
| 20 | When the `tc` release carries the companion inventories: drop the "until your `tc` carries" caveats from the README, the skill and `css-delivery.md` | Medium | S | Documentation |
| 21 | An integration test that mounts a shell through the README recipe on a core `Service` (the snippet proves the types; this would prove the document) | Medium | M | Quality |
| 22 | One eval of the skill: a fresh agent session asked "add a web UI" in a scratch service must load the skill and reach a styled page | High | M | Quality |
| 23 | Route the SKILLS gate red (the `go-release` skill at 508 lines) to that repository's owner | Low | S | Cleanup |
| 24 | The carried-over docs-gates item of the 2026-12-08 19:35 report | Low | S | Cleanup |
| 25 | `scripts/verify-consumer.sh` header: name `scripts/_consumer-snippets/` as the place snippets live and why the underscore matters | Low | S | Documentation |
| 26 | The confirm-dialog gap: an ask to templ-components once a second project needs a confirmation that is not a delete (plan section 9.2) | Low | S | Feature |
| 27 | A templ lockstep policy ask to templ-components (`tc doctor` naming a Tailwind minor) on the next templ bump | Low | S | Feature |
| 28 | The two-server READY ordering documented in go-daemon, after nextd's UI lands | Low | S | Documentation |
| 29 | A one-call nonce and CSP chain in `security` on its second consumer | Low | M | Feature |
| 30 | appshell's five PROPOSED contract rows: nothing until the first migration needs one (then note v5 and v0.2.0) | Low | S | Feature |
| 31 | Write the appshell v1 trigger into the agent notes (two migrations on appshell, two tags without a contract change) | Low | S | Documentation |
| 32 | Add "class inventory" and "companion inventory" to the domain language | Low | S | Documentation |
| 33 | Re-measure the pins in `templ-toolchain.md` on the next templ bump (today: appshell and the library tag at v0.3.1100, the library's working tree at v0.3.1118) | Low | S | Documentation |
| 34 | `stack-selection/scripts/stack-drift-check.sh appshell` after the release, to prove STACK.md still matches the go.mod | Low | S | Quality |
| 35 | The browser-history migration, the first of the appshell migration train (the owner's go) | Medium | L | Feature |
| 36 | The 47 repositories that fail `tc css check` today: a conformance pass after the BuildFlow step lands | Medium | L | Quality |
| 37 | Update this plan's ledger line in `TODO_LIST.md` when the train closes | Low | S | Documentation |
| 38 | Archive this report with a verdict on every item of section f once T12 has shipped | Low | S | Documentation |

## g) Questions

1. **The templ-components release (T11).** Its ritual is one release commit on `master` through `scripts/release.sh`, inside the nix dev shell, cutting SSH-signed tags for the root module and every published sub-module in lockstep; the repository has three other sessions and an integration branch with 26 unreleased commits. I can take the pull request to green. May I merge it and cut `v1.29.0` myself, or do you cut it? I did not try, because a signed all-module tag on the proxy cannot be moved. My recommendation: I merge on green and you cut.
2. **The go-appkit releases (T12 appshell v0.1.1, T21 preset v0.2.0).** I read "get this all done" as the go for tagging and pushing through `scripts/tag-module.sh`. Both are final on the proxy the moment they are pushed. Do you want to read the three README chapters and the skill before v0.1.1 is cut, or do I cut it as soon as the gate is green?
3. **The service template's stylesheet layout (T14).** The plan chose the synced layout: six tracked files, about 1.1 MB per new service, no vendor step before the CSS compile. The library's default is the vendored layout: nothing tracked, but `go mod vendor` must run before every compile and wherever the gate runs. I intend to follow the plan. If you want new services to stay lean, say so and T14 switches.

## How to verify

From the repository root, each redirected to a file and read from it:

- `GOWORK=off GOTOOLCHAIN=go1.27.4 go test -run 'TestSkill_' -count=1 .`
- `cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`
- `scripts/verify-consumer.sh github.com/larsartmann/go-appkit/appshell@v0.1.0 scripts/_consumer-snippets/appshell.go --allow encoding/json --allow github.com/a-h/templ --allow log/slog --allow net/http --allow net/http/httptest --allow testing --allow appkit=github.com/larsartmann/go-appkit --allow github.com/larsartmann/go-appkit/security --allow github.com/larsartmann/httputil --allow datastar=github.com/larsartmann/go-datastar`
- `bash ~/.cache/go-appkit/ui-onramp-2026-12-09/exec/t08-css-legs.sh`
- `cd ~/.cache/worktrees/tc-css-companion && GOWORK=off GOTOOLCHAIN=go1.27.4 GOEXPERIMENT=jsonv2 go test ./cmd/tc/ -count=1`
- `./scripts/check-status-index.sh` and `./scripts/check-routed-destinations.sh` with this file as the argument

Section f is the harvest ground: none of its 38 items is in `TODO_LIST.md` yet.
