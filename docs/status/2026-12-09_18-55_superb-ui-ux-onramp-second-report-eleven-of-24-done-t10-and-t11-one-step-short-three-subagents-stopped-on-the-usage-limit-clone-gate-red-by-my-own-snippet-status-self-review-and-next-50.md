# The SUPERB UI/UX onramp, second report: eleven of 24 tasks done, T10 and T11 one step short in the templ-components worktree, three subagents stopped on the provider's usage limit, and the clone gate on master red by my own snippet: status, self-review and next 50

- **Date:** 2026-12-09 18:55 CET (the `date` call at 18:52:51; written until 19:05)
- **Session:** the same manager agent as the 14:13 report, interrupted once for length and resumed at 15:03 on the owner's re-sent first request; at 18:24 the owner asked for a status round over all subagents and then for this report
- **Plan of record:** `docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md` (24 tasks, 149 steps). The first report is `docs/status/2026-12-09_14-13_superb-ui-ux-onramp-manager-run-nine-tasks-done-tc-companion-green-in-a-worktree-twelve-hour-daemon-stall-status-and-next-40.md`; this one covers 14:13 to 18:55 and restates the whole plan state.
- **Scope line.** Verified here, each by a command or a file read in this session: every evidence name below is a file under `~/.cache/go-appkit/ui-onramp-2026-12-09/exec/`. go-appkit `master` at `git rev-parse --short HEAD` = `bbf03de44`, equal to `origin/master` since 18:33:13 (the owner's `mr push` sweeps of 16:18 and 18:33 carried every commit of the day; this session pushed nothing). CI run `48363047890` on that tip: 50 jobs, four red, one skipped. NOT verified here: the green jobs of that run beyond their names, the templ-components worktree beyond `go vet ./cmd/tc/`, `go test ./cmd/tc/` and a BuildFlow dry run (no lint, no full suite, no `scripts/ci-repro.sh`, no pull request), lint of any Go file after 14:04 (no Go file of this session changed after that), which Tailwind version the nix lane of templ-components pins (the proof ran on the PATH binary, 4.3.3), the skill's triggering, the three stopped items, nextd itself (read only), and the other session's work (attributed by commit history only).
- **Trees at report time:** go-appkit clean. SKILLS `master` at `b6ab50c`, clean. templ-components: the live checkout untouched by this session (another session's, HEAD `944ade52`); the feature worktree `~/.cache/worktrees/tc-css-companion` on `feat/tc-css-companion-inventories` off `d20c9aab` (still `origin/master` there), five files uncommitted, the package compiles with its tests. No tag moved anywhere.

## Self-review in three answers

1. **What did I forget?** That a tool which is not the Go tool also reads `.go` files. At 14:00 I moved the recipe snippet into an underscore directory to unblock the daemon's build gate and checked only `go list ./...`. The clone gate's tool walks every `.go` file, and its pinned version panics on a file that has no package clause, so master's `art-dupl-gate` has been red since the 16:18 push (section d 1). I also forgot that a clean tree with an empty diff can mean the daemon already committed the work: I told the owner that one subagent had written nothing when its file was committed at 16:43 (d 3). And I miscounted in the first report: eleven tasks were not started, not six.
2. **What could I have done better?** Run every offline guard of a repository after a change that touches what they scan, not only the one that had failed. Run BuildFlow's dry run in templ-components before dispatching anything into it: the 350 line cap on Go files would have shown at 15:05 and not at 16:27, after a test, the docs and the changelog were written around a 431 line file. Read the function under test before writing a test prompt: I sent an expectation the code does not have. Run the proof before the docs that quote it: both doc authors derived example lines from format strings, and one round each was needed after the real output existed. Read a stopped subagent's state from git, not from a diff.
3. **What can still be improved?** The companion code has four open findings from two subagents that reviewed it before they stopped: sync is not all or nothing, one note gives the wrong fix, the vendored check accepts a missing vendor directory, and a "kept" verb would truncate the copy without a write guard. T10 has no test of its own. Five files sit uncommitted in a worktree no daemon watches. The clone gate is red. The plan's execution log still says "not started" for all 24 tasks. The skill has still never been loaded by an agent that was not told to.

## 0. What actually happened (14:13 to 18:55)

- 14:36 to 14:58: the first report indexed; three guards green; a live state read found origin ahead of what the report said (addendum 14:55); the BuildFlow ask reviewed and formatted.
- 15:03: resumed. 15:05 to 15:25: the nextd ask reviewed and formatted; its four duplicate searches run by the manager, all empty.
- 15:15 to 15:17: four subagents dispatched into the templ-components worktree (the T10 test file, the T11 compile-proof test, the CLI doc, the changelog).
- 15:36 to 16:14: the manager's proofs with the worktree's `tc` against the real inventory: the sync, the check and the compile legs, the version-floor legs, every example line of the doc; one installed-binary case found.
- 16:10 to 16:12: README gate sentence corrected, appshell changelog written, the compile-proof test passes on the manager's run.
- 16:27: twins guard green; BuildFlow dry run shows one error, the file size.
- 16:33: daemon commits of another session's route-registry work (four files).
- 16:35 to 16:43: the doc and changelog follow-ups delivered; the agent-notes rule and the script header committed.
- about 16:48: three subagents stop on the provider's five hour limit (one of them after its work was complete).
- 16:18 and 18:33: the owner's pushes put everything on origin.
- 18:24 to 18:27: the status round; all three answers arrived.
- 18:36 to 18:50: CI read; the clone gate's panic reproduced locally and pinned to the snippet.

Counters for this resumed part (15:03 to 18:55): 9 subagents dispatched, 2 follow-up rounds, 3 status requests; 7 delivered a file, 2 wrote nothing; about 2.6 US dollars by the status list. Manager-run commands: about 40, each logged to a file.

## a) FULLY DONE

| # | Task | What is on disk | Verified by |
| --- | --- | --- | --- |
| 1 | T16 | BuildFlow ask, 212 lines, a draft for the owner; manager review, one table formatted | `dprint check` exit 0 (`t16-dprint-check2.log`); two quoted BuildFlow lines re-read at `03ea3676c` and equal; named in the first report's addendum |
| 2 | T22 | nextd conformance ask, 99 lines, three rows (stylesheet differs, guards conformed, templ leg has another shape), with a dated note on the README sentence it quotes | the author's checks (3 rows, no non-ASCII line, `t22-verify.log`); `dprint check` exit 0; the four duplicate searches empty (`t22-gate5-search.log`) |
| 3 | T10 docs | `docs/cli.md`: the companion paragraph and example lines for `tc css sync` and `tc css check`, the `tc init` sentence; 51 added lines | every example line compared with the real output (`t10-real-output.md`, `t10-doc-example-legs.log`) |
| 4 | T10 changelog | templ-components `CHANGELOG.md` `[Unreleased]`: an Added and a Fixed entry, 37 lines | read by the manager against the evidence file |
| 5 | T10 step 7, one leg | twins guard `scripts/check-tc-sources-sync.sh` exit 0 | `t10-twins-and-dryrun.log` |
| 6 | T11 steps 1 to 3 | `cmd/tc/css_companion_tailwind_test.go` (154 lines): a fixture companion, the real `tailwindcss`, a positive leg and a born-red control | PASS in 1.18 s (`t11-proof-test-run1.log`) |
| 7 | T11 step 4 | the proof against the real inventory (the go-appkit working tree through a replace): sync copies 97852 bytes byte-identical under its stamp and prints `@source "./appshell-classes.txt";`; check fails without the line (exit 1) and passes with it (exit 0); compile 125894 bytes without the line and canary absent, 126494 bytes with it and canary present, tailwindcss 4.3.3, 4.4 s cold and 1.0 s warm | `t11-companion-proof.log` |
| 8 | T11, extra legs | at appshell v0.1.0 sync copies nothing and names the upgrade; in the synced layout check fails with the upgrade, in the vendored layout it passes; every finding's real text | `t11-floor-leg.log`, `t11-vendored-floor-leg.log` |
| 9 | T01 follow-up | `appshell/README.md` "The gate": the sentence "passes two layouts and nothing else" replaced by three true sentences (the two layouts, the checkout case with no version check, a link to the never list) | `t01-readme-gate.diff`; `dprint check` exit 0 |
| 10 | T12 preparation | `appshell/CHANGELOG.md` `[Unreleased]`: two entries (the three README chapters and the STACK.md step; the class inventory with its guard and regenerate command), undated | `t12-changelog.diff`; `dprint check` exit 0 |
| 11 | Agent notes | one Gotchas bullet in `AGENTS.md`: a `.go` file that does not compile holds every commit; snippets belong in an ignored directory; read the daemon journal. Daemon commit `777e37a01`; 179 lines under the cap of 220 | the commit; `wc -l` |
| 12 | Script header | `scripts/verify-consumer.sh`: where snippets live and why the underscore matters, plus one usage line. Daemon commit `bbf03de44` | `bash -n` exit 0; shellcheck reports only the old SC1091 note (`f25-verify.log`) |
| 13 | Report and ledger | the first report indexed and corrected by addendum; `exec/execution-log.md` current to 18:50; `exec/t10-real-output.md` | `report-guards-exit.txt`, `report-guards-exit-2.txt` |

## b) PARTIALLY DONE

| # | Task | Works now (evidence) | What is open | Blocker | Effort |
| --- | --- | --- | --- | --- | --- |
| 1 | T10, the `tc` companion inventories | the code (431 lines) proven by the manager against the real inventory; docs; changelog; twins guard green | its own test file (rafael stopped, a plan is in its session); the split under the 350 line cap and the hardening (gunnar stopped, a plan is in its session); four code findings (all-or-nothing sync, a wrong note, the lexical vendored leg, the write guard); lint; the commit on the feature branch | the provider limit; the owner's word | M |
| 2 | T11, the compile proof and the release | steps 1 to 4 done | step 5: the pull request, CI, merge, the release; the branch is uncommitted; the proof ran on 4.3.3 while the repository's pins disagree | the owner (g 3) | M |
| 3 | T12, the appshell v0.1.1 train | the changelog entries exist, undated | the date, the README Install and Release-state lines, the `go doc -all` diff, the tag, the pre-tag gate, `scripts/tag-module.sh`, the integration re-pin, the claims | the owner (g 3) | M |
| 4 | T24, a small part | three plan corrections recorded in the ledger (the "seventy scripts" count, the meaning of drifted, the test prompt) | the plan's section 10 verdicts and section 11 errata | T24 | S |

## c) NOT STARTED

| Task | What is planned | Why not started | Still wanted? |
| --- | --- | --- | --- |
| T13 | the service template's `views/` on appshell | waits on the appshell v0.1.1 tag | yes |
| T14 | the template's stylesheet and its two gate legs | waits on T13 | yes |
| T15 | the template's guards, tests, dogfood probe, stamp | waits on T14 | yes |
| T17 | the preset UI leg design note | the plan orders the leg after T15 | yes |
| T18 | the preset UI leg config and mount | ordered after T15; needs the preset route-registry row, which is the work that turned master's CI red today | yes |
| T19 | appkit's contributors for the preset UI leg | ordered after T15 | yes |
| T20 | the integration test and docs of the preset UI leg | ordered after T15 | yes |
| T21 | the preset v0.2.0 train | last of the leg | yes |
| T23 | living docs and the TODO rows | after the asks and the tags, per the plan | yes |
| T24 | the plan close-out | last | yes |

Eleven of 24 tasks done (T01 to T09, T16, T22), three partial (T10, T11, T12), ten not started. The first report said six not started; that was a miscount of its own table.

## d) TOTALLY FUCKED UP

1. **The clone gate on master is red because of my snippet.** `art-dupl-gate` fails on both pushed tips (runs `48334644851` and `48363047890`). The cause is not a clone: the pinned art-dupl binary (`v0.9.1-0.20261017225421-93432fd910fb`) dereferences a nil parsed file in `syntax/golang.loadModuleTypeAware` and exits 2. The file is `scripts/_consumer-snippets/appshell.go`, the package-less recipe snippet I moved there at 14:00 to unblock the daemon. Proof: `./scripts/check-art-dupl.sh` exits 1 in this checkout (`report2-artdupl-gate.log`); a scratch directory holding only that file panics; a scratch directory with one valid file passes; `scripts/_consumer-snippets` panics; `docs/recipes/_proxycheck`, the older ignored directory, passes (`report2-artdupl-bisect.log`). I checked only `go list ./...` after the move and never ran the gate. Not fixed: the owner said to wait. Two fixes work: one `--exclude-pattern` line in `scripts/check-art-dupl.sh` (the tool takes globs), or a non-Go extension for the snippet. The tool itself should skip a file it cannot parse; that is an upstream ask.
2. **Three subagents stopped on the provider's five hour limit** at about 16:48: rafael (the T10 test file) and gunnar (the split and hardening) with nothing on disk, madeline (the script header) with its work complete. The stated reset is 2026-12-10 00:23:38. I set a wake-up timer only at 18:24, after the owner's prompt, the second time this day a limit cost hours.
3. **I told the owner a finished item was empty.** At 18:24 I reported the script header as "nothing written": the tree was clean and the diff empty because the daemon had committed it at 16:43. Corrected in the ledger at 18:26 and to the owner at 18:27.
4. **Two errors in the first report.** "Nothing pushed" was wrong by two commits (corrected there at 14:55), and "six of 24 tasks not started" counted its own table wrong: eleven.
5. **A 431 line file in a repository with a 350 line cap.** Found at 16:27 through the BuildFlow dry run, after a test, the docs and the changelog were written around it. The split is now an open item.
6. **A test prompt with a wrong expectation.** I asked for a case in which the check fails on an edited copy under an intact stamp; the check reads the stamp and never the body, by design. The subagent found that by reading and reported it.
7. **Five files uncommitted in the worktree**, which no daemon watches: the companion code, the `css.go` change, the test, the docs, the changelog exist in one directory only.
8. **Master is red on two more jobs that are not this session's.** `fleet-lint`: five lint findings in `example/main.go` and `scripts/probe/main.go`, two in `integration/endpoints_e2e_test.go`; `example-smoke`: the health endpoints of all eight examples never answered within 10 s (`report2-ci-tip-findings.txt`). The four files were changed by daemon commits at 16:33 (`report2-attribution.log`), the route-registry work of another session; at 16:18 the integration test also failed to compile on the same file. Found and attributed, not fixed, not mine to touch.
9. **templ-components' Tailwind pin disagrees.** Its `AGENTS.md` says 4.3.3 for three lanes; the demo Dockerfile and the website workflow pin 4.3.5; the committed CSS banners say v4.3.5; the PATH binary is 4.3.3. Found by the test author, not fixed.
10. **I printed a 27 KB formatter diff into my own context** (`t16-dprint-check.log`), in a session that had already been interrupted once for length.
11. **Pre-existing and unchanged:** the SKILLS gate is red on `go-release` (508 lines against 500), and the docs-gates freshness item carried over from 2026-12-08.

## e) WHAT WE SHOULD IMPROVE

| # | What is suboptimal | Impact | Fix |
| --- | --- | --- | --- |
| 1 | A fix for one tool was checked against that tool only | a red gate on master for two pushes | after any move or rename, run every offline guard of the repository (`scripts/verify-all.sh` or the gate list), not the one that failed |
| 2 | Snippets are `.go` files the Go tool ignores but other tools read | the panic | give snippets a non-Go extension, or exclude their directory from the clone gate, and record it in the agent-notes bullet |
| 3 | BuildFlow's dry run ran last | a late split | make `buildflow --dry-run` the manager's first command in every repository it did not work in yet |
| 4 | Docs were written before the proof | one extra round each | run the tool first, write the evidence file, then dispatch docs that quote it |
| 5 | A test prompt written without reading the function | a wrong case, five findings left to the agent | the manager reads the function under test before it writes the prompt |
| 6 | A stopped subagent's state was read from a diff | one wrong row to the owner | `git log` on the file before saying "nothing written" |
| 7 | Two GLM-5.4 agents at high reasoning and flash agents in one batch | the five hour window emptied at 16:48 | fewer heavy agents per batch; a pure move goes to flash; a timer at the first limit message |
| 8 | Work waits uncommitted in an unwatched worktree | five files in one place | commit to the feature branch as soon as the files pass |
| 9 | Two "failed" subagents delivered a code review | four real findings | keep asking every code-adjacent agent for code doubts in its five-line report |

## f) Next tasks

Ranked by impact. The first eight finish T10 and T11's local part; the rest follow the plan and this report's findings.

| # | Task | Impact | Effort | Category |
| --- | --- | --- | --- | --- |
| 1 | Fix the clone gate: one `--exclude-pattern` line for `scripts/_consumer-snippets/*` in `scripts/check-art-dupl.sh` (or a non-Go extension for the snippet), re-run the gate locally until `OK: no new clone groups`, add the clause to the agent-notes bullet | Critical | S | Quality |
| 2 | Draft the upstream ask to art-dupl: a file that fails to parse must be skipped with a warning, not dereferenced (nil pointer at `typeinfo.go:213` of the pinned commit) | High | S | Documentation |
| 3 | Resume gunnar: the split (check half into `css_companion_check.go`, with `isVendoredCompanionPath`) and the hardening (plain `go list -m` first and `-mod=mod` only on an empty directory, a clear error when `go` is absent, verbs kept, wrote and refreshed with the write guard) | Critical | M | Feature |
| 4 | One code item for rafael's findings: plan the companions before the library files are written (all or nothing), a correct note when the module is at or above the floor and only lacks the file, a failing vendored leg on a missing vendor directory | High | M | Feature |
| 5 | Resume rafael: write `cmd/tc/css_companion_test.go` against the final code | Critical | M | Feature |
| 6 | Manager: `go test ./cmd/tc/`, gofmt, `golangci-lint run ./cmd/...`, the twins guard and a BuildFlow dry run with zero errors; re-run `t11-companion-proof.sh` and `t10-doc-example-legs.sh` after the code changes | Critical | S | Quality |
| 7 | Commit the five files on `feat/tc-css-companion-inventories` by the repository's commit convention | Critical | S | Feature |
| 8 | Run the compile proof also under Tailwind 4.3.5 and record both numbers | Medium | S | Quality |
| 9 | Tell the session that owns the route-registry work: master's `fleet-lint` and `example-smoke` are red on its four files of 16:33 | High | S | Quality |
| 10 | Read CI on the final pushed commit after the clone gate fix; expect the designed `ci-preflight` red only | High | S | Quality |
| 11 | T11 step 5: push the feature branch, open the pull request, take it to green (owner, g 3) | Critical | M | Feature |
| 12 | The templ-components release that carries the companion inventories (owner, g 3) | Critical | M | Feature |
| 13 | T12: date the appshell changelog, the README Install and Release-state lines, the `go doc -all` diff (must be empty) | Critical | S | Documentation |
| 14 | T12: the annotated tag, the pre-tag gate, `scripts/tag-module.sh`, the integration re-pin, then the claims (owner, g 3) | Critical | M | Feature |
| 15 | templ-components: reconcile its Tailwind pin (AGENTS.md against the Dockerfile and the website workflow) or record the difference as deliberate | Medium | S | Documentation |
| 16 | appshell README and the skill's `css-delivery.md`: say that the synced-layout check fails for a companion pinned below v0.1.1 and names the upgrade | Medium | S | Documentation |
| 17 | T13: the service template's `views/` on appshell | High | M | Feature |
| 18 | T14: the template's stylesheet and its gate legs (the plan's default is the synced layout) | High | M | Feature |
| 19 | T15: the template's guards, tests, dogfood probe, stamp | High | M | Feature |
| 20 | T17 to T21: the preset UI leg (the design note first; confirm the route-registry row has landed and is green before T18) | High | L | Feature |
| 21 | T23: the TODO rows this plan opens, each pre-flighted with `docs-gates freshness . --pre-flight` | Medium | S | Documentation |
| 22 | T24: the plan's section 10 verdicts and section 11 errata (the two wrong one-liners of F5, the `Config.Wrap` rule, the snippet path, the "seventy scripts" count, the meaning of drifted, the release ordinal, the 350 line cap, the fixture design of the T11 test) | Medium | S | Documentation |
| 23 | File the two drafted asks (owner): BuildFlow (`2026-12-09_buildflow-tc-css-check-and-doctor-steps-ask.md`) and nextd (`2026-12-09_nextd-webui-conformance-ask.md`); re-run the gate 5 searches right before filing; re-read nextd's first row, the tree moved twice | Medium | S | Documentation |
| 24 | One eval of the `appshell` skill: a fresh agent asked "add a web UI" in a scratch service must load the skill and reach a styled page | High | M | Quality |
| 25 | An integration test that mounts a shell through the README recipe on a core `Service` | Medium | M | Quality |
| 26 | Trim the three near-duplicate sentences between "Policies" and "Runtime and assets" in the appshell README | Low | S | Documentation |
| 27 | Drop the "until your `tc` carries" caveats from the README, the skill and `css-delivery.md` once the templ-components release is out | Medium | S | Documentation |
| 28 | Update the plan's ledger line in `TODO_LIST.md` when the train closes | Low | S | Documentation |
| 29 | Archive the 14:13 report and this one with a verdict on every item of section f once T12 has shipped | Low | S | Documentation |
| 30 | Add "class inventory" and "companion inventory" to `docs/DOMAIN_LANGUAGE.md` | Low | S | Documentation |
| 31 | Write the appshell v1 trigger into the agent notes (two migrations on appshell, two tags without a contract change) | Low | S | Documentation |
| 32 | Re-measure the pins in `templ-toolchain.md` on the next templ bump | Low | S | Documentation |
| 33 | `stack-selection/scripts/stack-drift-check.sh appshell` after the release | Low | S | Quality |
| 34 | Route the SKILLS gate red (the `go-release` skill at 508 lines) to that repository's owner | Low | S | Cleanup |
| 35 | The carried-over docs-gates item of the 2026-12-08 19:35 report | Low | S | Cleanup |
| 36 | The confirm-dialog gap: an ask to templ-components once a second project needs a confirmation that is not a delete | Low | S | Feature |
| 37 | A templ lockstep policy ask to templ-components on the next templ bump | Low | S | Feature |
| 38 | The two-server READY ordering documented in go-daemon, after nextd's UI lands | Low | S | Documentation |
| 39 | A one-call nonce and CSP chain in `security` on its second consumer | Low | M | Feature |
| 40 | appshell's five PROPOSED contract rows: nothing until the first migration needs one | Low | S | Feature |
| 41 | The browser-history migration, the first of the appshell migration train (the owner's go) | Medium | L | Feature |
| 42 | The 47 repositories that fail `tc css check` today: a conformance pass after the BuildFlow step lands | Medium | L | Quality |

## g) Questions

1. **The clone gate.** It is red on master because of my snippet, and I can fix it in one line. May I do that now, and which way: the exclude line in `scripts/check-art-dupl.sh` (my recommendation: one line, nothing else moves), or a non-Go extension for the snippet (which also changes the agent-notes bullet and the script's header)?
2. **The three stopped items.** Resume them on Z.ai now (single small requests got through at 18:25 although the stated reset is 00:23:38), at the reset, or on another provider? I cannot tell from here whether the window is really open.
3. **Release authority.** May I push the templ-components feature branch and open its pull request, and who cuts its release; and may I tag appshell v0.1.1 through the release script once its gate is green, or do you want to read the three README chapters and the skill first?

## How to verify

From the repository root, each redirected to a file and read from it:

- `./scripts/check-art-dupl.sh` (expected today: exit 1 with the panic; after the fix: `OK: no new clone groups`)
- `bash ~/.cache/go-appkit/ui-onramp-2026-12-09/exec/report2-artdupl-bisect.sh` (the snippet directory panics, the two controls pass)
- `gh run view 48363047890 --repo LarsArtmann/go-appkit --json jobs --jq '[.jobs[] | select(.conclusion=="failure") | .name]'`
- `cd ~/.cache/worktrees/tc-css-companion && GOWORK=off GOTOOLCHAIN=go1.27.4 GOEXPERIMENT=jsonv2 go test ./cmd/tc/ -count=1`
- `cd ~/.cache/worktrees/tc-css-companion && bash scripts/check-tc-sources-sync.sh`
- `bash ~/.cache/go-appkit/ui-onramp-2026-12-09/exec/t11-companion-proof.sh`
- `./scripts/check-status-index.sh` and `./scripts/check-routed-destinations.sh` with this file as the argument

Section f is the harvest ground: none of its 42 items is in `TODO_LIST.md` yet.
