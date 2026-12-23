> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status 2026-12-08 11:48 CET: the appshell release closed out, and what it took

**Session:** the manager session of the 11:34 report (the second appshell release session). Active
2026-12-07 15:21 to about 00:25 CET and 2026-12-08 11:32 to 11:48 CET; paused twice in between by
interrupts outside this session's control (about 2 h 45 min from 12:47, then about 11 h overnight).
**Trigger:** the owner's "get this all done!" with the manager rules (dispatch through Z.ai
subagents, one item per prompt, run single commands yourself), sent four times, then this status
request.
**Headline:** `appshell/v0.1.0` is published and verified end to end: the tag is on origin, the
proxy and the checksum database serve it, a fresh consumer builds it, and CI is green on the
pushed master `a866507ab` (run `48039783978`: 48 jobs success, `ci-preflight` red by design,
`structure-linter` skipped). The release itself was cut by another session (created 13:40 and
pushed 13:54 on 2026-12-07) while this one was paused. This session verified it, annotated five
documents, and closed the follow-ups of its own report: templ hygiene (the two formatter versions
no longer fight), the format leg in both templ checks, the push order of the release script with a
new proxy wait, and a guard that no longer depends on a stale local binary. Two things are not
finished: the new release tail was never exercised live, and two of this session's edits sit
uncommitted and unpushed at report time.

## Self-review in three answers

**What did I forget?**

1. To look for a claim before I started the follow-up work. Another session claimed the P2 row
   "appshell after the first tag" at 22:50 and was documenting my commits in its own words while I
   was still working; I read its claim at 23:55. No line was edited twice, but the bookkeeping was
   done by two sessions.
2. ~~That a subagent's edit is on master the minute the daemon commits it, long before the subagent~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-15)
   ~~reports. Three subagents died on the provider's usage wall after their edits landed, so for~~
   ~~about 75 minutes master carried a guard whose self-test was red (daemon commit `401aff224`,~~
   ~~fixed at 21:25) and a module-notes file that failed `dprint check` (fixed at 21:33).~~
3. The born-red proof of my own sample. I wrote the third self-test leg around a construct I had
   seen the pinned formatter rewrite, without isolating what triggers it; the sample I chose was
   accepted and the leg failed on its first run.

**What could I have done better?**

- The proxy-wait script I authored accepted a target without `@` and then waited the default
  15 minutes; my own verification run took 15 min 23 s and found it. The validation now checks
  the separator, and four malformed targets exit 2.
- I should have run the first full gate with the CI-pinned `art-dupl` before trusting the one on
  `PATH`; the guard header says so in as many words. The guard now runs the pin itself.
- Four wordings for one TODO row (`documentedPins`, `literal`, `pull`, `move` each sat one line
  below the genericity bar). `docs-gates freshness . --margins` before drafting would have shown
  the near-bar tokens in one call.

**What can still improve?** Everything in sections e and f below; the largest are the live run of
the new release tail (f 2), the `--tidy-integration` flag of the same script (f 5), and the two
owner decisions that four reports have now asked for (f 3 and f 4).

## Scope

**Verified here (command and result, 2026-12-07 and 2026-12-08):**

- The tag: `git ls-remote --tags origin 'appshell/*'` answers the tag object `b0ba1505…` for
  commit `345398aa3…`; `git cat-file -p appshell/v0.1.0` shows its creation at 13:40:22 CET and
  an SSH signature; the push log `~/.cache/go-appkit/who-pushed.log` shows the tag push at
  13:54:01 and the master pushes at 15:11, 17:30, 19:38 (2026-12-07) and 11:26:46 (2026-12-08).
- The proxy: `.info` names commit `345398aa3…` and `refs/tags/appshell/v0.1.0`; `@v/list`
  answers `v0.1.0`; the sum.golang.org lookup answers two hashes; `go run
  docs/recipes/_proxycheck/main.go github.com/larsartmann/go-appkit/appshell@v0.1.0` printed
  `PASS` (about 15:40); the pkg.go.dev versions page lists `v0.1.0 Dec 7, 2026` (23:05).
- The tagged artifact: `git show appshell/v0.1.0:appshell/go.mod` has no `replace`, no
  pseudo-version and the `go 1.27` floor; `appshell/LICENSE` is a blob at the tag; the four templ
  files at the tag equal master's (blob ids compared at 15:25).
- The integration leg on `05f25db08` (17:00 to 17:03): `./scripts/check-go-tidy-stable.sh
  integration` exit 0; `go test ./... -race -count=1` in `integration/` printed `ok` (7.814 s);
  `TestAppshellMountsOnCoreServiceThroughPublishedTags` passes.
- Five annotations, each read back after the daemon's commit: `appshell/CHANGELOG.md` scaffold
  (`c0cfa2a3e`), the 02:55 report's outcome bullet (`c0cfa2a3e`), the 07:02 report's errata
  (`d4ea4b6ab`), the 11:34 report's outcome block and the 08:11 report's outcome section
  (`79c1b8af7`).
- Templ, in `appshell/` at 19:05: `templ fmt -fail .` of the machine CLI v0.3.1123 and
  `go run github.com/a-h/templ/cmd/templ@v0.3.1100 fmt -fail .` both exit 0 after the pinned
  formatter ran; the module suite is `ok` under `-race`; `golangci-lint run ./...` reports
  0 issues; the goldens are untouched. `./scripts/verify-all.sh appshell` prints `ALL GREEN`
  (8 s) and `./scripts/check-structure-linter.sh` 0 findings (23:05).
- The guards: `./scripts/check-templ-fresh.sh --self-test` passes three legs (21:25);
  `./scripts/wait-for-proxy.sh --self-test` passes two legs, four malformed targets exit 2,
  `shellcheck -x -P scripts/lib` is clean on six changed scripts; `check-push-order.sh
  --self-test` and `check-git-mutation-in-substitution.sh --self-test` pass; the tag grammar of
  `scripts/tag-module.sh` derives 93 module versions from the 93 local tags and the proxy serves
  92 (the one it does not serve is `docs@v0.2.0`, the documented ghost).
- The gate: `./scripts/pre-tag-checks.sh appshell/v0.1.0` failed at 22:57 on `check-art-dupl.sh`
  (run 1, on `88b333cfa`) and printed `PRE-TAG GATE GREEN` at 23:44 (run 2, on `5a9697d0e`).
- Validators at 00:10: `dprint check` exit 0 on the six edited markdown files, `md-go-validator
  .` Errors 0, `docs-gates annotate .` CLEAN (235 files, 5109 struck items),
  `./scripts/check-status-index.sh` and `./scripts/check-routed-destinations.sh` exit 0,
  `docs-gates freshness . --land-parity` OK for the one TODO row this session landed.
- CI: run `48039783978` on `a866507ab` (pushed 11:26:46), read at 11:36: 48 success, 1 failure
  (`ci-preflight`, designed red), 1 skipped (`structure-linter`).

**Not verified here:**

- The new tail of `scripts/tag-module.sh` (tags, proxy wait, proxy-resolution pass, master) was
  never run live. Its proof is `bash -n`, `shellcheck -x`, the grammar test and the two
  self-tests of the scripts it calls.
- The call `./scripts/check-gosum-canonical.sh integration` inside that tail: the command alone
  is green (it ran inside the gate at 23:43), the call site is not exercised.
- The half of `--skip-proxy-pass` another session wrote after 23:30 (header and flag parsing) was
  read, not run; this session wrote the missing six lines on 2026-12-08.
- The daemon's stall (no commit from 23:58:48 to 11:35:12, while two files sat dirty) has no
  root cause here; a `go build` of its build gate was running at 11:32.
- Not run: `docs-gates freshness . --audit-all`, `verify-all.sh` over the other modules,
  govulncheck, a fetch of the pkg.go.dev documentation page (only the versions page was read).
- The other session's 21:18 report was not read; only its freshness count (10 unharvested open
  section f items) is known.

HEAD at report time: `git rev-parse --short HEAD` printed `75f9a3c32` (local master 2 commits
ahead of `origin/master` `a866507ab`; two files dirty: `scripts/tag-module.sh` and the 11:34
report).

## 0. What actually happened

1. 15:21: state recovery found the release executed by another session. The fix for the red
   `templ-fresh` job had reached master at 12:26 (`10138ec1e`, the same blob this session's clone
   held), the tag was created at 13:40 and pushed at 13:54.
2. 15:25 to 17:25: verification of the release (tag, proxy, checksum database, fresh consumer,
   tagged artifact, integration leg, CI) and, through five flash subagents, the annotations of
   the changelog and of four status reports.
3. 17:18: the private clone, the compile proof and the first formatter probe were trashed; the
   logs stay.
4. 18:57 to 19:48: the templ hygiene. A probe isolated the one construct on which the two
   formatter versions disagree (a doc comment directly above a `templ` declaration that follows
   a multi-line `const`); the pinned formatter's shape is the one both keep, so the two templates
   took it, the generated files were regenerated, and the recipe, the CI job and the notes
   followed.
5. 20:24: the provider's five-hour usage wall hit three of four subagents (reset announced for
   2026-12-08 04:04). Their edits had landed through the daemon; their verification had not.
6. 21:17 to 23:44: this session verified and completed that work itself and fixed three defects
   on the way (a self-test sample that proved nothing, a missing executable bit, a target
   validation that waited a quarter of an hour), then changed the release script's push order,
   added the proxy wait, and hardened the clone guard after the first gate run failed on a stale
   binary. The second gate run was green.
7. 23:58 to 11:35: no commit. The owner pushed master at 11:26:46; CI on that commit is green
   except the designed red. The daemon resumed at 11:35:12 and committed the TODO row and the
   report addendum.

## a) FULLY DONE

1. **The release of `appshell/v0.1.0`, verified end to end.** Tag, proxy, checksum database,
   fresh consumer, pkg.go.dev version list, integration E2E, CI green on `a866507ab`. Cut by
   another session; every leg re-verified here (see Scope).
2. **The formatter disagreement of the appshell templates is resolved.** `navlist.templ` and
   `views.templ` carry the shape both formatter versions keep; `navlist_templ.go` and
   `views_templ.go` are regenerated (daemon commit `6b7ebc130`, 19:06:36). Suite `ok` under
   `-race`, lint 0 issues, goldens untouched.
3. **The recipe says "format, then regenerate"** in `appshell/README.md` (with the `fmt .` line),
   in the agent notes' appshell bullet and in `docs/agents/module-details.md` (table cell and
   gotcha bullet). Commits `47b3a0a3d`, `c222191d6`, `e96201536` region.
4. **The format leg exists in both twins of the templ check.** CI's `templ-fresh` job runs
   `templ@v0.3.1100 fmt -fail .` before it regenerates (green in run `48039783978`), and
   `scripts/check-templ-fresh.sh` does the same in its scratch copy; its `--self-test` proves a
   green leg and two born-red legs. Commits `401aff224`, `19166a303`, `02531785e`.
5. **The release script pushes in the order the agent notes describe**: tags first, then
   `scripts/wait-for-proxy.sh`, then the proxy-resolution pass (`check-gosum-canonical.sh
   integration`, skippable with `--skip-proxy-pass`), then master. The prose of
   `scripts/pre-tag-checks.sh` and `scripts/check-push-order.sh` follows. Commits `b2e7ce14a`
   region and the working tree at report time (uncommitted part: the six lines of the pass).
6. **`scripts/wait-for-proxy.sh`** (new, executable): the proxy forced, a throwaway module
   cache, the first probe after one interval, a self-test with a published version and a version
   that exists nowhere. Commit `401aff224` plus this session's fixes (validation, `SC1007`).
7. **`scripts/check-art-dupl.sh` runs the commit CI pins** (`go run …@v0.9.1-0.2026…`), never a
   binary from `PATH`; green with the stale v0.7.2 binary still first on this machine's `PATH`.
   Commit `5a9697d0e`.
8. **Five annotations**: the `[Unreleased]` scaffold of `appshell/CHANGELOG.md` (later filled
   with the templ entry, pre-flighted SAFE on the third wording), and the dated outcome or errata
   blocks of the 08:11, 11:34, 07:02 and 02:55 reports, including the answer to the 07:02
   report's question 2 and the reader's map between the three reports of 2026-12-07.
9. **One TODO row routed**: "Dependabot's open updates against the pins of 2026-12-07" in P2
   (`#120` and `#126`), landed byte-exact (`--land-parity` OK).
10. **The `proxy-smoke` comment in `ci.yml` no longer names a count.** Commit `4e0760aad`.
11. **Scratch**: the clone, the compile proof and the first formatter probe were trashed at
    17:18; `logs/` and `logs/patches/` stay under `~/.cache/go-appkit/appshell-release-2026-12-06/`.

## b) PARTIALLY DONE

1. **The release script's new tail.** Works as far as syntax, `shellcheck -x`, the tag grammar
   and the called scripts' self-tests show; never exercised live. Remaining: one real release
   through `scripts/tag-module.sh`, with its log recorded. Effort: S at the next tag. Not
   blocked; the next tag is the owner's act.
2. **`--skip-proxy-pass` of `scripts/tag-module.sh`.** Another session wrote the header and the
   flag parsing (commits `fd5ffa0af`, `b2e7ce14a`, `a866507ab`) and went idle before the use
   (`shellcheck` SC2034 on the unused variable); this session wrote the six lines on 2026-12-08.
   They are uncommitted at report time. Effort: S, done when the daemon commits.
3. **Two commits and two dirty files are not on origin.** Local master is 2 ahead
   (`61feec877`, `75f9a3c32`) and carries the two dirty files. Pushing is the owner's act in this
   repository; CI for them has no run yet. Effort: S.
4. **The row "appshell after the first tag" (claimed by another session).** Open in it: the
   GitHub Releases decision, the preset leg timing, the `--tidy-integration` flag, and the
   version claims of the agent notes outside the pre-push claims guard. The push-order half (3)
   is now complete except the live run; that row still says "half done". Effort: S to update, on
   the owner's word or by the claiming session.
5. **The other session's 21:18 report has 10 unharvested open section f items**
   (`docs-gates freshness .` DRIFT at 00:10). Theirs; it stopped at 23:58. Effort: M.

## c) NOT STARTED

1. **A GitHub Release page, or the decision to stay tag-only.** Asked by four reports now; no
   answer in the tree. Waiting on the owner.
2. **The preset leg of the appshell module** (one-call composition with appkit's own
   contributors). Unblocked since the tag; timing is the owner's decision (row above).
3. **The dependabot pull requests** against the new pins: `#120` (templ for appshell; must not be
   merged as it stands), `#126` (the integration group bump, red by design on the pin fixture),
   `#122` (the other session's item). Routed; not touched, because merging or closing them is
   the owner's act.
4. **An audit of every guard for a `PATH` binary against its CI pin** (cqrs-lint,
   go-structure-linter, govulncheck). `check-art-dupl.sh` was the first case found; the others
   were not looked at.
5. **The browser-history migration** (the first real app on appshell). The module row's third
   leg; owner's call when.

## d) TOTALLY FUCKED UP

1. **The dispatch channel died mid-batch.** Severity: medium (no wrong release, but master
   carried unverified edits). Root cause: the provider's five-hour usage limit, announced with a
   reset eight hours out. Mitigation applied: this session verified and completed the three
   edits itself. Still open: the rule "Z.ai only" has no stated fallback for a wall.
2. **A self-test sample that proved nothing** (this session's spec). Severity: low, caught by
   its own self-test 61 minutes after the daemon committed it. Root cause: an untested
   assumption about what the pinned formatter rewrites. Fixed: five samples probed, the
   space-indented element chosen.
3. **A target validation hole in `scripts/wait-for-proxy.sh`** (this session's spec). Severity:
   low (a wrong argument cost 15 minutes, never a wrong release). Fixed: separator check, four
   malformed targets exit 2.
4. **The release gate failed on a stale binary.** `~/go/bin/art-dupl` is v0.7.2 and first on
   `PATH`; it reports a clone group the pinned version does not, so the first full gate run of
   the evening was red on a green tree. Severity: medium for anyone who runs the gate in a shell
   with that `PATH`. Root cause: the guard trusted `PATH`. Fixed: the guard runs the pin.
5. **The commit daemon stalled for 11.5 hours** (23:58:48 to 11:35:12) with two files dirty.
   Severity: medium (a sync in that window would have published half a train). Root cause: not
   investigated here; its build gate was building at 11:32. Mitigation: none; it resumed.
6. **Dependabot `#120` is a trap**: merged as it stands, the CI job and the local templ guard
   pin two different templ versions and one of them is red until both move with a regeneration.
   Severity: low if the row is read before the merge button. Routed in P2.
7. **`go-cqrs-nightly-bench.service` (a user unit) is in the failed state** (seen in
   `systemctl --user list-units` at 11:32). Not this repository's; not investigated.
8. **The designed red.** Every CI run reads "failure" because of `ci-preflight`; reading a run
   means reading its jobs. Known, owner's decision (the other session's item 22).

## e) WHAT WE SHOULD IMPROVE

1. **Guard scripts are written in a scratch worktree, then transplanted.** The daemon commits a
   subagent's half-verified edit within minutes. Impact: 75 minutes of red self-test on master
   tonight. Fix: the pattern this session already used for the release fix (private clone, prove,
   then transplant).
2. **A born-red sample is probed before it is written into a self-test.** Impact: one red leg and
   one fix cycle. Fix: the probe log belongs in the brief.
3. **Check the dispatch quota before a batch, and say what happens at a wall.** Impact: three
   dead subagents and self-help. Fix: one rule from the owner (question 3).
4. **Print the near-bar tokens before drafting a TODO row** (`docs-gates freshness . --margins`).
   Impact: four drafts tonight for one row. Fix: a habit, and a short list of the hot tokens
   (`documentedPins`, `format`, `nothing`, `move`, `literal`, `v0.3.1…`) in the agent notes.
5. **A guard takes its tool from the CI pin, not from `PATH`.** Impact: one false-red gate run
   tonight. Fix: apply to the remaining guards (section c 4).
6. **A claim is written before follow-up work starts, and read first.** Impact: two sessions
   bookkeeping the same commits tonight. Fix: the claims guard now exists; use it from the first
   edit.
7. **The release tail gets one live run with a recorded log.** Impact: the only unexercised code
   of this train is the one that runs at the next tag.
8. **The templ version moves in three places at once** (module go.mod, the CI job's named
   version, a regeneration); a comment in the CI job says which three. Impact: the `#120` trap.
9. **`go install` is blocked in this mode; briefs use `go run <module>@<version>`.** Impact: one
   blocked command tonight, no damage.

## f) UP TO 50 THINGS TO GET DONE NEXT

Ranked by impact. Items 1 and 2 close this train; 3 and 4 are decisions only the owner can make.

1. ~~Push master (2 commits plus the two files once the daemon commits them) and read CI back:~~ done — master pushed and even with origin at e0166c836, newest CI run 48068519299 green except designed-red ci-preflight (2026-12-08_19-35_fix-it-all-release-flag-repaired-live-claims-guard-widened-golangci-pin-unproven-status-and-next-22.md:6)
   ~~expect `templ-fresh`, `art-dupl-gate` and the status jobs green, only `ci-preflight` red.~~
   ~~Critical, S, Release.~~
2. ~~Run the next tag of any module through `scripts/tag-module.sh` and record its log (tags,~~ done — The next tag, preset/v0.2.0 on 2026-12-19, went through the tag-module.sh release train on its fourth attempt with its log recorded and master pushed after the proxy served the tag, matching the ask's tags-proxy-wait-master order — 2026-12-19_22-20_ninth-report-preset-v020-shipped-tip-greens-e2e-landed-plan-closed-to-t24.md:8
   ~~proxy wait, proxy-resolution pass, master). High, S, Quality.~~
3. ~~Decide the GitHub Releases policy: tag-only, or one page per module tag from its CHANGELOG~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-08)
   ~~section. High, S, Decision. **→ TODO P2 — appshell after the first tag**~~
4. ~~Decide when the preset leg starts: now, or after the browser-history migration. High, S,~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-08)
   ~~Decision. **→ TODO P2 — appshell after the first tag**~~
5. ~~Repair or retire `--tidy-integration` in `scripts/tag-module.sh` (its own header now calls it~~ done — --tidy-integration in scripts/tag-module.sh repaired and proven live in a private clone (2026-12-08_19-35_fix-it-all-release-flag-repaired-live-claims-guard-widened-golangci-pin-unproven-status-and-next-22.md:42)
   ~~broken). Medium, S, Quality. **→ TODO P2 — appshell after the first tag**~~
6. ~~Dependabot `#120`: close it, or move the three templ pins together with a regeneration.~~ routed to TODO_LIST "Dependabot's open updates against the pins of 2026-12-07" (TODO_LIST.md:165; judged 2026-12-08)
   ~~Medium, S, Release. **→ TODO P2 — Dependabot's open updates against the pins of 2026-12-07**~~
7. ~~Dependabot `#126`: the two new family versions in the pin fixture inside the pull request, or~~ routed to TODO_LIST "Dependabot's open updates against the pins of 2026-12-07" (TODO_LIST.md:165; judged 2026-12-08)
   ~~a close. Medium, S, Release. **→ TODO P2 — Dependabot's open updates against the pins of~~
   ~~2026-12-07**~~
8. ~~Extend the pre-push claims guard to the "Latest per module" sentence of the agent notes.~~ done — the pre-push claims guard now judges the agent notes' Latest per module sentence too (2026-12-08_19-35_fix-it-all-release-flag-repaired-live-claims-guard-widened-golangci-pin-unproven-status-and-next-22.md:44)
   ~~Medium, S, Quality. **→ TODO P2 — appshell after the first tag**~~
9. ~~Audit the guards for a `PATH` binary against the CI pin (cqrs-lint, go-structure-linter,~~ done — the PATH audit ran; cqrs-lint and govulncheck have no guard to move, structure-linter has no CI pin to move to (2026-12-08_19-35_fix-it-all-release-flag-repaired-live-claims-guard-widened-golangci-pin-unproven-status-and-next-22.md:45)
   ~~govulncheck) and move each to its pin. Medium, S, Quality.~~
10. ~~Harvest the 10 open section f items of the 21:18 report (the claiming session's). Medium, M,~~ done — The manager-judge session of 2026-12-15 landed the harvest batch and names this item among the meta-harvest items its report proves — 2026-12-15_07-25_manager-judge-session-142-strikes-harvest-batch-landed-stale-citations-repointed-parallel-manager-owns-the-floor-train-status-and-next-40.md:94
    ~~Documentation.~~
11. ~~Update the "half done" wording of the push-order item in the claimed P2 row once item 2 has~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-08)
    ~~its log. Low, S, Documentation. **→ TODO P2 — appshell after the first tag**~~
12. ~~Investigate the daemon's 11.5-hour commit stall in the automation repository (the build gate~~ routed to TODO_LIST "Automation asks, six legs" (TODO_LIST.md:169; judged 2026-12-15)
    ~~was still building at 11:32). Medium, M, Process.~~
13. ~~Look at the failed user unit `go-cqrs-nightly-bench.service`. Low, S, Process.~~ routed to TODO_LIST "The query engine repository: the nightly benchmark gate" (TODO_LIST.md:173; judged 2026-12-15)
14. ~~Decide `ci-preflight` (the designed red) so that one run can read green. Medium, S, Process.~~ routed to TODO_LIST "CI: restore the SSH_PRIVATE_KEY Actions secret" (TODO_LIST.md:61; judged 2026-12-15)
15. ~~Read the pkg.go.dev documentation page of `appshell` at `v0.1.0` (only the versions page was~~ done — the public module page of appshell at v0.1.0 renders: 21 imports, a valid go.mod, licence UNKNOWN under the standing licence decision, and the note that v0.1.1 is the latest (2026-12-10_03-37_manager-session-15-fourteen-judge-passes-applied-154-strikes-three-reports-archived-p1-row-closed-citation-audit-verify-all-read-harvest-batch-written-not-landed-status-self-review-and-next-50.md:35)
    ~~read). Low, S, Documentation.~~
16. ~~Trash the three scratch directories this session created after the first cleanup~~ done — fmtprobe2, waitprobe and artdupl-pin trashed, logs kept (2026-12-08_19-35_fix-it-all-release-flag-repaired-live-claims-guard-widened-golangci-pin-unproven-status-and-next-22.md:51)
    ~~(`fmtprobe2/`, `waitprobe/`, `artdupl-pin/` under~~
    ~~`~/.cache/go-appkit/appshell-release-2026-12-06/`); keep `logs/`. Low, S, Cleanup.~~
17. ~~Write the hot-token list for TODO drafts (the `--margins` output of one run) into the agent~~ done — the hot-token list stands in the agent notes, the culprit tokens of the 2026-12-07/08 batches (AGENTS.md:136)
    ~~notes' docs-gates gotcha. Low, S, Documentation.~~
18. ~~Add a born-red sample rule to the subagent brief template: the probe output that proves the~~ routed to TODO_LIST "Subagent briefs: a born-red sample" (TODO_LIST.md:170; judged 2026-12-15)
    ~~sample, pasted into the brief. Low, S, Process.~~
19. ~~Record in the agent notes that a templ version bump moves three places at once (go.mod, the~~ done — the three-place rule stands in the appshell bullet of the agent notes: module go.mod, the two versions the CI job names, a regeneration (AGENTS.md:23)
    ~~CI job's named version, a regeneration). Low, S, Documentation.~~
20. ~~Re-run `docs-gates freshness . --audit-all` after the other session's harvest and compare~~ done — audit-all was re-run on 2026-12-10 after the other session's harvest and compared: 80 unharvested items down to 71 (2026-12-10_03-37_manager-session-15-fourteen-judge-passes-applied-154-strikes-three-reports-archived-p1-row-closed-citation-audit-verify-all-read-harvest-batch-written-not-landed-status-self-review-and-next-50.md:17)
    ~~the count with its 21:18 record. Low, S, Documentation.~~
21. ~~Run `./scripts/verify-all.sh` over all modules once on the pushed master (CI covers it; the~~ done — verify-all ran over all modules on the pushed master through CI's fleet-lint job and CI read 16 of 16 PASS verify-all ALL GREEN on the pushed tip on 2026-12-16 — 2026-12-16_04-11_manager-second-report-floor-train-on-origin-ci-green-on-go1275-govulncheck-14-of-16-then-x-net-swept-train-undocumented-tip-red-pin-drift-art-dupl-status-and-next-28.md:73
    ~~local record of this train covers appshell only). Low, M, Quality.~~
22. ~~The browser-history migration on appshell (leg 3 of the module row), after decision 4.~~ routed to ROADMAP "appshell migration train (design note section 8)" (ROADMAP.md:194; judged 2026-12-08)
    ~~High, L, Feature.~~
    ~~23. A `GET /endpoints` E2E in integration (the other session's open item). Low, S, Feature.~~ done 2026-12-09 — `integration/endpoints_e2e_test.go`, five tests, hermetic race run green.
    ~~24. `example-smoke` against the new `Endpoints` config (the other session's open item). Low, S,~~ done 2026-12-09 — the core example sets the listing with Basic Auth; `scripts/example-smoke.sh` probes 401 and 200; the eight-example run is green.
    Feature.

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **May this session push master itself when the tree and the gate are green, or is pushing
   reserved for your `git sync` and `mr push`?** Tonight local master sat up to 36 commits ahead
   for hours and two files were still unpushed at report time; I read the standing rule as
   "never push unasked" and did not push.
2. **When the dispatch provider hits its usage wall (tonight: reset eight hours out), do you want
   the work done by the manager itself, as I did, or the session stopped until the reset?**
3. **GitHub Releases for this repository: stay tag-only, or one release page per module tag?**
   Asked in four reports since 2026-12-07 00:55; `gh release list` is empty.

## How this report was produced

Evidence is outside `/tmp`, under `~/.cache/go-appkit/appshell-release-2026-12-06/logs/execute/`
(the gate runs `gate-run.txt` and `gate-run-2.txt`, `ci-47839038977-*`, `ci-47862015111-*`,
`wait-for-proxy-verify2.txt`, `all-tags-grammar-test.txt`, `fmtprobe2-run.txt`,
`fmtprobe2-samples.txt`, `templ-fresh-selftest-2.txt`, `scripts-verify.txt`, `art-dupl-verify.txt`,
the pre-flight outputs `pf-*.txt`, `land-parity.txt`) and under
`~/.cache/go-appkit/appshell-release-2026-12-07-08/` (`ci-runs-1135.json`,
`ci-48039783978-jobs.json`). Five flash subagents and one GLM-5.4 subagent of this session
reported back; three GLM subagents died on the usage wall and their work was verified here. No
command of this session pushed, tagged or committed; the daemon committed every edit.
