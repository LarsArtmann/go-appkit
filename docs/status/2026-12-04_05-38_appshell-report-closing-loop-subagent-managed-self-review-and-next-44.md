# appshell: the 20-31 report's closing loop is done, cost seven hours, and exposed four gaps; nothing built; status and next 44

- **Written:** 2026-12-04 05:38 CET (owner instruction: status now, then wait)
- **Window:** 2026-12-03 21:34 to 2026-12-04 05:27 CET for the work (the closing loop of the 2026-12-03 20-31 report); this report and its own closing loop from 05:38
- **Continues:** `docs/status/archived/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md`; its dated addendum is the record of the loop
- **Plan of record:** `docs/planning/2026-12-03_ui-composition-shell-design-note.md` (v2, unchanged)
- **Owner instruction of this pass:** "get this all done! leverage TARGETED zai/GLM-5.3-flash subagents, to be efficient!", then "you are the manager of sub agents!", then this status request with the instruction to report only on this session's run and what I noticed.

## Scope line

**Verified here** (command and exit status, or file and lines read):

- `git log --since='2026-12-03 21:30'` with commit times: twelve daemon commits from `6e41eb92c` (21:35:46) to `58846664f` (05:27:34). They bound the loop. I have no timestamps of my own for the subagent rounds.
- `git show --stat`: `f8f56dba2` (`docs/status/README.md`, 1 insertion), `993746474` (the same file, 1 line; `git diff -w` prints nothing), `6b53958bc` (`TODO_LIST.md`, 8 insertions, 1 deletion), `c36601bfd` (carries the addendum of the 20-31 report).
- Byte checks at `6b53958bc`: `diff` of `TODO_LIST.md` line 55 and of lines 56 to 62 against the two candidate files: no output.
- The pre-flights of rounds 1 to 4, the scratch-worktree replays and `--land-parity`: their outputs are quoted in the addendum of the 20-31 report. I read the raw logs of the landing round before trashing them.
- `docs-gates run` at 04:46, about 04:55, and at 05:5x after the row annotation: the matrices are below.
- `uptime`: load 55 at 21:34, 136 at 22:02, 357 at 05:41.
- `crush_logs` (the last 100 entries, 04:53 to 05:41): model calls in that window took 30 seconds to 5 minutes.
- `AGENTS.md` line 123 read in full (1823 characters) before I appended to it.
- `annotate.go rows ... --dry-run`, then applied: "annotated 1 rows -> [59] (shape verified)".
- `docs/status/`: 38 unarchived reports and 120 archived ones at 05:41.

**NOT verified here:**

- How long each subagent round took. The bounds come from daemon commits only; the Crush log does not reach back before 04:53.
- The other session's three reports (2026-12-03 20-33, 2026-12-04 01-15, 2026-12-04 05-15). I saw their titles, their index rows and their effect on the gates. I read none of them.
- The landing of this report's five new TODO rows and this report's own guards. They run right after this file lands; the outcome is the dated line under "Repo state at stop".
- CI on origin. I pushed nothing and did not look.
- Anything about the module. No appshell code exists; nothing was built or tested.

Pinned at `git rev-parse --short HEAD` = `58846664f`, taken at 05:41 CET. The tree was not clean at that moment: my `AGENTS.md` edit and the row annotation of this pass were uncommitted, and the other session had its 05-15 report and the index in flight.

## Verdict in one paragraph

**The closing loop the 20-31 report promised is closed, and it cost about seven hours and twenty minutes of wall-clock.** On master through the daemon: the index row (`f8f56dba2`), eight appshell rows in `TODO_LIST.md` with the four owner decisions consolidated into one list (`6b53958bc`), and a dated addendum with errata, a harvest ledger and the guard matrix (`c36601bfd`). Nothing unsafe landed: the first draft of the rows would have turned two unrelated older items unharvested and bound three others by coincidence; three rewording rounds removed all of it, and the last pre-flight was clean. Roughly five and a half of the seven hours went into two simulation rounds that I over-specified, on a box whose load rose from 55 to 357. The loop also found four things the 20-31 report got wrong or left open; two are fixed in this pass and two are rowed. It created one new split brain, the owner decisions now differ between the TODO row and the design note, which is rowed and not fixed. No appshell code exists. The four owner decisions are open, and no work starts before the owner's go.

## What did I forget, what could I have done better, what can I still improve

- **Forgotten:** to record the docs-gates lesson in `AGENTS.md` when I learned it, at about 22:10 (recorded in this pass); that the 20-31 report's §a row 10 claimed its index line as done at 20:31 (annotated in this pass); that §e item 11 of that report, a self-check for the report kit, was never rowed; that consolidating the owner decisions in the TODO row alone leaves the design note §10 behind; to time the subagent rounds; that my closing message accused the 20-31 report of a wrong scratch count when 25 was right at 20:31. Details in d.
- **Better:** take a tool's semantics from its own output; ask for the culprit-token table in the first brief; pre-flight row by row; skip the fifty-per-round explain loops; give every subagent brief a step budget; never glob-trash a namespace I am writing into. Details in d and e.
- **Improve:** align the design note and the brief with the consolidated owner decisions; make the harvest deterministic (explicit citations instead of token overlap, an upstream ask); mechanize the closing loop (index row plus guards as one script); put the subagent-manager lessons where the skills live. Details in e and f.

## Self-review, question by question

| #  | Question                                    | Answer                                                                                                                                                                                                                                                                                                                      |
| -- | ------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | What did you forget?                        | Six things, listed above. Fixed in this pass: the `AGENTS.md` lesson and the false §a row. Rowed: the report-kit self-check (f item 34) and the note §10 alignment with the brief's snapshot line (f items 5 and 6). Corrected here: the wrong scratch-count accusation. Not recoverable: the per-round timings (b item 5). |
| 2  | What is something stupid that we do anyway? | Wording living-doc rows for a token matcher. This loop spent most of its effort choosing words ("today", "moves", "frozen", a file name) so that unrelated old items stay as they were. No reader gains anything from those choices.                                                                                        |
| 3  | What could you have done better?            | The loop itself: token tables before rewording, pre-flight row by row, fewer explain calls, a step budget per brief. Rounds 2 and 3 ran from about 22:50 to after 03:57; a large part of that was avoidable.                                                                                                                |
| 4  | What could you still improve?               | The design record (note §10, the brief), the harvest tooling, the closing-loop script, the lessons for subagent briefs.                                                                                                                                                                                                     |
| 5  | Did you lie to me?                          | No. Two statements of mine were wrong and are corrected here: the closing message's "my earlier count of 25 scratch files was wrong" (25 was right at 20:31; this loop created about 144 more), and the 20-31 report's §a row 10 (struck in this pass).                                                                     |
| 6  | How can we be less stupid?                  | Harvest by substance with a ledger; let the gate read explicit citations; mechanize the closing loop; budget subagent steps under load.                                                                                                                                                                                     |
| 7  | Ghost systems?                              | None in code: no appshell code exists. In the docs, one place is wired but empty: `docs/research/` exists and the design brief's provenance paragraph points at nothing (rowed on 2026-12-03, f item 8).                                                                                                                    |
| 8  | Scope creep?                                | No. The loop stayed inside the six promised steps. The two on-sight fixes of this pass correct my own omissions.                                                                                                                                                                                                            |
| 9  | Did we remove something useful?             | No. The rewritten program row kept every sentence of the old one except its last: the three old gates became four decisions plus the stated default. The 169 scratch files held nothing that is not reproducible.                                                                                                           |
| 10 | Split brains created?                       | Yes, one: the owner decisions. TODO row: four decisions and a default. Design note §10: three gates from before. Brief: mirrors the note. 20-31 report §g: three questions. The row is the superset; note and brief lag (f item 5).                                                                                         |
| 11 | Tests?                                      | No code, so the guards are the tests. All exit 0 on my files; the battery's reds are older items and the other session's in-flight annotation.                                                                                                                                                                              |
| 12 | Did I re-verify inherited claims?           | Yes for the subagents (raw logs, commits, byte diffs) and for the tool's semantics (its own explain output). No for the other session's reports, which I did not read.                                                                                                                                                      |

## a) Fully done

| #  | Item                                                                                   | Evidence                                                                                                                                                                                                                                  |
| -- | -------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | Index row for the 20-31 report, below the newer 20-33 row                              | `f8f56dba2` at 22:03:33; padding in `993746474`; `scripts/check-status-index.sh` exit 0 at 22:07 and again at 04:5x; the row is line 46 now                                                                                               |
| 2  | Program row in `TODO_LIST.md` rewritten: legs spelled out, four owner decisions in one | `6b53958bc` at 04:26:29; byte-identical to its candidate; `--land-parity` OK                                                                                                                                                              |
| 3  | Seven new appshell rows in `TODO_LIST.md` §P2                                          | same commit; `TODO_LIST.md` lines 57 to 64: design closure, de-risking spike, test plan, module-bay extras, two cross-repo asks, scout evidence                                                                                           |
| 4  | Dated addendum on the 20-31 report: errata, harvest ledger, three rounds, guard matrix | `c36601bfd` at 05:11:57; report lines 222 to 269                                                                                                                                                                                          |
| 5  | Guards on the final tree of that loop                                                  | status-index, routed-destinations, `md-go-validator .` (157 valid, 0 errors), `dprint check` on the report and on `TODO_LIST.md`: all exit 0; `docs-gates run` exit 1, red only for older causes (below)                                  |
| 6  | Scratch cleaned                                                                        | 169 files under `/tmp/appshell-*` trashed; `ls` count 0 at 04:55; `git worktree list` shows the main worktree only                                                                                                                        |
| 7  | The 20-31 report's §a row 10 annotated                                                 | this pass: `annotate.go rows ... 10:h:f8f56dba2`, then `dprint fmt`; the annotate gate reports 0 findings in that file; uncommitted when this was written                                                                                 |
| 8  | The docs-gates lesson recorded in `AGENTS.md`                                          | this pass: the docs-gates anatomy bullet, line 123, one line changed; uncommitted when this was written                                                                                                                                   |
| 9  | Harvest of this report's §f: five new rows under the appshell block                    | `TODO_LIST.md` lines 65 to 69, landed on 2026-12-04 at about 06:55; the pre-flight SAFE (its one bind is this report's item 44), `--land-parity` OK, `docs-gates freshness .` FRESH with 0 unharvested; uncommitted when this was written |
| 10 | Index row for this report, as the first data row                                       | `docs/status/README.md` line 42; the raw row in daemon commit `dd3de222b`; dprint then re-padded 42 rows, whitespace only; `scripts/check-status-index.sh` exit 0                                                                         |

## b) Partially done

| # | Item                               | State                                                                    | What is left                                                                        |
| - | ---------------------------------- | ------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| 1 | The closing loop of this report    | This file, its harvest (a item 9) and its index row (a item 10) are done | Final guards and addendum; the outcome is the dated line under "Repo state at stop" |
| 2 | Owner-decision consolidation       | Done in the TODO row (four decisions and a default)                      | The design note §10 and the brief lag behind (f items 5 and 6)                      |
| 3 | The 20-31 report's §e improvements | Eleven of twelve are rowed, are process rules, or are done               | §e item 11, the report-kit self-check, is rowed in this pass (f item 34)            |
| 4 | Timing evidence for the loop       | Bounded by twelve daemon commits                                         | No per-step durations; I did not record them                                        |

## c) Not started

- Everything from the 20-31 report's §c that waits on the owner: the module, the spike, note v3, the migrations, the integration E2E. No appshell code exists.
- The work behind this pass's five new rows (landed, not executed): the note §10 alignment and the brief's snapshot line; the report-kit self-check (SKILLS repo); the status index order fix, the order check and `scripts/report-close.sh`; the docs-gates upstream asks; the subagent-manager rules in crush-config.
- The index order fix (the 2026-11-29 05-30 row sits above the 2026-12-03 rows): noticed at the end of the loop, rowed, not done. The padding drift is gone: this report's index step ran `dprint fmt` on the file.
- A TODO_LIST header paragraph for the appshell routing (every other wave has an "Updated:" line). Not done: it would repeat the rows (e item 11).

## d) Things that went wrong or that I got wrong

1. **The loop took about seven hours and twenty minutes.** First command 21:34; the addendum was committed at 05:11:57. Bounds from commits: round 1 ran from 22:02 to after 22:43, round 2 to after 01:34, round 3 to after 03:57; the landing commit is 04:26:29. Box load went from 55 to 357. Root cause: I specified roughly a hundred tool steps per round for an assurance that fewer steps give, and under that load every step costs minutes. I cannot split the time between subagent steps, my own turns and queueing.
2. **I guessed the culprit tokens.** Round 1 reported three coincidental binds and two would-be drifts. Instead of asking for the `--explain-item` tables, I wrote a menu of five substitutions from reasoning. Four hit the wrong tokens; one hit. Round 2 existed for that alone. Root cause: assumption instead of the tool's output, the class the 20-31 report listed as its §d item 2.
3. **Fifty explain calls per round, twice.** The audit line "0 unharvested for this report" already proved that every item counts as harvested. I asked for per-item verdicts on top, in round 2 and again in round 3.
4. **Two context floods.** A grep for `fresh:skip` over all status reports (56 KB) and a grep that matched every unharvested line of the audit log. Both times the output was in a file and I printed too much of it. The house rule is about truncating; flooding is the mirror mistake.
5. **I trashed my own summary.** `trash /tmp/appshell-*` ran inside a block that was writing `/tmp/appshell-close-summary.txt`. The closing checks had to run a second time.
6. **I accused the 20-31 report wrongly.** My closing message said its count of 25 scratch files was wrong. It was right at 20:31; this loop added about 144.
7. **A new split brain.** I consolidated the owner decisions in the TODO row and left the design note §10 and the brief on the old list, in a loop whose erratum was about that very list. Rowed (f item 5), not fixed: the note's next revision is a rowed step, and I did not want to edit the canonical record piecemeal.
8. **I forgot the memory rule.** The docs-gates lesson was clear at about 22:10 and reached `AGENTS.md` only in this pass.
9. **The 20-31 report's §a row 10 was false when written.** It listed the index line as done at 20:31; the line landed at 22:03. My addendum corrected the fact but did not name the false row. Struck in this pass.
10. **My first subagent brief described the gate from memory.** It happened to be right. The round-1 report then pulled me toward "tokens match across lines", which the explain output contradicts: an item counts as harvested only when one living line carries two of its tokens. I caught that before writing it down.
11. **The index table is not newest-first, and I noticed late.** An earlier session put the 2026-11-29 05-30 row above the 2026-12-03 rows; I inserted below the 20-33 row and saw the disorder only in the final battery. The other session's newest row was committed without table padding, so `dprint check` failed on `docs/status/README.md`. Rowed (f item 41). The padding was fixed as a side effect of this report's index step (dprint re-padded 42 rows); the order is still wrong.
12. **This pass's own five rows were unsafe on the first draft.** A subagent's pre-flight stopped them: three older items would have drifted (`readme.md`, `lesson` and `skill`, each about to reach its eighth living line) and two were bound by coincidence. I reworded twice against the token tables, the second time for `delete` next to `worktree`, which a worktree replay showed as a new bind, and landed directly. That is the trap of d item 2, hit twice more in one session, this time with the tables in hand.
13. **An off-by-one put the five rows below the wrong line.** My insert landed them under the other session's closed cqrs row instead of under the appshell block. The verification diff caught it and I moved them before the daemon committed.
14. **This report's first text said a subagent had landed the rows while it was written.** That was false when written. Corrected in place before delivery and recorded here so the correction stays visible.
15. **I repeated d item 5.** In the cleanup step of this pass `trash /tmp/asr-*` ran inside a block that was writing `/tmp/asr-cleanup.txt`, so it ate its own summary while this report was describing that mistake. I re-verified the cleanup from `/tmp/asrcheck-cleanup.txt`, outside the namespace, and trashed that file too. Nothing else was lost.

## e) What we should improve

1. **Harvest by substance and keep the ledger; treat the token verdict as noise.** The gate counted 0 unharvested for the 20-31 report while 31 of its 50 items were in no living doc.
2. **Ask for the tool's evidence before rewording.** `--explain-item` names the matched tokens; guessing cost one round of about three hours.
3. **Give every subagent brief a step budget.** At box load around 300, a round with a hundred steps costs hours. Ask only for what can change the decision.
4. **Pre-flight row by row.** One batch of nine lines needed three rounds to attribute five problems.
5. **Make the harvest deterministic.** A row already says which §f items it carries; the gate could read that citation instead of matching tokens (f item 42).
6. **Mechanize the closing loop.** Index row plus the guards as one script would have removed most of this session's manual work and both of my index mistakes (f item 44).
7. **One scratch namespace per pass, and never trash a glob that includes an open file.** This pass uses `/tmp/asr-*`.
8. **Read big logs by count and narrow pattern.** Two floods in one session is two too many.
9. **Record a lesson when it is learned.** The rule exists; I broke it for seven hours.
10. **One model, one place, now includes the owner decisions.** The 20-31 report's §e item 6 said it for the data model; I then split the decisions.
11. **A TODO_LIST header paragraph for the appshell routing.** Every other wave adds an "Updated:" line. I did not, because it would repeat the rows; whether the convention is worth the repetition is not mine to settle.
12. **Unchanged:** the archive ritual (38 unarchived reports before this one) and the 100 older unharvested items. Not this topic.

## f) Next 44

Impact: Critical / High / Medium / Low. Effort: S (under 30 minutes) / M (30 minutes to 2 hours) / L (more). Each item says where it lives: "rowed" names the TODO_LIST row that carries it, "new row" is one of the five rows sent to TODO_LIST while this file was written.

**Owner decisions (the "appshell module" row carries them; nothing else starts before the owner's go)**

1. Rule on the module home and name: `github.com/larsartmann/go-appkit/appshell`, or another home or name. Critical, S, Decision. rowed.
2. Rule on the runtime source of truth for htmx and Datastar: the shell embeds its own copy, templ-components' embed becomes the source and is fixed to 2.0.11, or the shell only wires URLs the app gives it. Critical, S, Decision. rowed.
3. Rule on the `adminui` scope for v1: a frame seam in cqrs-htmx now, or v1 without the admin panel. High, S, Decision. rowed.
4. Rule on dnsblockd's script-free public pages: a `Minimal`-audience shell in v1, or a shell with `Runtimes: none`. Medium, S, Decision. rowed.

**Design record**

5. ~~Note v3: add the runtime source of truth for htmx and Datastar and the `adminui` scope for v1 to the design note §10, so that note, TODO row and report agree. High, S, Documentation. new row.~~ done at `1d5622de1`
6. ~~Brief: state on its first screen that it is a dated snapshot of note v2 (2026-12-03), and mark it superseded once v3 lands. Medium, S, Documentation. new row.~~ done at `d3d04c1ad`
7. Note v3: the open-contracts section with the ten contracts (the error contract, per-page middleware and mount composition, href derivation, the lock frame, i18n, the Datastar partial contract, the undefined types, the audience decision, CV's sidebar `hx-boost` claim, how `Mount(svc.Mux)` coexists with setup's catch-all). Critical, M, Feature. rowed: appshell design closure.
8. Persist the six scout reports under `docs/research/`. Medium, S, Documentation. rowed: appshell evidence.

**De-risking spike (throwaway, on copies)**

9. browser-history on a prototype: `Plain` wiring, header-or-query detection, cookie theme, body `hx-headers`. Critical, M, Feature. rowed: appshell de-risking spike.
10. CV's console on the same prototype: `Boost` wiring, sidebar OOB, the `Lock` state. High, M, Feature. rowed.
11. bank-sync on the same prototype: both runtimes, `CarryParams`, `NotSecFetchNavigate`. High, L, Feature. rowed.
12. Write down what the spikes disproved and fold it into the design note. High, S, Documentation. rowed.

**Module v0.1 (after the decisions and the spike)**

13. Module bay for `/appshell`: go.mod requiring templ-components v1.28.0 and go-error-family, LICENSE, standalone `.golangci.yml`, doc.go, README, CHANGELOG. Critical, M, Feature. rowed: appshell module, leg (1).
14. The descriptor types with constructors that reject invalid values: `Page`, `NavEntry`, `Section`, `Access`, `Gate`. Critical, M, Feature. rowed.
15. `Builder` with `Section`, `Gate`, `Page`, `Slot`, `Contribute` and a `Build()` that returns one Rejection listing every problem. Critical, M, Feature. rowed.
16. The `Shell` with `Mount(Router)`, the handler (gate, detect, render), `Frame` and the `Nav` projection. Critical, L, Feature. rowed.
17. The four shell slots (`header-status`, `header-action`, `sidebar-footer`, `tail`) with asset declaration, deduplication and linking. High, M, Feature. rowed.
18. The policies: `Runtimes`, `NavWiring`, `PartialDetector` on `wire.IsHTMX` and `wire.IsDatastar`, `ThemePolicy`, `CSPPosture`, `MobileNav`. Critical, L, Feature. rowed.
19. The request hooks: `Nonce`, `CSRFHeaders` through `PageProps.BodyDataAttrs`, `HeadExtra`, `BodyClass`. High, S, Feature. rowed.
20. The projections: sidebar, mobile nav, command palette, document title. High, M, Feature. rowed.
21. A freeze test pinning the exported API surface of the package. High, S, Quality. rowed.
22. go.work entry, dependabot entry, `docs/MODULE_INVENTORY.md`, a module-details section, `STACK.md` and `stack-drift-check.sh`. High, S, Documentation. rowed: appshell module-bay extras.

**Tests**

23. Golden composition tests, one per policy combination, and `TestPartialsScriptFree` with a test that uses it. Critical, M, Quality. rowed: appshell test plan and module leg (1).
24. Freeze-validation tables: duplicate ID, duplicate pattern, unknown gate, unknown section, invalid icon, nil render. High, S, Quality. rowed: appshell test plan.
25. Active-matching tables: exact, `AlsoActive`, sibling views, trailing slash. Medium, S, Quality. rowed.
26. Handler tests per detector, document against partial, including a history-restore request. High, S, Quality. rowed.
27. Contributor error attribution: the error names the contributor. Medium, S, Quality. rowed.
28. Integration E2E through published tags with `dashboardui` behind `Frame`. High, M, Quality. rowed.

**Integration**

29. The preset leg: `Assemble` and `Mount(svc)` in one call; appkit's own contributors (the health UI page and status pill, the endpoints listing page, the version and metrics pill). High, M, Feature. rowed: appshell module, leg (2).
30. Write down that pages register once and `/endpoints` stays a separate projection. Medium, S, Documentation. rowed: appshell module-bay extras.

**Cross-repo**

31. cqrs-htmx `adminui`: a `Config.Frame` hook in the `LayoutFunc` shape, an exported nav model, asset URLs; draft the ask, file it on the owner's word. High, M, Feature. rowed.
32. templ-components: align the embedded htmx (2.0.10, `layout/embed.go`) with 2.0.11; decide on per-item attributes for `SidebarNavItem`. Medium, S, Bug. rowed: merged into the appshell module row.
33. SKILLS repo: replace `style.border-dashed: true` in the d2 syntax reference with `style.stroke-dash: 3`. Low, S, Bug. rowed.
34. SKILLS repo: a self-check next to `splice-report.sh` that fails on `style=` attributes, dead anchors, placeholders and a "Report Title". Low, S, Quality. new row.

**Fleet migration (one app per step, after v0.1)**

35. browser-history onto the shell: cookie theme, header-or-query detection, body `hx-headers`, palette and title from the registry. Critical, M, Cleanup. rowed: appshell module, leg (3).
36. CV's console onto the shell: `Boost`, sidebar OOB, the `Lock` state. High, M, Cleanup. rowed: appshell module, leg (3).
37. bank-sync onto the shell: both runtimes, `CarryParams`, `NotSecFetchNavigate`, the kiosk body class. High, L, Cleanup. rowed: appshell module, leg (3).
38. dnsblockd onto the shell: the dashboard, and the public block pages as a second shell with no runtimes. Medium, L, Cleanup. rowed: appshell module, leg (3).
39. webphone onto the shell, last: `NoInline`, the preload theme, `PartialSwap`, the `HeadExtra` config meta, i18n. Medium, L, Cleanup. rowed: appshell module, leg (3).

**First tag**

40. The appshell terms in `docs/DOMAIN_LANGUAGE.md`; FEATURES and ROADMAP rows. Low, S, Documentation. rowed: appshell module-bay extras.

**Repo hygiene noticed in this loop**

41. Status index: move the misplaced 2026-11-29 05-30 row, run `dprint fmt docs/status/README.md`, add a newest-first order check to `scripts/check-status-index.sh`. Low, S, Cleanup. new row.
42. docs-gates upstream: let `--dump-items` print per-item verdicts, print the matched tokens on `binds:` and `WOULD-DRIFT` lines, accept an explicit harvest citation on a row. Low, M, Feature. new row.
43. Record the subagent-manager lessons where the skills live (crush-config). Low, S, Documentation. new row.
44. `scripts/report-close.sh`: insert a report's index row and run the index, routed-destinations and docs-gates checks as one matrix. Low, M, Quality. new row.

Harvest state when this file was written: items 5, 6, 34 and 41 to 44 landed in TODO_LIST as five new rows (lines 65 to 69) in this pass; items 1 to 4 and 7 to 40 are carried by the appshell rows landed on 2026-12-04. The gate counts 0 unharvested items for this report.

## g) Questions I can not answer myself

1. **Subagents or direct steps for mechanical documentation work?** Your directive is to use `zai/glm-5.3-flash` subagents and to manage them. Measured: the index-row step took one subagent about fourteen minutes; the pre-flight and landing of eight rows took four rounds and about seven hours of wall-clock at box load 136 to 357. The same commands run from this session in about ten steps. A fifth round on this report's five rows came back UNSAFE and landed nothing; the fix (two rewordings, a worktree check, the landing) took the session three steps. I cannot weigh z.ai cost against wall-clock for you. Should small mechanical steps (an index row, a pre-flight, a landing) run directly, with subagents reserved for reading-heavy or parallel work?
2. **The four appshell decisions (f items 1 to 4), unchanged since the 20-31 report:** module home and name; the runtime source of truth for htmx and Datastar; `adminui` in v1; dnsblockd's public pages. Everything after them waits. Is the queue to stay parked until you rule, or should note v3 and the spike start now on the stated defaults?
3. **Shared files while another session is active.** The other session committed an index row without padding and the index is out of order; no gate caught either. This report's index step fixed the padding as a side effect. The order is still wrong, and I left that row where it is. Do you want a session to fix such drift on sight in a file another session is editing, or should the index wait for its owner? I cannot see how you coordinate concurrent sessions.

## Repo state at stop (2026-12-04 05:5x CET)

- HEAD `58846664f` on `master` at 05:41. Uncommitted by me at that moment: the `AGENTS.md` lesson (one line) and the 20-31 report's row-10 annotation with its table realignment. The auto-commit daemon commits them; I commit nothing.
- The other session had its 2026-12-04 05-15 report and `docs/status/README.md` in flight. I touched neither. Its 2026-12-04 01-15 report carried the annotate gate's 8 findings while it was being annotated.
- `docs-gates run` at about 04:55: freshness PASS, audit-all FAIL (156 reports, 100 unharvested lines, none from an appshell report), annotate FAIL (8 findings, all in the other session's 01-15 report), routing PASS, cadence FAIL (37 unarchived reports, threshold 15), stub, citations, stamps, vocabulary and agents PASS.
- `docs/status/`: 38 unarchived reports before this one; this is the 39th.
- Scratch: this pass writes under `/tmp/asr-*`; it is trashed at the end of this report's closing loop.

### Addendum 2026-12-04 07:20 CET: this report's closing loop (index row, harvest, guards)

This loop took about one hour and forty minutes, from the `date` call at 05:38 to this line, at a box load of about 350. I committed nothing; the auto-commit daemon did.

**Index row.** A subagent inserted it as the first data row of `docs/status/README.md` (line 42). The raw row is in daemon commit `dd3de222b` (06:41:36); its `dprint fmt` then re-padded 42 table rows, whitespace only. `scripts/check-status-index.sh`: exit 0. That formatting step also removed the padding drift that §d item 11 and §g question 3 describe; the order of the table is still wrong.

**Harvest.** The subagent round on the first draft of the five new rows was UNSAFE and landed nothing: three older items would have drifted (`readme.md`, `lesson` and `skill`, each on its seventh living line) and two were bound by coincidence. I reworded twice against the token tables (the second time for `delete` next to `worktree`), replayed the second wording in a scratch worktree (the audit diff showed one verdict change, this report's item 44), pre-flighted in the real tree (SAFE; its one bind is item 44) and landed the rows at `TODO_LIST.md` lines 65 to 69 (`--land-parity` OK at 06:55). My own insert put them one line too low; the verification diff caught it and I moved them under the appshell block. The index step then made one clause of the "status index hygiene" row stale (the padding), so I rewrote that row through a rewrite-mode pre-flight (SAFE; land-parity OK at 07:15).

| §f items   | Disposition             | Living-doc row                                                                                |
| ---------- | ----------------------- | --------------------------------------------------------------------------------------------- |
| 1 to 4     | existing row            | "appshell module", Owner decisions (a) to (d)                                                 |
| 5, 6       | new row                 | "appshell record alignment: note §10 owner decisions and the brief's snapshot line" (line 65) |
| 7          | existing row            | "appshell design closure: note v3 before any code"                                            |
| 8          | existing row            | "appshell evidence: persist the scout reports"                                                |
| 9 to 12    | existing row            | "appshell de-risking spike: throwaway, on copies"                                             |
| 13 to 21   | existing row            | "appshell module", leg (1)                                                                    |
| 22, 30, 40 | existing row            | "appshell module-bay extras, one integration rule, first-tag docs"                            |
| 23 to 28   | existing row            | "appshell test plan beyond the two named tests"; 23 also in the module row's leg (1)          |
| 29         | existing row            | "appshell module", leg (2)                                                                    |
| 31         | existing row            | "appshell cross-repo ask: cqrs-htmx `adminui` frame seam"                                     |
| 32         | existing row, merged    | "appshell module", the cross-repo sentence                                                    |
| 33         | existing row            | "appshell cross-repo ask: d2 syntax reference defect"                                         |
| 34         | new row                 | "appshell cross-repo ask: a self-check for the HTML report kit" (line 66)                     |
| 35 to 39   | existing row            | "appshell module", leg (3)                                                                    |
| 41, 44     | new row, rewritten once | "status index hygiene and a report-close script" (line 67); item 41's padding half is done    |
| 42         | new row                 | "docs-gates upstream asks" (line 68)                                                          |
| 43         | new row                 | "record the subagent-manager rules in the crush-config cross-project notes" (line 69)         |

Every premise re-checked 2026-12-04: `ls -d appshell` fails and nothing has been executed behind the new rows. No item was declined and no `fresh:skip` marker was placed: `docs-gates freshness .` reports this report FRESH with 0 unharvested of 44 items (item 44 was the only unharvested one before the landing), and `--audit-all` lists 0 unharvested lines for either appshell report.

**Corrections made in place before delivery.** §b and the closing line of §f first said a subagent had landed the rows while this file was written; that was false, the round landed nothing. §d item 11, §c and §g question 3 first described the padding of `docs/status/README.md` as an open defect; the index step fixed it.

**Guards at 07:18 CET** (tree: `dd3de222b` plus the uncommitted changes named below): `dprint check` on this report, `TODO_LIST.md`, `AGENTS.md`, `docs/status/README.md` and the 20-31 report: exit 0. `md-go-validator .`: exit 0 (157 valid, 9 skipped, 0 errors). `scripts/check-status-index.sh`: exit 0. `scripts/check-routed-destinations.sh`: exit 0 (0 enforced, 44 files scanned). `docs-gates run`: exit 1. freshness PASS (this report, 0 unharvested); audit-all FAIL (158 reports, 100 unharvested lines, none from an appshell report); annotate FAIL (8 findings, all in the other session's 01-15 report); routing PASS (39 unarchived reports, 0 unrouted rows); cadence FAIL (39 unarchived reports, threshold 15; oldest 27 days, threshold 29); stub, citations, stamps, vocabulary and agents PASS. Nothing in this loop greened or reddened a gate. Uncommitted at 07:18 were the dprint re-pad of the index, the five rows and the rewritten row in `TODO_LIST.md`, and this report's later edits. The `AGENTS.md` lesson and the 20-31 report's row annotation are in `47e872610` (06:19:21); the daemon committed `TODO_LIST.md` with the rows as `69a1cb4e7` (07:23:06) and the index as `69a1cb4e7` (07:23:06).

**Scratch:** the `/tmp/asr-*` files of this pass are trashed.
