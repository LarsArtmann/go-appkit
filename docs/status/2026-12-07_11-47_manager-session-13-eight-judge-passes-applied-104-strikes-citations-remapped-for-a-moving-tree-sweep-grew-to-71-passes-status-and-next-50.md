# Manager session 13 — eight judge passes applied (104 verdicts), citations remapped for a tree that moved under the judges, and the sweep grew to 71 passes

**Verdict (2026-12-07 11:47 CET):** the judge pipeline held under conditions it
was not built for. Eight passes came back complete, every one of their 104
striking verdicts passed the validator and is now inline, and the annotate gate
is CLEAN at 5,015 struck items. What changed since the last report is the
ground: two other sessions rewrote the living docs while the judges were reading
them (a thirteen-tag release wave and two appshell reports), so 64 of the 92
citations into living documents pointed at the wrong line by the time the files
returned; all were remapped by line content before anything was applied. The
sweep is 29 judge passes done and, by a fresh census, 71 to go: the earlier
count of 55 was too low, and three new fifty-item reports entered the tree
overnight. Three gates are red at close and each is a matter of work already
listed: `freshness` (this report and the three from the other sessions carry open
items), `audit-all` at 86 unharvested, `cadence` at 35 unarchived reports against
15. The worst loss of the session is time: three hours blocked in a question form
with four finished judge files waiting, and four passes burnt on a quota estimate
that the window disproved.

**Scope line.** Session window 2026-12-06 19:02 to 2026-12-07 11:47 CET, resumed
once by the owner ("resume all subagents"). HEAD at report time `ea932604d`
(the daemon's 11:37 commit of the four struck reports); one file modified after
it (the table report's number cells, see a6). Eight judge subagents dispatched
read-only on Z.ai at most four at once: four on `glm-5.3-flash` returned clean,
four hit the five-hour usage limit at about 23:38 and returned clean after being
moved to `glm-5.4` at 01:30 with their sessions kept. Verified in this session:
CI run 47678841241 on `70d4174a0` job by job (47 success, 1 skipped, 1 designed
red), `./scripts/pre-tag-checks.sh cqrs/v0.11.0` GREEN on the committed tree,
`buildflow -s file-size-check` and `-s todo-check` with zero findings,
`docs-gates annotate` CLEAN, `docs-gates rows` clean on three of the four judged
reports, `dprint check` on the four reports rc 0, `docs-gates run` 7 of 10 PASS.
NOT verified at close: CI on any commit after `70d4174a0` (the release session
read CI on its own `ad9e1c673`), `scripts/verify-all.sh` on the final tree (last
ALL GREEN 2026-12-06 13:20), BuildFlow beyond the two single steps, the gates on
this report itself (they run right after it is written). The work of the other
two sessions is reported here only where it moved something under mine; it is
theirs and was not touched.

## a) Fully done

- **CI on the pushed tree read.** Run 47678841241 on `70d4174a0`: 49 jobs, 47
  success, `ci-preflight` red by design (the SSH secret), `structure-linter`
  skipped because it rides that job. No real red was waiting.
- **The pre-tag gate ran on the committed tree** and is green for `cqrs/v0.11.0`
  (`PRE-TAG GATE GREEN`, exit 0, no DEFERRED line in the 239-line log). That
  closes the open point of the last report: the tag the daemon pushed without
  hooks passes the gate after the fact.
- **Two BuildFlow single steps, zero findings** (`file-size-check`, `todo-check`).
  Their preflight carries four warnings that are not mine to fix here: a BuildFlow
  binary behind its repo HEAD, a 1.27 GB state database, a lychee exclude wanted
  for `docs/library-analysis/archive`, and a formatter fingerprint drift.
- **Owner decisions collected** (five questions put at 19:19): the pma#358
  comment is approved, the full sweep budget is approved, the proxy-resolution
  pass as the mandatory last step of every integration re-pin is approved; the
  archive standard came back undecided and the ten older upstream drafts as "ask
  again later".
- **Eight judge passes complete.** `2026-11-21_08-54` items 18 to 50,
  `2026-11-23_02-45` items 18 to 50, `2026-11-23_17-32` items 1 to 50 and
  `2026-11-26_12-36` items 1 to 17. The four passes cut by the usage limit were
  resumed on GLM-5.4 with their sessions and search files intact and all four
  finished: the resume recipe is proven four times.
- **104 verdicts applied through the validator:** 65 DONE_EV, 33 ROUTED, 3
  SUPERSEDED, 3 MOOT. The annotate gate is CLEAN afterwards (232 files, 5,015
  struck items, 0 findings); the rows gate is clean on three reports. The
  fourth, `2026-11-26_12-36`, has its section f as a table, which the applier
  could not strike before: it can now, 17 of its 40 rows carry the verdict in
  the text cell with the number cell struck too, and the rows gate counts them
  as struck (it reports the table as incomplete only because rows 18 to 40 are
  still bare).
- **Citations remapped by content, not by offset.** A new audit tool printed
  every citation with the head of the cited line in the snapshot the judge read
  and in the current file; a remap tool then moved each citation to the one line
  that still holds the snapshot's content (63 moves in the final run: +2 in
  `TODO_LIST.md`, +1 in `AGENTS.md`, a reflowed `FEATURES.md`, the status index,
  and +9 in the template checkout's CHANGELOG after the release session's stamp
  commit). Two lines had been rewritten rather than moved and were set by hand
  against the current text.
- **Seven manager overrides, each with its reason in the verdict file.** The
  push-state item (the judge measured git ahead-counts, I re-measured at 23:27
  and recorded it); a fold note and a two-week-old pre-flight catch-up read as
  MOOT; a local fleet govulncheck item closed by the nightly CI leg
  (`.github/workflows/govulncheck.yml:6`); the staged-set check closed by a green
  `./scripts/check-go-tidy-stable.sh integration`; an otel watch item closed by
  the release report's post-push gosum run; one SUPERSEDED turned into HARVEST
  because a later to-do list is not a successor artifact.
- **Tools hardened** (all under the manager cache, outside the repository): the
  applier accepts a successor in another checkout, keeps a foreign report's
  directory in a `repo:` citation, and strikes table rows; new `audit_tsv.py`,
  `remap_tsv.py` (with a snapshot per foreign checkout) and `override_tsv.py`.
- **Two verification records appended** to the 18:35 report (sibling push
  state, tidy-stable subset run on integration).

## b) Partially done

- **The sweep: 29 of 100 judge passes.** 1,364 section f items sit in 35
  unarchived reports; 247 carry a verdict, 1,117 do not. By the census at 11:47
  the remaining passes are 71 (29 reports, 17 items per pass), plus the eight
  unharvested-item prompts over archived reports that must be regenerated.
- **29 HARVEST verdicts are classified but not landed:** 11 in `2026-11-21_08-54`,
  5 in `2026-11-23_02-45`, 13 in `2026-11-23_17-32`. They sort into about twenty
  rows for `TODO_LIST.md` (a four-leg toolchain-belt row, a two-leg
  `check-go-tidy-stable.sh` row, one cross-repo row for the crush-config lessons
  file, and single rows for the rest) and four one-line changes I can make
  directly (README pointer to the module inventory, the listener E2E row in
  `docs/agents/module-details.md`, a templ-components leg in the upstream
  watchlist row, the policy-record link in the AGENTS Project Type bullet).
- **The pipeline recipe is stale by three tools and one rule.**
  `docs/agents/status-report-judge-pipeline.md` does not yet carry the
  moving-tree rule (snapshot the living documents at dispatch, remap on return)
  or the resume recipe; the tools still live only under the manager cache.

## c) Not started

- **The pma#358 comment** (approved at about 22:20): not drafted, not posted.
- **The proxy-resolution pass as the mandatory last step of the integration
  re-pin** (approved): `scripts/tag-module.sh` and the AGENTS ritual step 6 are
  untouched. The release session found the same script broken for a multi-tag
  wave (its report, section b2), so the change should carry both.
- **The four meta items** (`2026-12-04_01-15` lines 126, 138, 156;
  `2026-11-13_15-40` line 200) and the judge pass over `2026-12-05_13-05`.
- **Nine worker tasks for subagents**, each one file: the `net.ErrClosed`
  assertion in `listener_test.go`, a double-Start guard, the unix E2E on
  `testkit.Serve`, a LogHandler benchmark, the tidy-stable footer and its
  why-sequential comment, the README start-here compile check, the two lessons in
  the crush-config lessons file, a consumer warning in `health/README.md`, the
  pairing matrix in `integration/doc.go`.
- **Stale TODO rows the judges found:** the "Docs-gates hygiene pair" row still
  lists the archive of the 2026-11-07 reports as leg (c) although all six are in
  `docs/status/archived/`, and the watchlist row still calls the cqrs-htmx and
  go-sse hold active although the hold was lifted on 2026-11-29.
- **CI on the commits after `70d4174a0`** (eleven daemon commits and the release
  session's two pushes): not read by me.

## d) Totally fucked up

- **Three hours blocked in the question form.** I asked the five owner questions
  at 19:19 with four judges running and the tool waits for the answer; the
  judges had returned clean files by about 20:15 and nothing was applied until
  22:20. The two best hours of that flash window were spent idle.
- **Four passes burnt on an estimate.** I dispatched the second batch at 22:45
  on "about twenty passes per window". All four died at about 23:38 on the usage
  limit after some twenty tool calls each. That window held eight passes, not
  twenty: the yield is not a pass count and I treated it as one.
- **No snapshot at dispatch.** When the release session rewrote `TODO_LIST.md`,
  `AGENTS.md` and `FEATURES.md` under the judges, I had to rebuild what the
  judges had read from git history; it worked only because the tree was clean at
  both dispatch times. With an uncommitted edit in the tree the citations would
  have been unrecoverable.
- **Tool-call latency ruled the night.** Consecutive commands ran at 01:51,
  05:07 and 11:35: one apply-and-gates command straddled six hours, and the flash
  window that opened at 08:02 sat unused beside it. I batched too little, too
  late.
- **Two defects in my own tools, each caught only by a dry run:** the first
  finalize pass silently reused stale remap files after a shell word-split broke
  the `--foreign` flag (seen only because I grepped for the traceback), and the
  first table strike hit the text cell alone, so the rows gate read seventeen
  PARTIAL rows until the number cells were struck too.
- **`sed -i` on tool files and a verdict file** instead of the edit tool, and a
  python one-liner to repair the table rows: outside the repository, but it is
  the shortcut the release session dinged itself for in the same night.
- **Forgotten until this report:** the pre-flight exception note next to the rule
  in `AGENTS.md`, and the pma#358 comment right after its yes.

## e) What we should improve

- **Apply first, ask later.** A question that blocks the manager must never sit
  between a returned verdict file and its apply; ask between batches.
- **Snapshot, then dispatch.** Copy the living documents into a dated directory
  at every dispatch and remap from that copy on return; never from a remembered
  commit.
- **Stop at the first limit error.** One usage-limit failure in a batch means
  the window is closed: resume on GLM-5.4 (sessions and search files survive)
  or wait; do not send the next flash batch into it.
- **Batch for latency.** One command per step costs up to hours here; validate,
  apply and gate in one command, with every verdict file atomic.
- **Cite rows by their quoted title, not their line,** for every verdict kind:
  `TODO_LIST.md` moves several times a night while three sessions write to it.
- **The sweep loses ground while reports arrive faster than passes.** Three
  fifty-item reports in one night is 9 passes; four parallel judges return about
  8 passes per five-hour flash window.

## f) Up to 50 things to get done next

1. Harvest the 29 HARVEST verdicts: write the candidate rows, run the pre-flight, land them byte-exact, remap citations, strike the items with manager files. <!-- fresh:skip -->
2. Make the four direct changes: README pointer to the module inventory, the listener E2E row in `docs/agents/module-details.md`, the templ-components leg in the upstream watchlist row, the policy-record link in the AGENTS Project Type bullet. <!-- fresh:skip -->
3. Post the mount-namespace evidence as a comment on pma#358 and mark the draft under `docs/feedback/outgoing/` as its duplicate (approved). <!-- fresh:skip -->
4. Make the pure proxy-resolution pass the mandatory last step of every integration re-pin in `scripts/tag-module.sh` and the AGENTS ritual (approved), and record the script's broken multi-tag path found by the release session. <!-- fresh:skip -->
5. Close the approved row above in `TODO_LIST.md` once both halves are in. <!-- fresh:skip -->
6. Strike the four meta items with manager files citing the verification records of the 18:35 report. <!-- fresh:skip -->
7. Judge pass: `2026-11-26_12-36` items 18 to 34 (table rows). <!-- fresh:skip -->
8. Judge pass: `2026-11-26_12-36` items 35 to 40. <!-- fresh:skip -->
9. Judge passes: `2026-11-26_23-42` (45 items) in three chunks. <!-- fresh:skip -->
10. Judge passes: `2026-11-27_05-23` (50) in three chunks. <!-- fresh:skip -->
11. Judge passes: `2026-11-27_11-53` (30) in two chunks. <!-- fresh:skip -->
12. Judge passes: `2026-11-27_22-53` (41) in three chunks. <!-- fresh:skip -->
13. Judge passes: `2026-11-28_04-53` (34) and `2026-11-28_09-05` (33), two each. <!-- fresh:skip -->
14. Judge passes: `2026-11-28_13-58` (23) and `2026-11-28_19-17` (28), two each. <!-- fresh:skip -->
15. Judge passes: `2026-11-29_05-30` (50) in three chunks. <!-- fresh:skip -->
16. Judge passes: `2026-11-29_07-03` (29), `2026-11-29_10-31` (20), `2026-11-29_22-01` (44). <!-- fresh:skip -->
17. Judge passes: `2026-12-02_07-42`, `2026-12-03_12-56`, `2026-12-03_20-33` (50 each). <!-- fresh:skip -->
18. Judge passes: `2026-12-03_20-31` (24 bare), `2026-12-04_05-15` (31), `2026-12-04_14-23` (26). <!-- fresh:skip -->
19. Judge passes: `2026-12-04_05-38` (42), `2026-12-04_17-45` (36), `2026-12-04_21-54` (35). <!-- fresh:skip -->
20. Judge passes: `2026-12-05_13-05` (30), `2026-12-05_20-20` (17), `2026-12-05_21-12` (40), `2026-12-06_08-11` (8). <!-- fresh:skip -->
21. Judge passes over the three reports of the other sessions (`2026-12-07_00-55`, `2026-12-07_02-55`, `2026-12-07_07-02`), after their authors are done with them. <!-- fresh:skip -->
22. A manager disposition for the 46 skip-marked items of the 18:35 report and the 50 of this one. <!-- fresh:skip -->
23. Regenerate the eight unharvested-item prompts over the archived reports and dispatch them. <!-- fresh:skip -->
24. Archive `2026-11-21_08-54` and `2026-11-23_02-45` once their HARVEST items are struck. <!-- fresh:skip -->
25. Dispatch the nine worker tasks of section c, one file each, with an exact verification command per task. <!-- fresh:skip -->
26. Record the LogHandler benchmark in the AGENTS performance baselines under a quiet-run gate. <!-- fresh:skip -->
27. Fix the two stale TODO rows the judges named (the hygiene pair's leg (c), the watchlist's hold wording). <!-- fresh:skip -->
28. Correct the native-query-log plan: its section 9.5 still says T12 is not built while the errata below say it shipped. <!-- fresh:skip -->
29. Copy the seven manager tools to a durable home under `~/.local/share/go-appkit/` with paths derived from the script location. <!-- fresh:skip -->
30. Update `docs/agents/status-report-judge-pipeline.md`: the moving-tree rule, the resume recipe, the three new tools, the table-row shape. <!-- fresh:skip -->
31. Record the deliberate pre-flight exception next to the pre-flight rule in `AGENTS.md`. <!-- fresh:skip -->
32. Add the pointer from the status index guard paragraph to the pipeline recipe. <!-- fresh:skip -->
33. Read CI on every commit after `70d4174a0` and triage anything but the designed red. <!-- fresh:skip -->
34. Run `scripts/verify-all.sh` once on the final tree of this session. <!-- fresh:skip -->
35. Write the judge-dispatch snapshot step into the recipe before the next batch leaves. <!-- fresh:skip -->
36. BuildFlow preflight: decide the lychee exclude for `docs/library-analysis/archive` (fix if the directory exists, otherwise a deliberate non-fix). <!-- fresh:skip -->
37. Clear the build cache of stray root-level scratch files if any survived the 2026-12-06 slip (none seen at 11:47). <!-- fresh:skip -->

## g) Questions (cannot derive)

1. **Archive standard (asked once, undecided):** I recommend yes. May a report
   leave `docs/status/` once every section f item is judged, with sections a to e
   and g left as written, or must the narrative sections be struck too?
2. **Judge model between flash windows:** when the flash usage limit closes a
   window, should judges run on GLM-5.4 (faster, but it draws on the same quota
   this manager session runs on) or should the sweep wait for the next flash
   window?
3. **The ten older upstream drafts** under `docs/feedback/outgoing/` (you said
   ask again later): may I re-verify each premise at source and put them to you
   in batches of five, starting with the five docs-gates notes?

---

- Session closed at `ea932604d` (daemon commit); waiting for instructions.

## Verification records (2026-12-06 and 2026-12-07, commands run by the manager)

- CI on `70d4174a0` at 19:04: `gh run view 47678841241 --repo LarsArtmann/go-appkit --json status,conclusion,createdAt,headSha,jobs`: completed, failure, 49 jobs (47 success, `ci-preflight` failure, `structure-linter` skipped), created 2026-12-06T17:23:34Z.
- Pre-tag gate at about 19:20 on the tree at `7c6229976`: `./scripts/pre-tag-checks.sh cqrs/v0.11.0` exits 0, `PRE-TAG GATE GREEN: cqrs/v0.11.0 safe to push`, no DEFERRED line.
- BuildFlow at 19:19: `env -u GOTOOLCHAIN buildflow -s file-size-check --format finding` and `-s todo-check --format finding`, both `"findings": []`, preflight 39 to 40 ok, 3 to 4 warn, 0 fail.
- Citation audit at 01:55 over eight verdict files against `41d63b4d7`: 92 citations into living documents, 64 moved, 28 unchanged; final remap at 05:07 moved 63 (five of them in the template checkout against `3e1746e~1`).
- Push state at 23:27 and tidy-stable subset run at 03:20: recorded in the verification records of `docs/status/2026-12-06_18-35_manager-session-12-judge-pipeline-332-verdicts-15-reports-archived-27-rows-harvested-daemon-recovered-and-pushed-status-and-next-46.md` (lines 263 and 264).
- Apply at 11:35: eight files, `APPLIED 14, 8, 14, 14, 10, 14, 13, 17` verdicts, no PROBLEM line; `docs-gates annotate .` CLEAN (232 files, 5,015 struck, 0 findings); `docs-gates rows` clean on three reports; `dprint check` on the four reports rc 0.
- `docs-gates run .` at 11:40: freshness FAIL, audit-all FAIL (86 unharvested), cadence FAIL (35 unarchived, oldest 24 days), annotate, routing, stub, citations, stamps, vocabulary and agents PASS.
- Census at 11:47 (`strike_census.py`): 35 unarchived reports, 1,364 section f items, 247 struck, 1,117 bare.
