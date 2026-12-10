> **Live remainder:** archived 2026-12-10 by the cadence ritual, run by hand because the archive verb counts struck items as open. Every section f item carries an inline verdict judged on {JUDGED} against a line that was read: done with evidence, rejected with a source, or routed to the living row that owns it. Owning sections live in the living docs (TODO_LIST.md, ROADMAP.md).

# Status 2026-12-07 11:34 CET: the appshell release, second session

**Session:** the manager session that landed the appshell module (its first report:
`docs/status/archived/2026-12-06_08-11_appshell-landed-unreleased-lint-zero-twenty-guards-green-first-tag-is-the-owners-act-status-and-next-8.md`).
Active 2026-12-06 21:17 to 21:50 CET and 2026-12-07 01:26 to about 03:30 CET (about 2 h 40 min
of work); paused twice in between (about 3 h 35 min, then about 8 h) by interrupts outside this
session's control.
**Trigger:** owner "commit and release!" (2026-12-06 21:17), then "resume" (2026-12-07 01:26), then
"full status update, right now, then wait" (2026-12-07 11:34).
**Headline:** the owner's word is NOT executed. Zero `appshell/*` tags exist, locally and on
origin, 14 hours after it was given. Master carries the documentation half of the `v0.1.0` train
(written by another session between 02:52 and 04:26, not by this one) and therefore claims a
version that does not exist. This session's only output that master lacks is a verified one-file
fix for the red `templ-fresh` job, and that fix sits in a private clone.

**Outcome (appended 2026-12-07 17:40 CET; verified against `git log`, `git ls-remote --tags origin`,
the push log `~/.cache/go-appkit/who-pushed.log`, proxy.golang.org and the CI run list):** the
release was executed between 12:26 and 17:05 CET, by other hands than this session's, which was
paused from 12:47. The regenerated `appshell/frame_templ.go` reached master at 12:26 (commit
`10138ec1e`; its blob is the one this report's clone held) and `appshell/STACK.md` line 49 at 12:31.
The tag `appshell/v0.1.0` was created at 13:40 CET on commit `345398aa3` and pushed at 13:54; the
proxy serves it (the `.info` answer named that hash at 15:25, and the fresh-consumer proxy check
printed `PASS` at about 15:40), and `docs/MODULE_INVENTORY.md` carries the tag. The integration leg
landed between 14:04 and 15:42: `integration/go.mod` requires the published tag, `documentedPins`
in `integration/pin_drift_test.go` lists it, and `integration/appshell_e2e_test.go` mounts a shell
on a core `Service`. Verified at 17:00 on `05f25db08`: `./scripts/check-go-tidy-stable.sh
integration` exit 0, the integration suite `ok` under `-race`, and
`TestAppshellMountsOnCoreServiceThroughPublishedTags` passes. The TODO row "appshell release
train" was closed at 16:14. CI run `47862015111` on `05f25db08` (pushed 17:05): 47 jobs success,
among them `templ-fresh`, `test (./appshell)`, `test (./integration)`, `proxy-smoke (appshell)`,
`module-doc-claims`, `pin-drift`, `go-tidy-stable` and `fleet-lint`; `ci-preflight` red by design,
`structure-linter` skipped, and `cqrs-lint` failed in its install step on a proxy stream error (a
rerun of the failed jobs was requested at 17:25).

Section f: items 1 to 10 are done, and items 29 to 32 are closed by the errata the reports carry
since 16:50 (the outcome block of the 08:11 report, the answer to question 2 and the formatter
decision in the errata of the 07:02 report, and one reader's-map line in each of the three reports
of 2026-12-07). Items 11 to 28 were not touched after this report and stand as written. Section g:
question 1 is answered by the tag, question 2 by the push log (another session cut it), question 3
is still open (the repository stays tag-only; `gh release list` was empty at 15:25). Reader's map:
the 02:55 report holds the verdict and the documentation half of the train, the 07:02 report the
train on origin ahead of its tag, and this report the second session's status with the fix and the
formatter probes. Since the owner's "get this all done" this session wrote only those errata blocks
and the `[Unreleased]` scaffold of `appshell/CHANGELOG.md` (daemon commits of 17:14 and later); the
private clone, the compile proof and the formatter probes were trashed at 17:18, and `logs/` and
`logs/patches/` stay as the evidence.

**Addendum (appended 2026-12-08 00:20 CET; the owner's "get this all done" of the evening, after
two more pauses; every line below rests on a command this session ran, logs under
`~/.cache/go-appkit/appshell-release-2026-12-06/logs/execute/`):** section f items 11, 14, 15,
20, 21, 22, 25, 26, 27 and 31 are done, some by another session (16: `check-claims-before-push.sh`
in the pre-push hook; 20: the clock step in the agent notes; 25 and 27: `check-templ-fresh.sh`
in `verify-all.sh` and the gate; 26: its docs-gates record). The outcome block's sentence "items
11 to 28 were not touched" held at 17:40 only.

- Templ hygiene (items 15 and 31). The two formatter versions disagree on one construct: a doc
  comment directly above a `templ` declaration that follows a multi-line `const`. The pinned
  formatter's shape is the one both keep (`templ fmt -fail` of the machine CLI v0.3.1123 and of
  `templ@v0.3.1100` both exit 0 in `appshell/`), so `navlist.templ` and `views.templ` took it (one
  comment each) and the two generated files were regenerated with the pinned generator: module
  suite `ok` under `-race`, lint 0 issues, goldens untouched. The recipe reads "format, then
  regenerate" in `appshell/README.md`, the agent notes and `docs/agents/module-details.md`.
- The format leg in both twins of the check: CI's `templ-fresh` job runs `fmt -fail` before it
  regenerates, and so does `scripts/check-templ-fresh.sh`; its `--self-test` proves a green leg and
  two born-red legs (a stale file, a space-indented element). A first sample for the third leg (a
  comment after a single-line const) was accepted by the pinned formatter and proved nothing; the
  probe run `fmtprobe2-samples.txt` replaced it.
- The push order (item 14). `scripts/tag-module.sh` pushes the tags, waits
  (`scripts/wait-for-proxy.sh`, new: the proxy forced, a throwaway module cache, a self-test with
  a published version and a version that exists nowhere) and pushes master last. The tag-to-module
  grammar was run against all 93 local tags: the proxy serves 92, and the one it does not serve is
  the known `docs@v0.2.0` ghost (the module lived under `docs-mod/` at that tag). The push-order
  prose of `scripts/pre-tag-checks.sh` and `scripts/check-push-order.sh` follows. Another session
  added a `--skip-proxy-pass` flag and its header text after 23:30 and went idle before the use;
  this session completed it on 2026-12-08 (the proxy-resolution pass
  `check-gosum-canonical.sh integration` runs between the wait and the master push; `bash -n`,
  `shellcheck -x` and the grammar test are green; the pass itself was not exercised live).
- CI run `48039783978` on `a866507ab` (pushed 2026-12-08 11:26 CET): 48 jobs success, among them
  `templ-fresh` with its new format step, `art-dupl-gate`, `test (./appshell)`,
  `test (./integration)`, `proxy-smoke (appshell)`, `module-doc-claims`, `pin-drift`,
  `go-tidy-stable`, `fleet-lint`, `cqrs-lint` and `example-smoke`; `ci-preflight` red by design,
  `structure-linter` skipped.
- `scripts/check-art-dupl.sh` runs the commit CI pins through `go run`, never a binary from PATH.
  The first full gate run of the evening failed at art-dupl because `~/go/bin` carries v0.7.2,
  which reports a group the pinned version does not; with the pinned version the tree has no new
  clone group and no re-baseline was needed.
- Recorded verdicts on the tree after the tag: `./scripts/pre-tag-checks.sh appshell/v0.1.0`
  GREEN at 23:43 on `5a9697d0e` (every guard, gosum-canonical over 16 modules included);
  `./scripts/verify-all.sh appshell` ALL GREEN; `check-structure-linter.sh` 0 findings;
  `docs-gates annotate .` CLEAN (234 files, 5015 struck items); pkg.go.dev lists `v0.1.0`
  (item 11; its `/fetch/` endpoint answered 404 at about 17:45).
- Routed: one P2 row for Dependabot's #120 and #126 (pre-flighted SAFE, landed byte-exact).

Still open: item 12 is a habit, and the agent notes carry its mechanical net since the other
session's claims guard; items 18 and 19 are owner decisions and sit in the P2 row "appshell after
the first tag". Three subagents of the evening died on the dispatch service's five-hour usage
wall (reset 2026-12-08 04:04); their edits had landed, and this session verified and completed
them itself, with the format sample and the target validation of the new scripts fixed on the way.

## Scope

**Verified here (command and result, 2026-12-07):**

- `git tag -l 'appshell/*'` and `git ls-remote --tags origin 'appshell/*'` at 11:34 and at 12:18:
  both empty.
- `./scripts/check-features-claims.sh` in the repository at 11:48: exit 1, "FEATURES claims
  appshell v0.1.0 but no tags match appshell/v*".
- `./scripts/check-pin-drift.sh` at 11:48: exit 1, "appshell: AGENTS claims v0.1.0 but no tags
  match appshell/v* (claim ahead of a tag that does not exist)". `./scripts/module-inventory.sh
  --check` at 11:48: exit 0 (15 rows).
- CI run `47695944491` on `7c6229976` (2026-12-06 20:10 UTC), job list read at 21:20: 49 jobs,
  47 success, 1 failure (`ci-preflight`, the designed red), 1 skipped (`structure-linter`). The
  first live runs of `test (./appshell)`, `templ-fresh`, `art-dupl-gate` and `fleet-lint` were
  all `success`. That closes the "NOT verified: CI" gap of this session's first report.
- CI run `47722502443` on `565915794` (2026-12-07 00:27 UTC), job list and the `templ-fresh` log
  read at 01:45: 49 jobs, 46 success, 2 failures (`templ-fresh`, `ci-preflight`), 1 skipped. The
  failing step is `git diff --exit-code --stat -- appshell/` with one line:
  `appshell/frame_templ.go | 12 +++++-------`.
- In a private clone of `f871ef60c`: the pinned generator
  (`go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate`, `GOWORK=off
  GOTOOLCHAIN=go1.27.4`) rewrites exactly one of the five `*_templ.go` files, 12 lines (the
  import block and four `templ.Error` line and column positions); a second run changes nothing
  (sha256 equal). On that output: `go build`, `go vet` and `go test ./... -race -count=1` exit 0
  (`ok` for both packages, 3.241 s and 1.037 s, goldens untouched, no `-update`);
  `golangci-lint run ./... --max-same-issues 0 --max-issues-per-linter 0`: 0 issues;
  `./scripts/check-art-dupl.sh` and `./scripts/check-response-drain.sh`: exit 0. Committed there
  through the installed pre-commit hook as `c1490f31c` ("fix(appshell): regenerate
  frame_templ.go after a daemon reformat"; the hook's `check-touched-modules` built and vetted
  appshell: OK).
- Formatter probes on scratch copies (12:00 to 12:05): `templ fmt` of the machine CLI (v0.3.1123)
  run on `frame.templ` as it was BEFORE daemon commit `e88e9e375` produces byte for byte the
  committed form; the pinned generator's own `templ fmt` (v0.3.1100) on that same old file also
  produces the committed form; both formatters leave the committed form unchanged. On the five
  templates as committed, the machine formatter changes nothing (`fmt -fail` exit 0) and the
  pinned one would change two (a tab and a blank line before the comment above
  `triggerButton` in `navlist.templ` and above `optional` in `views.templ`).
- A scratch module requiring core `v0.14.0` from the module cache with a `replace` to the clone's
  `appshell` compiles `var _ appshell.Router = (*appkit.Service)(nil)` (`go build` and `go vet`
  exit 0).
- The design note at `f871ef60c` (revision v4.2 at that time), section 11.3 "Status at v4" and
  section 11.5, read at 02:00: the ten REQUIRED rows of the scope table are applied to the
  section 4.2 code block since v4; the five PROPOSED rows are not in it. Master's note is at
  v4.3 since the other session's train (its report says record-only; I did not re-read v4.3).
- `git diff --stat f871ef60c..5a0fe9f36 -- appshell/`: only `appshell/CHANGELOG.md` and
  `appshell/README.md` changed on master since my clone's base; `appshell/frame_templ.go` was
  last changed at `70d4174a0` (2026-12-06 14:43) and `appshell/frame.templ` at `e88e9e375`
  (2026-12-07 01:05). So master's generated file is still the stale one.
- `appshell/CHANGELOG.md` on master has one heading, `## [0.1.0] - 2026-12-07`, and no
  `[Unreleased]` section. `appshell/STACK.md` line 49 on master still says "no tag exists yet:
  require a commit until the first tag". The `proxy-smoke` matrix in `.github/workflows/ci.yml`
  has 15 entries and its comment says "fourteen released modules".

**NOT verified here, and why:**

- Nothing was tagged, gated, pushed or proxied. `./scripts/pre-tag-checks.sh` ran in no tree.
- The seven release-prep edits in my clone never ran through dprint, `md-go-validator`,
  `docs-gates` or any guard: they are uncommitted and, since master received the same train from
  another session, superseded. Nobody should merge them as they are (one sentence in them states
  a wrong cause, see d5).
- The fix was proven in the clone at `c1490f31c`, not on master's current tree. It applies
  unchanged (`frame.templ` is identical on both), but I did not run appshell's suite on master
  with the file.
- CI job details of the runs after `47722502443` (`47736185223`, `47742550126`) were not read by
  me; I saw `failure` in the run list only. The names `module-doc-claims`, `pin-drift` and
  `proxy-smoke (appshell)` for those reds come from the other session's 07:02 report.
- Which program invoked the formatter inside the daemon's chain: the FORMAT is proven to be
  `templ fmt` output (probe above); that the daemon's BuildFlow step is the caller is an
  inference from the agent notes, not a measurement.
- `./scripts/verify-all.sh`, `docs-gates` (freshness, annotate, audit-all) and a structure-lint
  run were not run in this window. The owner asked for a report, so the HARVEST of section f
  into `TODO_LIST.md` was not started either.
- The claims of the other sessions' reports are theirs. I read the 00:55 report in full, the
  07:02 report up to its section e (lines 1 to 110), and of the 02:55 report only its index row;
  I re-verified only what the list above names.

HEAD at report time: `git rev-parse --short HEAD` printed `9520a8833` (12:18 CET; local master is
11 commits ahead of `origin/master` `fcfd161dd`; the tree has a live daemon and at least two
other writers, so this sha is a snapshot).

## 0. What actually happened

1. 21:17 (2026-12-06): the owner wrote "commit and release!". State found: the daemon had
   committed and pushed the whole tree by itself (four auto-commits, `70d4174a0` to
   `7c6229976`), tree clean, HEAD equal to origin. So the "commit" half was already done, and CI
   on that commit was green apart from the designed red. The open act was the first tag.
2. 21:17 to 21:50: I read the release recipe, the gate scripts and every document that carries
   the word "unreleased" for appshell. I made no edit. Then the session was paused.
3. 01:26 (2026-12-07): "resume". The tree had moved: another session had cut thirteen tags at
   00:14 (core `v0.14.0` and twelve satellites) and held appshell back in its 00:55 report, with
   a reason I checked and found stale (see a8). `templ-fresh` was red on master.
4. 01:57 to 03:15: I built a private clone (so that no half-finished tag could be pushed by the
   daemon), regenerated the stale file there, proved it, and committed the fix in the clone.
5. 03:15 to about 03:30: I edited seven release-prep files in the clone. Then the session was
   paused again. I had not looked at master since 02:10; in the same minutes another session
   applied the same documentation train to the live tree, where the daemon committed it and
   `git sync` pushed it (its 07:02 report, items 2 and 3).
6. 11:34: "full status update, right now, then wait". Master now claims `appshell v0.1.0` in
   `FEATURES.md`, `AGENTS.md`, `appshell/README.md`, `appshell/CHANGELOG.md` and the
   `proxy-smoke` row; no tag exists; two claim guards are red when run by hand, and
   `templ-fresh` is still red because the regenerated file exists only in my clone.

## a) FULLY DONE

1. The "commit and push" act of my first report's section g is closed, by the daemon: the tree
   it described as uncommitted is on origin since 2026-12-06 20:45 (`7c6229976`).
2. The first live CI verdicts for the module's new jobs, read from run `47695944491`:
   `test (./appshell)`, `templ-fresh`, `art-dupl-gate`, `fleet-lint`: success.
3. The `templ-fresh` root cause, from the job log and `git show e88e9e375`: daemon commit
   `e88e9e375` (2026-12-07 01:05:45) rewrote `appshell/frame.templ` (+6/−12) and did not touch
   `appshell/frame_templ.go`.
4. The fix, proven in the clone: `appshell/frame_templ.go` regenerated with the pinned generator;
   suite, goldens, lint, art-dupl and response-drain green on it; commit `c1490f31c` in the clone
   at `/home/lars/.cache/go-appkit/appshell-release-2026-12-06/repo`. A copy of the regenerated
   file and the commit as a patch are outside the clone under
   `/home/lars/.cache/go-appkit/appshell-release-2026-12-06/logs/patches/` (sha256 of the file
   `afb17d6f4efa63ea1d55b40693723bc4efb1d5e7b9ff7dae60fd4818adfbfe47`).
5. Which formatter wrote the committed template, and that the two templ formatter versions do
   not disagree on it (the probe in the scope list). The rewrite was a legitimate format of a
   template that had been committed unformatted; only the regeneration was missing.
6. A compile proof that a core `Service` of `v0.14.0` satisfies `appshell.Router`, so the
   module README's statement "`shell.Mount(svc)` mounts straight onto a core service" (now on
   master) is backed by a build and not by reading alone.
7. The release mechanics, read from the scripts (findings in e3, e4, e5): the pre-commit hook
   runs `./scripts/check-features-claims.sh` as a fatal guard; `./scripts/module-inventory.sh`
   prints a first tag as a local-only newest tag; `./scripts/tag-module.sh` refuses a second
   tag and pushes master and the tag in one command.
8. The other session's hold reason, checked at the source: its 00:55 report (line 32 and
   question 3) read design note section 11.3 as "the contract changes must land in section 4
   (v5) before an API is frozen by a tag". The note's own "Status at v4" paragraph says the ten
   REQUIRED rows are applied since v4. Its 02:55 report reached the same verdict.

## b) PARTIALLY DONE

1. **The release of `appshell/v0.1.0`.** Done: the module is on master and on origin; the
   documentation half of the train is on master (CHANGELOG dated 2026-12-07, README, FEATURES
   claim, AGENTS claim, capability map, roadmap, proxy-smoke row, the module name in the
   features-claims guard). Open: the regenerated `appshell/frame_templ.go` on master; the tag;
   `./scripts/pre-tag-checks.sh appshell/v0.1.0`; the push; the proxy check; the inventory row;
   the CI read-back. No blocker needs the owner: one file to land, then the tag. Effort S for
   the file, S to M for tag, gate and push at today's box load.
2. **Master's documents for the same train.** Three details the other session's train left
   (checked on master at 11:50): `appshell/CHANGELOG.md` has no empty `[Unreleased]` section;
   `appshell/STACK.md` line 49 still says the module has no tag; the `TODO_LIST.md` P1 row "appshell
   release train" still describes the module as uncommitted and unreleased (its line 56; the
   other session's report says the same of the header line, which I did not read). Effort S.
3. **My clone's edit set.** Seven files edited, uncommitted, never validated, 15 commits behind
   master. Superseded by master for six of them; what is still worth taking is the
   `[Unreleased]` scaffold in the CHANGELOG and the `appshell/STACK.md` wiring line. Effort S to
   re-apply those two by hand; anything else from that diff should be discarded.

## c) NOT STARTED

1. Landing the regenerated file on master. I chose to hold it in the clone until the gate had
   run there. It should have gone to master at once (see d2).
2. The tag and every step after it: gate, push, proxy, inventory, CI read-back.
3. The integration leg of the P1 row: `integration/go.mod` requiring appshell at the published
   tag, `documentedPins` extended, and an E2E that mounts a shell on a core `Service`.
4. The preset leg and the migration train (legs 2 and 3 of the appshell module row). The
   owner's answer to my first report's question 3 (start the preset leg right after the tag, or
   wait for the browser-history migration) is still open.
5. A GitHub Release for the tag: `gh release list` was empty on 2026-12-06 at 21:17, the
   repository has never published one, and the go-release skill prescribes one. Policy, not
   started.
6. A pkg.go.dev render check for the module page (it can only start after the tag resolves).
7. Aligning the templ formatter of the daemon's chain with the pinned generator, and adding a
   format check to CI: not started, only measured (see e6).
8. The HARVEST of section f into `TODO_LIST.md`: the owner said wait.

## d) TOTALLY FUCKED UP

1. **The owner's word is unexecuted after 14 hours.** "commit and release!" came at 21:17 on
   2026-12-06; at 11:34 on 2026-12-07 there is no tag. Two pauses (about 3 h 35 min and about
   8 h) were not mine. The rest is: 33 minutes of reading before the first interrupt, then 45
   minutes of re-orienting in a tree that had moved, then 75 minutes for one regeneration and
   its proof, then 15 minutes of edits. No damage, but the one act the owner asked for is the
   one act missing.
2. **I parked a fix for a red master in a private clone.** `templ-fresh` has been red since
   01:27 CET. The verified fix existed at 03:15 and reached nobody for eight hours. Root cause:
   I isolated the WHOLE train against the daemon, because a tag that the daemon pushes early is
   irreversible. That reason applies to the tag and to the version claims, not to a one-file fix
   with no claim in it. Mitigation: the file is ready (`logs/patches/frame_templ.go.regenerated`;
   `frame.templ` is identical on master and in the clone).
3. **The regression starts in my own landing.** The probe shows `frame.templ` as committed on
   2026-12-06 was not in the formatter's form: both formatter versions rewrite it to the
   committed daemon form. My landing ran the generator and never `templ fmt`. The daemon's chain
   then formatted the file without regenerating its output, and CI went red. Severity: none for
   users (the markup is identical); it blocks the tag until the file is regenerated.
4. **Two sessions prepared the same release train at the same time.** At 02:10 I knew that
   another session was active on this repository (it had just cut thirteen tags). I did not look
   at master again before editing, nor after. Between 02:52 and 04:26 it applied the
   documentation half of the appshell train to the live tree while I edited the same seven files
   in a clone. Its version won by being on master; mine is the redundant one. No file of mine
   reached master, so there is nothing to untangle, only time lost on both sides.
5. **I wrote a wrong cause into an edit.** My clone's `AGENTS.md` edit said the daemon formats
   templates with the machine CLI "not the pinned generator", as the cause of the red. The
   formatter probe at 12:00 disproved that: both formatters produce the same form for
   `frame.templ`. Caught before it could land, because the owner's pause gave me time to measure.
   The uncommitted clone edits must be discarded, not merged.
6. **I ran no subagent in this session.** The standing instruction is manager, not worker. The
   tag mechanics are serial and mine to run, but the document edits were one-file items that
   could have been dispatched, and the reading that filled the first 33 minutes could have been
   fanned out.
7. **My task list went stale.** It still shows "writing the release prep in an isolated clone:
   in progress" while the truth is "superseded, waiting".
8. **State I found and did not repair:** master on origin claims `appshell v0.1.0` and tells a
   consumer in `appshell/README.md` to run `go get …/appshell@v0.1.0`, which answers "unknown
   revision" today. That ordering is the other session's (its report d1 says so). It is listed
   here because it is the state of the task the owner gave me, and because the repair is one
   pass: the file from d2, then the tag.

## e) WHAT WE SHOULD IMPROVE

1. **Land a fix for a red master the moment it is proven.** Isolate only what becomes
   irreversible when it leaks (a tag, a version claim). Impact: eight hours of red CI here.
   Fix: split "restore green" from "release train" in the plan.
2. **One owner per release train.** Two sessions did the same work within two hours. Fix: the
   P1 row gets a one-line claim ("in progress, session X, since HH:MM") before the first edit,
   and any session that finds a claim stops. The daemon commits such a line within minutes, so
   the claim is visible to the other session.
3. **The claim-before-tag trap is in the pre-commit hook.** `./scripts/check-features-claims.sh`
   is a FATAL pre-commit guard and compares `FEATURES.md` with the local tags. A commit that
   carries "Shipped through appshell **v0.1.0**" is refused until the tag exists. So the only
   order that passes a hooked checkout with no red window is: module CHANGELOG and module
   content, commit; tag; gate; push the tag; proxy; THEN the claims (`FEATURES.md`, `AGENTS.md`,
   capability map, README, roadmap, proxy-smoke row) in a commit after the tag. That is the
   order the 07:02 report asks for (its e1); the hook is the reason it is not optional. In a
   checkout with inert hooks (the daemon's) nothing stops the claim, which is how master got
   into its current state.
4. **`./scripts/module-inventory.sh` is wrong for a first tag.** Its header says `--check`
   "stays green through the whole release window". For a module whose newest tag is local-only
   the generated row shows that tag in both version columns, so the committed table must be
   regenerated after `git tag` and before the gate, and again after the push. Impact: one red
   guard at the gate of this release if taken from the header. Fix: correct the comment, or let
   `--check` treat a newest tag that is local-only as the origin truth for a module with no tag
   on origin.
5. **`./scripts/tag-module.sh` pushes master and the tag together.** With a `proxy-smoke` row
   for the module already on master, the first CI run resolves the module before the proxy has
   it. Fix: push the tag, wait for the proxy, then master (the order the agent notes already
   describe for a module that integration pins). The other session's reports also found the
   script's `--tidy-integration` path broken; I did not use the script.
6. **Templ hygiene has three gaps.** (a) The module's recipe says "regenerate"; it must say
   "format, then regenerate", because the generator does not format and CI does not check the
   format. (b) The CI job `templ-fresh` compares only the generated output; a `templ fmt -fail`
   step would have flagged the unformatted template on the day it landed. (c) Two formatter
   versions are in play, the machine CLI v0.3.1123 and the pinned v0.3.1100, and they differ on
   two comment positions (`navlist.templ`, `views.templ`); nothing runs the pinned one, so this
   is latent. Decide which version formats templates and pin the other away.
7. **Look at the tree before and after every step.** I checked master at 01:26 and 01:57 and
   then not for 90 minutes while another session worked. `git log --oneline -5` and
   `git status --short` cost seconds.
8. **A readiness claim names the run id.** My first report's "NOT verified: CI" was honest but
   open; reading one run list at the start of the next session closed it in a minute.
9. **Two documents of the same recipe disagree by one letter.** The fast path in
   `docs/recipes/fresh-consumer-proxy-check.md` names the proxy-check script under a directory
   spelled without its `s`; the script is at `docs/recipes/_proxycheck/main.go`. Trivial, and it
   would fail a release's last step when copied.
10. **A count in a comment that nobody checks.** The `proxy-smoke` comment in
    `.github/workflows/ci.yml` says "fourteen released modules" above a matrix of 15 entries
    (it said "thirteen" above 14 before the appshell row). Not a gate; say "the released
    modules" or count them in the guard.

## f) UP TO 50 THINGS TO GET DONE NEXT

Ranked by impact on the release first. Items 1 to 9 are the release; item 10 and up follow it.

1. ~~Land the regenerated `appshell/frame_templ.go` on master as its own commit: run the pinned~~ done at `10138ec1e`
   ~~generator in `appshell/` (the result is the file of commit `c1490f31c`, sha256 above), run the~~
   ~~module suite and lint, commit. Critical, S, Bug. **→ TODO P1 — appshell release train: commit, publish and the first tag**~~
2. ~~Add an empty `## [Unreleased]` section with an `### Added` list ("Nothing yet.") above~~ done — the [Unreleased] scaffold was added to appshell/CHANGELOG.md by the second session at 19:43-20:42 (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:114)
   ~~`## [0.1.0]` in `appshell/CHANGELOG.md`, the form `health/CHANGELOG.md` uses. Medium, S,~~
   ~~Documentation.~~
3. ~~Update line 49 of `appshell/STACK.md` (the module has a tag: `go get …/appshell@v0.1.0`).~~ done — the wiring line now reads go get github.com/larsartmann/go-appkit/appshell@v0.1.0, the first tag cut 2026-12-07 (appshell/STACK.md:49)
   ~~Medium, S, Documentation.~~
4. ~~Make `TODO_LIST.md` true: the header line and the P1 row "appshell release train" (items 1~~ done — the P1 row appshell release train is closed struck done (2026-12-07) with its evidence and the header line names the first tag (TODO_LIST.md:56)
   ~~and 2 done, item 3 open), with a `docs-gates freshness --pre-flight` on every changed line.~~
   ~~High, S, Documentation. **→ TODO P1 — appshell release train: commit, publish and the first tag**~~
5. ~~Cut the tag on the final commit, with the clock first: `date`; the CHANGELOG date must equal~~ done — appshell/v0.1.0 was cut on commit 345398aa3 (verified) with the CHANGELOG date 2026-12-07 equal to the tag date (appshell/CHANGELOG.md:38)
   ~~it (`./scripts/check-tagged-changelogs.sh` compares the two); then `git tag -a~~
   ~~appshell/v0.1.0 -m "<semantic delta>"` and `./scripts/pre-tag-checks.sh appshell/v0.1.0`.~~
   ~~The claims are already on master, so the gate's claim legs turn green the moment the tag~~
   ~~exists. Critical, S, Release.~~
6. ~~Regenerate `docs/MODULE_INVENTORY.md` after the local tag exists (item e4) and commit it, so~~ done — the module inventory row carries appshell/v0.1.0 (docs/MODULE_INVENTORY.md:26)
   ~~`check-module-inventory` is green at the gate. High, S, Release.~~
7. ~~Push the tag alone, wait until the proxy serves it (`go list -m -versions~~ done — the tag was cut on 345398aa3 after a green gate, pushed first, waited for on the proxy by a fresh consumer, then master pushed last (TODO_LIST.md:56; TODO_LIST.md:57)
   ~~github.com/larsartmann/go-appkit/appshell`, then the `.info` and `.zip` of `v0.1.0`), then~~
   ~~push master (11 local commits are waiting). Critical, S, Release.~~
8. ~~Fresh-consumer proxy check with the exact version:~~ done — the recipe names docs/recipes/_proxycheck/main.go, the correct path, and the proxy check printed PASS (docs/recipes/fresh-consumer-proxy-check.md:18)
   ~~`go run docs/recipes/_proxycheck/main.go github.com/larsartmann/go-appkit/appshell@v0.1.0`,~~
   ~~and fix the one-letter path in `docs/recipes/fresh-consumer-proxy-check.md`. High, S,~~
   ~~Release.~~
9. ~~Regenerate the module inventory again after the push and read CI back on the pushed commit:~~ done — CI run 47862015111 on pushed 05f25db08 shows templ-fresh, test (./appshell), test (./integration), proxy-smoke (appshell), module-doc-claims and pin-drift success (section h close-out of this report, line 31)
   ~~`templ-fresh`, `proxy-smoke (appshell)`, `module-doc-claims`, `pin-drift`, `test (./appshell)`~~
   ~~success, only `ci-preflight` red. High, S, Release.~~
10. ~~The integration leg: require appshell at the published tag in `integration/go.mod`, extend~~ done — the integration leg landed the same day: the e2e mounts a shell on a core Service, go.mod pins the published tag, documentedPins lists it (TODO_LIST.md:56)
    ~~`documentedPins` in `integration/doc.go`, and write the E2E of design note section 11.6 row~~
    ~~p (a shell mounted on a core `Service` through `shell.Mount(svc)`: one document, one~~
    ~~partial, the lock banner, `appshelltest.TestPartialsScriptFree`). High, M, Feature. **→ TODO P1 — appshell release train: commit, publish and the first tag**~~
11. ~~Fetch the pkg.go.dev page of the module at `v0.1.0` to trigger indexing, then read it back.~~ done — appshell/v0.1.0 is listed on the public Go module index (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:124)
    ~~Medium, S, Documentation.~~
12. ~~Add a claim line to a P1 row before a release train starts, so that parallel sessions see~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-10)
    ~~who owns it (e2). Medium, S, Process.~~
13. ~~Correct the header of `./scripts/module-inventory.sh`, or change its first-tag behavior~~ done — the header was rewritten so --check judges origin truth only, first tag included, naming the 2026-12-07 appshell/v0.1.0 case (scripts/module-inventory.sh:12)
    ~~(e4). Medium, S, Quality.~~
14. ~~Change `./scripts/tag-module.sh` to push the tag first and master after the proxy answers~~ done — scripts/tag-module.sh pushes the tags, runs scripts/wait-for-proxy.sh, then pushes master last (scripts/tag-module.sh:199)
    ~~(e5); its `--tidy-integration` path is reported broken by the other session's reports and~~
    ~~was not used here. Medium, S, Quality.~~
15. ~~Templ hygiene (e6): "format, then regenerate" in the module README and the agent notes; a~~ done — templ hygiene done 2026-12-07: the pinned formatter on both templates and a fmt -fail leg in CI templ-fresh and scripts/check-templ-fresh.sh (TODO_LIST.md:57); the format-then-regenerate recipe is in the agent notes (AGENTS.md:23)
    ~~`templ fmt -fail` step in the `templ-fresh` job; one formatter version for the repository.~~
    ~~High, M, Quality.~~
16. ~~Add the two claim guards to the pre-push hook for master pushes (the other session's e2; I~~ done — scripts/check-claims-before-push.sh is the third leg of the pre-push hook, run on master pushes (.githooks/pre-push:20)
    ~~confirm the gap from the hook file: it runs the foreign-tags and push-order guards only).~~
    ~~Medium, S, Quality.~~
17. ~~Close the "tag now or after a design note v5" question in the other session's list with the~~ done — the design-note-v5 question is closed in the 00:55 report's errata: the note is at v4.2, v4 applied the REQUIRED rows, a tag adds no new freeze (2026-12-07_00-55_thirteen-tag-release-wave-verified-and-stale-hash-repaired-status-and-next-50.md:195)
    ~~evidence of a8: no v5 is needed before a tag. Medium, S, Documentation.~~
18. ~~Decide the GitHub Releases policy for this repository (tags only, as for the 13 wave tags,~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-10)
    ~~or a release page per module tag). Medium, decision, Process.~~
19. ~~Answer the open question of my first report: does the preset leg start right after the tag,~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-10)
    ~~or after the browser-history migration? High, decision, Feature.~~
20. ~~Add a clock step to the release ritual in `AGENTS.md` ("run `date`; the CHANGELOG date must~~ done — the release ritual says run date first and the section date must equal the tag's creation date (AGENTS.md:148)
    ~~equal the tag date"). Both sessions of tonight date their CHANGELOGs after the other one's~~
    ~~midnight error; the rule is still prose in a report. Medium, S, Documentation.~~
21. ~~Trash the clone and the two scratch probes under~~ done — the private clone, the compile proof and the formatter probes were trashed at 17:18; logs/ and logs/patches/ stay (section h close-out of this report, line 47)
    ~~`/home/lars/.cache/go-appkit/appshell-release-2026-12-06/` (`repo/`, `routercheck/`,~~
    ~~`fmtprobe/`) once item 1 has landed; keep `logs/` (the evidence of this report). Low, S,~~
    ~~Cleanup.~~
22. ~~Fix the comment count above the `proxy-smoke` matrix (e10). Low, S, Documentation.~~ done — the proxy-smoke comment in .github/workflows/ci.yml no longer names a count, commit 4e0760aad (2026-12-08_11-48_appshell-release-closed-out-templ-hygiene-proxy-wait-push-order-and-the-usage-wall-status-and-next-24.md:172)
23. ~~Record in the agent notes that a daemon format pass can rewrite a template without~~ done — the agent notes record the 2026-12-07 case: daemon commit e88e9e375 reformatted frame.templ without regenerating, cause committed-unformatted (AGENTS.md:127)
    ~~regenerating its output, with the 2026-12-07 case and the correct cause (an unformatted~~
    ~~template, not two formatter versions fighting over `frame.templ`). Medium, S,~~
    ~~Documentation.~~
24. ~~HARVEST this section into `TODO_LIST.md` and `ROADMAP.md` with a `--pre-flight` per line,~~ moot — the owner lifted the wait and the appended outcome and addendum blocks dispositioned every section-f item; the only open decisions (18, 19) already live in the open P2 row TODO_LIST.md:57, so nothing remains to harvest
    ~~once the owner lifts the wait. Medium, M, Documentation.~~
25. ~~Run `./scripts/verify-all.sh` and `./scripts/check-structure-linter.sh` on the tree that~~ done — scripts/verify-all.sh appshell ALL GREEN and scripts/check-structure-linter.sh 0 findings recorded on the post-tag tree (2026-12-08_11-48_appshell-release-closed-out-templ-hygiene-proxy-wait-push-order-and-the-usage-wall-status-and-next-24.md:77)
    ~~gets tagged and record the verdicts (not run by either appshell session tonight). High, M,~~
    ~~Quality.~~
26. ~~Run `docs-gates` (freshness, annotate, audit-all) after the release and record the counts;~~ done — docs-gates annotate CLEAN (234 files, 5015 struck items) recorded after the tag, freshness ran, audit-all replay followed on 2026-12-09 (section h close-out of this report, line 92)
    ~~the other manager session's 11:47 report carries its own numbers, which I did not check.~~
    ~~Medium, S, Documentation.~~
27. ~~Add the daemon's reformat-then-regenerate case to `./scripts/verify-all.sh` for appshell~~ done — scripts/check-templ-fresh.sh (format leg, regenerate, diff, self-tested) is wired into scripts/verify-all.sh and the pre-tag gate (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:137)
    ~~(a generate step followed by `git diff --exit-code -- appshell/`), so the red is found~~
    ~~locally and not only in CI. Medium, S, Quality.~~
28. ~~Re-read `appshell/README.md` on master against the tagged tree once the tag exists: it~~ done — the compile proof became the integration E2E through published tags, appshell v0.1.0 on core v0.14.0 (integration/appshell_e2e_test.go:1)
    ~~states `shell.Mount(svc)` for core `v0.14.0` and later; the compile proof is in this~~
    ~~report's scope list and should become a line in the integration E2E (item 10). Low, S,~~
    ~~Documentation.~~
29. ~~Annotate the "Open, owner acts" part of my first report (2026-12-06 08:11) with the outcome:~~ done — the 08:11 report carries an appended Outcome block dated 2026-12-07 17:40 CET recording the daemon push, CI and tag outcome (2026-12-06_08-11_appshell-landed-unreleased-lint-zero-twenty-guards-green-first-tag-is-the-owners-act-status-and-next-8.md:165)
    ~~the daemon committed and pushed the tree on 2026-12-06, CI's first live runs for the module~~
    ~~were green (run `47695944491`), and the tag is still open. Medium, S, Documentation.~~
30. ~~Answer the other session's owner question about the `frame.templ` rewrite in the tree (its~~ done — question 2 of the 07:02 report answered with evidence: the committed template is the pinned formatter's own form, nothing restored (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:128)
    ~~07:02 report, question 2) with the probe result: keep the committed form; both formatter~~
    ~~versions produce it. Low, S, Documentation.~~
31. ~~Decide whether `navlist.templ` and `views.templ` take the pinned formatter's two~~ done — navlist.templ and views.templ took the shape both formatter versions keep and were regenerated; suite ok under -race, lint 0 issues (section h close-out of this report, line 58)
    ~~comment-only changes, and if yes format and regenerate in one change with an explained~~
    ~~diff. Low, S, Quality.~~
32. ~~Point the three appshell reports of 2026-12-07 at each other (one errata line each), so a~~ done — one reader's-map line sits in each of the three 2026-12-07 reports alongside the errata and outcome blocks (section h close-out of this report, line 39)
    ~~reader of one finds the other two. Low, S, Documentation.~~

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **Is the tag still wanted now, from the contract as it stands?** Your "commit and release!"
   to this session (2026-12-06 21:17) came before another session asked the opposite in its
   00:55 report (question 3: tag now, or after a design note v5). I checked the note: v4 applied
   the ten REQUIRED rows and the five PROPOSED rows are not part of the contract, so no v5 is
   needed. If you agree, the next step is items 1 to 9 of section f, about one hour.
2. **Which session cuts the tag?** Three writers were active on this repository today: the
   session of the 07:02 report (idle since 07:48 as far as the commit log shows), a docs-health
   manager session (a report at 11:47, commits until 11:58), and this one. If two sessions get
   the word, the second finds the tag and must stop. Name one.
3. **GitHub Releases: yes or no?** The repository has never published one (`gh release list`
   was empty on 2026-12-06 at 21:17), the go-release skill prescribes one per tag, and the other
   session asked the same for the thirteen wave tags without an answer in the tree. Tags only,
   or one page per module tag from its CHANGELOG section?

## How this report was produced

All logs are outside `/tmp`, under
`/home/lars/.cache/go-appkit/appshell-release-2026-12-06/logs/`: `commits-since-stop.txt`,
`runs.json`, `run-head-jobs.txt` (run `47695944491`), `runs-push.json`, `run-47722502443-jobs.txt`
and `templ-fresh-job.log`, `new-commits.txt`, `tags-by-date.txt`, `pin-drift-head.txt`,
`commits-overnight-detail.txt`, `master-appshell-diff.txt`, `templ-sha-before.txt`,
`templ-generate-1.txt`, `templ-sha-after.txt`, `appshell-suite-1.txt`, `appshell-lint-1.txt`,
`art-dupl-1.txt`, `response-drain-1.txt`, `commit-fix.txt`, `routercheck.txt`, `fmt-A.txt` to
`fmt-D.txt`, `fmt-all-pinned-fail.txt`, `fmt-all-machine-fail.txt`, `fmt-all-pinned-diff.txt`,
`runs-push-2.json`, `commits-morning.txt`, `real-features-claims-1148.txt`,
`real-pin-drift-1148.txt`, `real-module-inventory-1148.txt`, and under `patches/` the fix as a
patch, the superseded clone diff, and the regenerated file. No command of this session wrote to
the repository except this report and its index row.
