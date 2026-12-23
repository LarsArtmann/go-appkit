> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status 2026-12-04 05:15: release claims levelled, the daemon never pushed, the commit hooks are inert, one new guard is red

- **Written:** 2026-12-04 05:15 CET, completed 05:50 CET (owner stop instruction: status now, then wait)
- **Window:** this session 2026-12-04 03:05 to 05:50 CET. It continues [the 01:15 report](2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md) and corrects it in place where that report was wrong.
- **Owner instruction of this session:** "Break this down into multiple actionable steps ... Execute and Verify them one step at a time. Keep going until everything works", then at 05:11 the stop instruction for this report.
- **HEAD at report time:** `58846664f` (`git rev-parse --short HEAD` at 05:30; the tree still carries this report and its index row uncommitted). master equals `origin/master` since 05:13:20 CET (`c36601bfd` at that moment): ~~a manual push~~ from this checkout, not the daemon and not this session, Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that line was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the release tag by elimination because git keeps no push log; the daemon does not push. CI run `47264955306` was queued on it at 05:13 CET; its result is not in at report time.

## Scope line: what this report verified, and what it did not

**Verified here (fresh commands in this session; logs under `/tmp/appkit-tags/s3/`):**

- Tag state: `git ls-remote --tags origin` lists 79 tags (158 lines with peels), `git tag -l` 79; `cqrs/v0.11.0` is tag object `75607d7e` on commit `193eb053d` on both sides. The proxy `.info` answers v0.11.0 with origin hash `193eb053d` and ref `refs/tags/cqrs/v0.11.0`.
- Consumer truth: the sibling clone `../cqrs-htmx` has `setup/v4.18.0` (tag date 2026-11-21, `setup/go.mod` requires core v0.12.0), `setup/v4.18.1` (2026-11-24, requires v0.13.0), `setup/v4.17.0` (v0.10.0); cqrs-htmx origin has no `setup/*` tag after v4.18.1; the proxy `.mod` of `cqrs-htmx/setup/v4@v4.18.1` requires `go-appkit v0.13.0` and its `@latest` is v4.18.1 (hash `619ddb57`); `setup/run_appkit.go:145-146` at that tag carry `Metrics` and `Version`.
- Pin facts: `security/go.mod` requires core v0.13.1 (so do the other seven satellites); `integration/go.mod` pins cqrs v0.11.0; `git show cqrs/v0.11.0:cqrs/go.mod` says `go 1.27.2`, no `toolchain`, no `replace`.
- API delta of the tag: `diff` of the two `go doc -all` files from the earlier session: 0 removed, 62 added lines.
- Guards after the claim edits: `check-pin-drift.sh` exit 0 (34 OK), `check-features-claims.sh` exit 0 (10 claims), `check-consumer-claims.sh` exit 0 (9 OK), `check-module-inventory.sh` exit 0, `check-status-index.sh` exit 0, `check-routed-destinations.sh` exit 0.
- Slow guards: `check-gosum-canonical.sh integration` exit 0 at 04:59 ("go.sum agrees with proxy + sumdb"). `check-go-tidy-stable.sh` exit 1 at 04:59: `integration` only, four `go.sum` lines that tidy removes.
- The daemon: `/etc/projects-management-automation/service.yaml` contains `"auto_push":false`; the service process (PID 2054) had run 131,767 seconds at 03:15 (start about 2026-12-02 14:41); its journal since 14:41 that day holds one `pushed=0` startup-sweep line and no push line at all; this repo's log shows its `chore: auto-commit` commits at 22:43:01, 00:47:21, 01:28:43, 01:34:33 (all four in the journal), 03:57:14, 04:08:51, 04:26:29, 05:11:57 and 05:27:34.
- Pushes: the `origin/master` reflog shows "update by push" at 19:13:10, 20:17:36, 20:43:38 and 22:43:30 on 2026-12-03 and at 05:13:20 on 2026-12-04, all from this checkout.
- Hooks: `git config --list --show-origin | grep -i hooks` prints nothing; `git rev-parse --git-path hooks` is `.git/hooks`; `.git/hooks/pre-commit` is the inert stub (its own text says so); none of the four `hm_gitconfig` generations in the nix store contains `hooksPath`; SystemNix `platforms/common/programs/git.nix` has no such setting; the SystemNix checkout alone has it set locally (`.githooks`).
- New guard `scripts/check-foreign-tags.sh`: `--self-test` five of five ok (grammar leg and orphan leg fail as designed, the release window passes with its NOTE), real run "79 local tag(s) all belong to this repo", `shellcheck` exit 0.
- New guard `scripts/check-push-order.sh`: `shellcheck` exit 0; `--self-test` fails at its first verdict; real run on HEAD fails with `v0.13.1/ does not exist`. It is broken (section d).
- `git push --dry-run` and `git push --tags --dry-run` at 05:13: "Everything up-to-date", exit 0.
- `docs-gates freshness . --pre-flight` for the three new or rewritten TODO_LIST lines and for the index row of this report: SAFE, with `--replace` for the two rewritten rows. First attempts were UNSAFE (six historical items for the TODO lines, then two and one for the index row) and three rewordings were needed.
- `scripts/docs-annotate-pass.sh --apply` on the plan of record and TODO_LIST.md: OK and OK, exit 0; the three TODO_LIST lines are byte-identical to the pre-flighted candidates after formatting (three `grep -c -x -F -f` counts of 1).
- `docs-gates run .` at 05:33, after this session's edits: PASS freshness (this report: "0 unharvested open §f item(s)"), routing, stub, citations, stamps, vocabulary, agents. FAIL audit-all (100 unharvested items past the pinned `--audit-max=0`), FAIL annotate (8 findings, listed in section d), FAIL cadence (38 unarchived reports past the threshold 15, oldest 27 days). Log: `/tmp/appkit-tags/s3/docsgates-run.log`.
- A second session is active in this repo (the appshell design session): it added eight TODO_LIST rows (commit `6b53958bc`, 04:26:29) and edits its own status report.

**NOT verified here:**

- The result of CI run `47264955306`. By reading the local guards, two jobs are expected red (`go-tidy-stable` on the integration `go.sum` lines, `ci-preflight` by design); nothing of that run was read.
- The hermetic integration suite (`-race`), the integration lint and the fresh-`GOMODCACHE` `go get` of `cqrs@v0.11.0` were not run. The full `pre-tag-checks.sh` was not re-run after the claim edits.
- `shellcheck` on `scripts/pre-tag-checks.sh` was not run; only the two new scripts were checked.
- The three BuildFlow tools behind the 29 error findings (`todo-check`, `docs-gates` beyond the battery run above, `file-size-check`) were not drilled; `buildflow` itself was not run.
- AGENTS.md was changed only by the release-state truth pass (three edits). The environment facts found here (daemon, hooks) are NOT yet in it.
- Whether the 100 unharvested items and the 38 unarchived reports were already red before this session: not compared against an earlier run; the earlier session ran only the freshness gate. The eight annotate findings are new (the pin is 0).
- Who pushed `cqrs/v0.11.0` between 23:33 and 00:29 CET, and who pushed master at 05:13:20 CET: not the daemon (journal), not this session. Presumed the owner; not confirmed.

## a) Fully done

1. **AGENTS.md release claims brought level.** "Latest per module" names `cqrs v0.11.0`; the consumer claim reads `setup/v4.18.1 (2026-11-24, published-tag verified) pins core v0.13.0` and keeps the guard's anchors; a dated bullet records the 2026-12-03 cqrs v0.11.0 release. Daemon commit `f316682cb` (03:57:14). Evidence: `check-pin-drift.sh` 34 OK, `check-consumer-claims.sh` 9 OK.
2. **FEATURES.md brought level.** "Shipped through cqrs **v0.11.0**" with the v0.11.0 summary; the security pin v0.13.1; the Consumers block at v0.13.0, `setup/v4.18.1`, `run_appkit.go:145-146`; the audit example marked `(v0.11.0)` instead of `(unreleased)`. Same commit. Evidence: `check-features-claims.sh` 10 claims green.
3. **`docs/MODULE_INVENTORY.md` regenerated** with `./scripts/module-inventory.sh` (cqrs/v0.11.0, "As of 2026-12-04_02:58 UTC"); `check-module-inventory.sh` OK. Daemon commit `aeacb4fc2` (04:08:51).
4. **TODO_LIST.md updated.** The row "cqrs: adopt the native query log" is closed with receipts (the three in-repo legs done; `query.WithClientID` stamping has no site in this module, zero hits; the cross-repo legs stay with cqrs-htmx); a "Updated: 2026-12-04" header entry; the v1.0.0 exit-criteria row now says `setup/v4.18.1` pins core v0.13.0. Pre-flight SAFE, byte parity after formatting. Daemon commit `c36601bfd` (05:11:57).
5. **Plan of record annotated in place** (`docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md`): a dated update in the header, the 9.4 re-pin row, a section 10 row "cqrs re-pin", a section 11 errata bullet. Same commit.
6. **`scripts/check-foreign-tags.sh` written and proven**: grammar leg, orphan leg, release-window NOTE, `--self-test` in a scratch clone, fix recipe in the header. Same commit. Not wired into any venue yet (section b).
7. **Two environment facts established from primary sources:** the daemon commits and never pushes; the tracked commit hooks do not run in this checkout.
8. **Post-push canonical check green** for integration against proxy and sumdb (04:59:13).
9. **This report indexed** as the first row of the Current table in `docs/status/README.md` (pre-flight SAFE, byte-identical row); `check-status-index.sh` OK.

## b) Partially done

| Item                                | Works now (evidence)                                                                                     | Still open                                                                                                                                                                                                                                                  | Blocker           | Effort |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | ------ |
| CI green on master                  | Claims levelled, tag on origin, run `47264955306` in flight                                              | `check-go-tidy-stable.sh` fails on `integration`: four `go.sum` lines that tidy removes (`a-h/templ v0.3.1100`, `go-cqrs-lite/catalog/v4 v4.15.1`, each with its `/go.mod` hash), so the `go-tidy-stable` job should be red on the new run; result not read | None              | S      |
| Corrections of the 01:15 report     | Eight false "the daemon pushed it" claims are struck and replaced with the evidence (commit `c36601bfd`) | The strike tails say "Correction 2026-12-04: ..." and no verdict marker the annotate gate knows, so the gate reports seven "struck item with no verdict marker" findings (section d)                                                                        | Stop instruction  | S      |
| Foreign-tag guard                   | Script, self-test five of five, real run green, shellcheck 0, committed                                  | Not in the `pre-tag-checks.sh` loop, not named in `tag-module.sh`, no `.githooks/pre-push`, no AGENTS line                                                                                                                                                  | Stop instruction  | S      |
| Push-order guard                    | Script written, shellcheck 0, its self-test harness runs and caught the bug                              | BROKEN: the core pin parses into one field, so the tag becomes `v0.13.1/`; self-test fails at verdict one; real run fails on every core pin. The fix is known (a non-whitespace field separator in `pins()`)                                                | Stop instruction  | S      |
| Release close-out of cqrs v0.11.0   | Tag, proxy, gosum-canonical, claims, inventory, TODO row, plan                                           | Hermetic integration suite and lint, fresh `go get`, tidy-stable, one full green gate run                                                                                                                                                                   | Load 285 at 05:11 | M      |
| Docs health of this session's edits | Freshness, routing, index row, byte parity all green                                                     | The `annotate` gate is red on this session's own corrections; `audit-all` (100) and `cadence` (38 reports) are red and were not triaged                                                                                                                     | Stop instruction  | S to M |
| Evidence hygiene                    | The durable tag backup of the earlier session exists                                                     | Every log of this session is again under `/tmp/appkit-tags/s3`                                                                                                                                                                                              | None              | S      |

## c) Not started

- The `.githooks/pre-push` hook (foreign tags plus push order as a thin dispatcher over the two scripts). Designed only.
- Wiring the two guards into `scripts/pre-tag-checks.sh` and `scripts/tag-module.sh`.
- AGENTS.md truth pass for the environment: the daemon does not push (three bullets say it does), the hooks are not live (one bullet says they are), the foreign-tag gotcha, the hand-written guard count, the four lines the earlier passes owed.
- The integration tidy that removes the four `go.sum` lines.
- The BuildFlow error findings: `todo-check` (2), `file-size-check` (24 files), and the two pre-existing `docs-gates` debts (100 unharvested items, 38 reports to archive).
- `shellcheck` on `scripts/pre-tag-checks.sh`; the unused `workgo_n` in `scripts/check-go-directives.sh`; the 20 warnings.
- The harvest of both reports' section f into TODO_LIST.md (only the closed row and the header entry landed).
- The scan of the sibling checkouts for foreign tags; the hunt for the entry vector.
- The two stale local branches and their git-town parent entry.
- The upstream proposal (foreign tags and push order as BuildFlow steps).

## d) Totally fucked up

1. **The 01:15 report says in eight places that the daemon pushed the release tag and master. That is false.** The daemon's config has `auto_push: false`, its journal shows no push since its 2026-12-02 14:41 start, and every push in the reflog came from this checkout ~~by hand~~, Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that line was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the release tag by elimination because git keeps no push log; the daemon does not push. Root cause: AGENTS.md says "the daemon pushes tags" in three bullets and I repeated it without reading the daemon's config. The report is corrected inline; AGENTS.md is not, so the next session inherits the same myth until item 7 of section f lands.
2. **My corrections turned the `annotate` gate red.** The eight inline corrections in the 01:15 report strike the false text and append "Correction 2026-12-04: ...", which is not one of the verdict phrases the gate recognises (`done at`, `done`, `Won't implement`, `NOT-DO`, `**→ ...**`, `Superseded`). `docs-gates run .` reports seven "struck item with no verdict marker" findings on lines 48, 82, 83, 84, 89, 99 and 188 of that report, past a pin of 0. An eighth finding is older: line 11 of the same report names the foreign probe tag `catalog-v471-tmp` in backticks and the gate reads it as a tag claim ("does not exist"). Both were committed and pushed at 05:13 (`c36601bfd`). Fix is mechanical (section f, item 2). Severity low (a local BuildFlow gate), but it is a regression of my making.
3. **The tracked commit hooks do not run.** `core.hooksPath` is set in no git config file this checkout reads; `.git/hooks/pre-commit` is an inert stub. Nothing of `.githooks/pre-commit` (directives, dependabot parity, workspace charter, SSE protocol, agents deps, module licences, features claims, response drain, staged tidy-stability, `bash -n`, touched-module build) has run for a commit in this repo, while AGENTS.md calls them LIVE. Severity medium: most classes have a CI twin, but the pre-commit legs added on 2026-11-23 guard nothing. Since when: unknown; none of the four home-manager generations carries the key, so it most likely lived in `~/.gitconfig` and was lost when a tool rewrote that file. Owner-side fix (SystemNix module or per checkout).
4. **`scripts/check-push-order.sh` is committed broken** (`c36601bfd`): it fails every core pin. It is wired nowhere, so nothing consumes it, but it sits under a `check-` name in `scripts/` and history calls it "chore: auto-commit 6 changed file(s)". The self-test did its job; the stop instruction landed before the fix.
5. **`integration/go.sum` carries four fossilized lines.** `check-go-tidy-stable.sh` is red on them (seen at 00:16 as a two-line diff, at 04:59 as four). With the claims levelled this is the one real red leg left, and it keeps the `go-tidy-stable` CI job red on the run that the 05:13 push started.
6. **Two sessions edited TODO_LIST.md within minutes of each other** (the appshell session's eight rows at 04:26, my three lines shortly after). No edit was lost (byte parity proven after formatting), but nothing announces an active session, and my first attempt addressed a row by line number and hit the wrong one after the insert.
7. **My own mistakes this session:**
   - I annotated a report without looking up the judge's verdict vocabulary first. The docs-health skill says the judge recognises the rendered phrase, never the intent; I ran only `freshness` before the stop and the full battery only after.
   - Evidence again under `/tmp` (`/tmp/appkit-tags/s3`), the habit three reports of this series already flagged.
   - A line-number `sed` on TODO_LIST.md produced a candidate from the wrong row; caught by a count check before anything was written.
   - Two em dashes in the first draft of the new guard script; removed before the shellcheck run.
   - `env | grep` is blocked in this permission mode; switched to `printenv`.
   - The first docs-gates pre-flight judged two rewritten rows as new lines and reported six false drifts; `--replace` is the right flag for a rewritten line.
   - About twenty minutes went into SystemNix (another repo) tracing `hooksPath` before any of it was written down.
   - Sequencing: the edits that level the claims landed, but the report was again written on request rather than at the moment the facts settled.

## e) What we should improve

1. **Read the machine before describing it.** The daemon's config and journal cost two commands and overturned a claim that AGENTS.md had carried for weeks. Any "X pushes", "X runs" sentence gets its source and a date.
2. **Run the whole `docs-gates` battery, not only `freshness`, after touching a report.** The annotate gate is where a hand-written strike surfaces; it costs under a second.
3. **Environment claims in AGENTS.md need a re-verify date.** "Hooks are LIVE" and "the daemon pushes tags" both rotted silently; a dated line is checkable, an undated one is folklore.
4. **One home for "what leaves the checkout" guards: a pre-push hook.** Foreign tags and push order both belong in front of `git push`, where `git town sync` and the release ritual pass.
5. **A `--self-test` flag on every new guard.** The push-order self-test caught a parse bug within a minute of writing it; the foreign-tag self-test produced the born-red proof the report format asks for.
6. **Evidence under `~/.cache/go-appkit/<topic>/` from the first command**, and the AGENTS line that says so. Owed since the seventh pass of the native-query-log series.
7. **A convention for concurrent sessions in one repo**: re-read a living doc right before every edit, land with content anchors, prove parity after; a visible "session active" note would cost one line.
8. **Name the guard loop, not its size.** "The thirteen standing guards" is false (seventeen run) the moment a guard is added.
9. **The daemon's commit messages.** Its journal shows the message generator failing (`dial tcp 127.0.0.1:52625: connect: connection refused`) and falling back to "chore: auto-commit N changed file(s)"; real fixes land under that text.

## f) Up to 31 things to get done next

Impact first. Items 1 to 7 finish this session's work; none is in TODO_LIST.md yet.

1. ~~Fix `pins()` in `scripts/check-push-order.sh` (one non-whitespace separator per pin), self-test five of five, real run green on HEAD. Critical, S, Bug.~~ done — push-order guard fixed: rewritten pins() with self-test 12 of 12 and a green real run (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:45) <!-- fresh:skip -->

2. ~~Repair the eight `annotate` findings in the 01:15 report: render each correction tail as `**→ corrected 2026-12-04: ...**` (the recognised verdict form) on lines 48, 82, 83, 84, 89, 99, 188, and take line 11's `catalog-v471-tmp` out of backticks; `docs-gates run .` shows `annotate` green again. Critical, S, Documentation.~~ done — the eight annotate findings in the 01:15 report are repaired and the gate reads CLEAN again (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:47) <!-- fresh:skip -->

3. ~~Integration: hermetic `GOWORK=off GOTOOLCHAIN=go1.27.4 go mod tidy` in `integration/` to drop the four `go.sum` lines, `check-go-tidy-stable.sh` green, then the `go-tidy-stable` job green on the next push. Critical, S, Quality.~~ done — hermetic tidy dropped the stale integration go.sum lines; tidy-stable, gosum-canonical and the CI job green (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:48) <!-- fresh:skip -->

4. ~~Read CI run `47264955306` job by job (`gh run view <id> --repo LarsArtmann/go-appkit > file`); rerun a failed job only for a network flake; expected reds after item 3: `ci-preflight` alone. Critical, S, Quality.~~ done — CI run 47264955306 read job by job: 46 jobs, 43 green, one skipped, two red (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:23) <!-- fresh:skip -->

5. ~~Wire both guards: `check-foreign-tags.sh` and `check-push-order.sh` into the standing-guard loop of `scripts/pre-tag-checks.sh` (loop plus header), and the push-order call in front of the push in `scripts/tag-module.sh`. Critical, S, Feature.~~ done — both guards wired into scripts/pre-tag-checks.sh and scripts/tag-module.sh (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:54) <!-- fresh:skip -->

6. ~~Write `.githooks/pre-push` as a thin dispatcher (foreign tags when tags are pushed, push order when master is pushed); it stays inert until item 8 is decided. High, S, Feature.~~ done — .githooks/pre-push written as the thin dispatcher (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:50) <!-- fresh:skip -->

7. ~~AGENTS.md truth pass (167 of 220 lines today): the daemon does not push (three bullets), the hooks are not live (one bullet), the foreign-tag gotcha with the two guards and the self-test flags, the guard-loop wording, the four owed lines (client-id stamping has no site in this module; the `cqrs/audit.go` top comment names the native writer; go-cqrs-lite pins are invisible to `check-pin-drift.sh`; evidence off `/tmp`). High, S, Documentation.~~ done — the AGENTS.md truth pass landed, eight lines rewritten and four bullets added (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:10) <!-- fresh:skip -->

8. ~~Owner: restore `core.hooksPath=.githooks` (SystemNix module or per checkout), or decide the hooks stay off and `buildflow` by hand is the gate; TODO row with `repo: SystemNix`. High, S, Infrastructure.~~ routed to TODO_LIST "Machine-wide commit-hook wiring for the fleet" (TODO_LIST.md:65; judged 2026-12-15) <!-- fresh:skip -->

9. ~~Hermetic integration suite (`GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` in `integration/`), the integration lint under a quiet box, and the fresh-`GOMODCACHE` `go get github.com/larsartmann/go-appkit/cqrs@v0.11.0`. High, M, Quality.~~ done — release close-out green: hermetic -race suite, vet, lint, fresh-GOMODCACHE go get of cqrs@v0.11.0 (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:57) <!-- fresh:skip -->

10. ~~One full green run of `./scripts/pre-tag-checks.sh cqrs/v0.11.0` after items 3 and 5 (the tag shipped without one). High, S, Quality.~~ done — the full pre-tag gate ran green for cqrs/v0.11.0, the run the tag shipped without (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:57) <!-- fresh:skip -->

11. ~~Harvest section f of this report and of the 01:15 report into TODO_LIST.md, deduped against the appshell rows, every line pre-flighted (`--replace` for a rewritten row). High, M, Documentation.~~ done — the harvest batch landed: eleven rows, six extensions and one ROADMAP line, with the pre-flight record (2026-12-15_07-25_manager-judge-session-142-strikes-harvest-batch-landed-stale-citations-repointed-parallel-manager-owns-the-floor-train-status-and-next-40.md:29) <!-- fresh:skip -->

12. ~~The two older `docs-gates` debts, as their own docs-health pass: 100 unharvested items (`audit-all`, pin 0) and 38 unarchived reports (`cadence`, threshold 15). High, L, Documentation.~~ routed to TODO_LIST "Docs-gates hygiene pair (docs-health audit 2026-11-21)" (TODO_LIST.md:129; judged 2026-12-15) <!-- fresh:skip -->

13. ~~`buildflow -s todo-check --format finding`; read `httpx/httpxtest/assert_test.go` lines 13 and 48; fix the text or file a BuildFlow issue. High, S, Quality.~~ done — todo-check at 0 findings after the rename and two reworded comments in httpx/httpxtest/assert_test.go (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:58) <!-- fresh:skip -->

14. ~~`shellcheck scripts/pre-tag-checks.sh`; remove the unused `workgo_n` in `scripts/check-go-directives.sh`; then `buildflow -s shellcheck --format finding` for the remaining warnings. Medium, S, Quality.~~ done — shellcheck is at 0 findings on every script and hook (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:56) <!-- fresh:skip -->

15. ~~`file-size-check` (24 files over 350 lines): owner decision (question 2), then split or configure. High, L, Refactor.~~ done — the file-size gate is at 0 findings after all 24 oversized files were split (2026-12-05_20-20_manager-session-11-splits-done-file-size-zero-docs-named-again-lints-green-pretag-green-four-reports-resolved-by-judge-pipeline-nothing-committed-since-0207-status-and-next-30.md:54) <!-- fresh:skip -->

16. ~~Find the entry vector of the 1030 foreign tags (question 3); until known, `check-foreign-tags.sh` is the net. High, M, Bug.~~ done — the entry vector is proven: one git fetch without --no-tags from cqrs/ at 17:35 on 2026-12-03 (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:65) <!-- fresh:skip -->

17. ~~Scan the sibling checkouts (go-cqrs-lite, cqrs-htmx, PapDashboard, BuildFlow) for local tags missing on their origin: `git for-each-ref` against `git ls-remote --tags origin`. Medium, S, Bug.~~ done — the four sibling checkouts scanned against their origins on 2026-12-06: go-cqrs-lite 1708=1708, cqrs-htmx 273=273, PapDashboard 3=3, BuildFlow 7=7, no tag missing on an origin (2026-12-06_18-35_manager-session-12-judge-pipeline-332-verdicts-15-reports-archived-27-rows-harvested-daemon-recovered-and-pushed-status-and-next-46.md:258) <!-- fresh:skip -->

18. ~~Decide `sync-tags` in `git-town.toml` and write the answer into the release ritual (carried: 01:15 question 3). Medium, S, Process.~~ done — sync-tags=false decided and set in git-town.toml, proven with dry runs, stated in the release ritual and the AGENTS.md foreign-tags bullet (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:66) <!-- fresh:skip -->

19. ~~Draft the upstream ask: foreign tags and push order as BuildFlow steps (fleet value); filing stays the owner's. Medium, S, Feature.~~ done — the upstream ask filed as LarsArtmann/BuildFlow#140, "add three guard steps: git-substitution-guard, foreign-tags, push-order", open with no duplicate issue (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:34) <!-- fresh:skip -->

20. ~~A daily venue for `check-features-claims.sh` and the newest-published leg of `check-consumer-claims.sh` (CI schedule or pre-commit), so a claim cannot rot for ten days. Medium, M, Quality.~~ routed to TODO_LIST "Claims guards: a same-day venue for" (TODO_LIST.md:51; judged 2026-12-10) <!-- fresh:skip -->

21. ~~One release-window shape for `check-go-tidy-stable.sh` and `check-gosum-canonical.sh` (today one goes red, the other says DEFERRED). Medium, S, Quality.~~ routed to TODO_LIST "check-go-tidy-stable.sh: release-window shape" (TODO_LIST.md:53; judged 2026-12-10) <!-- fresh:skip -->

22. ~~A committed self-test for the tagged-artifact section of `pre-tag-checks.sh` (the floor check drifted for ten days). Medium, S, Quality.~~ routed to TODO_LIST "Pre-tag gate: a committed self-test for" (TODO_LIST.md:52; judged 2026-12-10) <!-- fresh:skip -->

23. ~~Move `/tmp/appkit-tags`, `/tmp/appkit-tags/s3` and `/tmp/appkit-ci` to `~/.cache/go-appkit/tag-cleanup-2026-12-03/`; trash the extracted `cqrs/v0.10.0` tree under `/tmp/appkit-tags/old`. Low, S, Cleanup.~~ moot — the /tmp/appkit-tags, /tmp/appkit-tags/s3 and /tmp/appkit-ci trees were gone by 2026-12-04 11:50 before any move, so nothing was left to relocate and the standing fix is the evidence-off-/tmp rule (AGENTS.md:103; 2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:16) <!-- fresh:skip -->

24. ~~Delete or keep `chore/otel-go-floor` and `chore/otel-go-floor-2` and the `git-town-branch.chore/otel-go-floor.parent` entry. Low, S, Cleanup.~~ routed to TODO_LIST "Two stale local branches: chore/otel-go-floor and" (TODO_LIST.md:134; judged 2026-12-10) <!-- fresh:skip -->

25. ~~The daemon's message provider at `127.0.0.1:52625` is refused (journal); owner-side: bring it back or accept heuristic messages. Medium, S, Process.~~ routed to TODO_LIST "Automation asks, six legs" (TODO_LIST.md:169; judged 2026-12-15) <!-- fresh:skip -->

26. ~~A concurrent-session protocol for this repo (section d, item 6), written into AGENTS.md. Medium, S, Process.~~ done — the concurrent-session protocol is written into AGENTS.md as its own bullet beside the filings race (AGENTS.md:131) <!-- fresh:skip -->

27. ~~Carried from the 01:15 report, not re-verified: the 48 erraudit warnings (one triage), the 17 library-policy warnings (a verdict per line), `encoding/json/v2` in `config/file.go` and `httpx/bind.go`. Low, M, Quality.~~ routed to TODO_LIST "erraudit: triage the 48 warnings" (TODO_LIST.md:142; judged 2026-12-10) <!-- fresh:skip -->

28. ~~Carried: a retry or an annotation for the `sum.golang.org` stream error in `proxy-smoke`. Low, S, Quality.~~ routed to TODO_LIST "proxy-smoke: retry or annotate the sum.golang.org" (TODO_LIST.md:54; judged 2026-12-10) <!-- fresh:skip -->

29. ~~Carried, owner-only: the `SSH_PRIVATE_KEY` Actions secret (the existing P1 row). Medium, S, Infrastructure.~~ routed to TODO_LIST "CI: restore the SSH_PRIVATE_KEY Actions secret" (TODO_LIST.md:61; judged 2026-12-10) <!-- fresh:skip -->

30. ~~Carried: the quiet-run ceiling (time-boxed pinned run). Medium, S, Process.~~ routed to TODO_LIST "quiet-run ceiling: decide a time-boxed pinned run" (TODO_LIST.md:144; judged 2026-12-10) <!-- fresh:skip -->

31. ~~Carried from the eleventh pass, not re-verified: go-cqrs-lite CI run `47138610305`, the go-cqrs-lite Benchmarks workflow, the cqrs-htmx root release and stage 2, the recipe 2.53 snippet check. Low, M, Quality.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-15) <!-- fresh:skip -->

## g) Questions I can not answer myself

1. **Are the commit hooks off on purpose?** `core.hooksPath` is set in no git config file this checkout reads, so `.githooks/` has not run for any commit here, while AGENTS.md calls the hooks live. Did you remove the override (you now run `buildflow` by hand before pushing), or should it come back, machine-wide through SystemNix or per checkout? What I tried: every config origin (`git config --list --show-origin`), all four `hm_gitconfig` generations in the nix store, SystemNix `platforms/common/programs/git.nix`, the SystemNix checkout (has it set locally), the text of `.git/hooks/pre-commit` (calls itself inert).
2. **`file-size-check`: split the 24 files or configure the tool?** Carried from the 01:15 report, still open, and it keeps a plain `buildflow` run at exit 1. Splitting is API-neutral but touches the file tables in the docs and the art-dupl baseline; a threshold in `.buildflow.yml` is a policy call.
3. **Did you run the two pushes I can not attribute, and did you import the go-cqrs-lite tags?** Answered 2026-12-04 by the gate finding: the pre-tag gate itself pushed (verified against the script the first session ran: `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57)), the gate run of 00:16 to 00:22 CET published the release tag `cqrs/v0.11.0` by elimination because git keeps no push log, and the daemon does not push. `cqrs/v0.11.0` reached origin between 23:33 and 00:29 CET and master went out at 05:13:20 CET; neither was the daemon and neither was this session. And the 1030 foreign tags were in this checkout by 17:36 CET on 2026-12-03. What I tried: the daemon journal (no push), the `origin/master` reflog, `FETCH_HEAD`, the tag reflogs (none exist), the zsh history.

## Notes for the harvest

Section f carries `<!-- fresh:skip -->` on every item, as the earlier reports of this series do. The items are open. Of TODO_LIST.md only the closed cqrs row and the 2026-12-04 header entry landed; the rows for items 3 to 26 are not written.
