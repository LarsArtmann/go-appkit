# go-appkit: foreign tags blocked the release push, cqrs v0.11.0 is published, CI stays red on stale release claims: status and next 50

- **Written:** 2026-12-04 01:15 CET (owner stop instruction: status now, then wait)
- **Window:** this session 2026-12-03 23:51 to 2026-12-04 01:15 CET
- **Relates to:** [the eleventh pass](2026-12-03_20-33_SUPERB-native-query-log-eleventh-pass-gcl-wave-complete-appkit-cqrs-written-status-and-next-50.md) (it wrote the cqrs adoption and cut the tag; this session unblocked its push half)
- **Owner instruction of this session:** "fix", with the pasted terminal output of a full `buildflow` run (exit 1, 29 error findings), a successful `git push`, and a failed `git sync` whose `git push --tags` was rejected with `Internal Server Error` on about 800 tags
- **HEAD at report time:** `88454063c` (daemon auto-commit of this session's one file edit), master 1 commit ahead of `origin/master` (`4ca57994d`), working tree clean

## Verdict in one paragraph

The failed `git sync` had one cause and it is removed: this checkout carried **1030 tags of the go-cqrs-lite repo** (storage, stack, cmd, event, catalog, metaengine, root `v1.x` to `v4.0.0`, a probe tag named `catalog-v471-tmp`, ...) beside its own 78, so every `git push --tags` tried to upload the go-cqrs-lite history and died after five minutes with a GitHub 500 per ref. All 1030 are deleted locally after a name-and-SHA cross-check against go-cqrs-lite (local and origin), with a restore list kept under `~/.local/state`. The release tag `cqrs/v0.11.0` is **on origin and served by the proxy** ~~(the daemon pushed it minutes after the cleanup)~~ (correction 2026-12-04: not the daemon; its config has had `auto_push: false` since 2026-12-02 14:41 and its journal shows no push at all, so ~~a manual `git push` outside this session published it~~, Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that pushing hint was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the tag (integration pinned it, the tag was local-only, origin was reachable, it was on origin by 00:29, and no CI run followed the tag-only push), by elimination because git keeps no push log; the daemon does not push.), the interrupted sync is finished, and integration's `go.sum` verifies against proxy and sumdb. **CI on master is still red**, now for a second reason that is not fixed: the release-state claims (AGENTS "Latest per module", FEATURES "Shipped through cqrs", the consumer and security pins, the module inventory) still name the previous versions, and I stopped before editing them. I also found and fixed a stale floor check in `scripts/pre-tag-checks.sh` that would have failed every satellite tag of this repo.

## Scope line: what this report verified, and what it did not

**Verified here (fresh commands in this session):**

- Tag state: `git for-each-ref refs/tags` against `git ls-remote --tags origin`: 1109 local, 78 on origin, 78 identical, 1031 local-only, 0 same-name-different-SHA (`/tmp/appkit-tags/classified.tsv`).
- Foreign set: 1030 of the 1030 candidates exist in `/home/lars/projects/go-cqrs-lite` and on its origin with the same name and the same SHAs (`/tmp/appkit-tags/build-foreign-list.sh`, both "count: 0" lines).
- Deletion: 1030 `Deleted tag` lines, 0 failures (`/tmp/appkit-tags/delete-output.txt`); 79 local tags after; `git push --tags --dry-run` listed only `cqrs/v0.11.0`.
- CI: `gh run view 47209694682` and `--log-failed` (819 lines, `/tmp/appkit-ci/failed.log`); three failed master runs in the list (`47171286148`, `47183379682`, `47209694682`).
- Tag published: `git ls-remote --tags origin cqrs/v0.11.0` returns `75607d7e` (tag) and `193eb053d` (commit); the proxy `.info` answers version v0.11.0 with origin hash `193eb053d`.
- Sync: `git town continue` exit 0 ("Everything up-to-date"); `git town status`: "finished successfully".
- `./scripts/check-gosum-canonical.sh integration` after the push: exit 0, "integration go.sum agrees with proxy + sumdb".
- `./scripts/pre-tag-checks.sh cqrs/v0.11.0`, run 00:16 to 00:22 CET: exit 1, log `/tmp/appkit-tags/pretag-baseline.log` (6 failing legs, 1 deferred, listed in b).
- API delta of the tag: `go doc -all` of `cqrs/v0.10.0` (git archive) against the working tree: 0 removed lines.
- The floor fix: the tagged-artifact section of the script, extracted and run alone: OK for `cqrs/v0.11.0`, `v0.13.1`, `docs/v0.3.4`, `httpx/v0.2.0`; FAIL for `v0.1.0` (`go 1.26.3`).
- Claim facts: the proxy `.mod` of `cqrs-htmx/setup/v4@v4.18.1` requires `go-appkit v0.13.0`; `security/go.mod` requires `v0.13.1`; `run_appkit.go:145-146` carry `Metrics`/`Version` at that tag.

**NOT verified here:**

- No CI run exists for the state after the tag push (nothing was pushed since; master is one commit ahead locally). "The next run fails on pin-drift until the claims change" is read from `check-pin-drift.sh`, not observed.
- The hermetic integration suite (`-race`) and the integration lint were not run after the tag went public. The eleventh pass's lint verdict was a timeout.
- `check-go-tidy-stable.sh` was not re-run after the proxy had the tag. At 00:16 it reported a two-line `go.sum` diff for `integration`.
- The entry vector of the 1030 foreign tags is unknown.
- The three BuildFlow tools that carry the 29 error findings (`file-size-check`, `docs-gates`, `todo-check`) were not drilled into. My reading of the two todo-check lines as garbled comes from the pasted summary, not from `--format finding` output.
- `shellcheck` on the edited script (only `bash -n`).
- Whether other checkouts carry the same foreign tags.
- Everything the eleventh pass reported about the cqrs module itself (suite green under `-race`, lint 0, cqrs-lint clean): inherited, not re-run.
- Other repos (go-cqrs-lite CI run `47138610305`, the cqrs-htmx root release): out of scope, not looked at.

## a) Fully done

1. **Root cause of the failed push named.** 1030 go-cqrs-lite tags sat in this checkout (packed into `packed-refs` at 2026-12-03 17:36:57 CET, so the import happened at or before that time). `git push --tags` pushes every local tag, the pack carried a foreign history, GitHub answered `Internal Server Error` on each ref, and `git town sync` stayed interrupted.
2. **Every foreign tag cross-checked before deletion.** All 1030 exist in the go-cqrs-lite checkout (1703 tags) and on go-cqrs-lite origin (1703 tags) with identical name and SHAs, so nothing unique was deleted.
3. **Restore list written outside the repo and outside `/tmp`:** `/home/lars/.local/state/go-appkit-tag-cleanup-2026-12-03/foreign-tags.tsv` (name, tag-object SHA, peeled SHA, one-line restore hint per file header).
4. **1030 tags deleted; 79 remain** (78 on origin plus the release tag). `git push --tags --dry-run` then listed only `cqrs/v0.11.0 -> cqrs/v0.11.0`.
5. **CI failure explained.** In run `47209694682` four jobs fail on one line, `reading github.com/larsartmann/go-appkit/cqrs/go.mod at revision cqrs/v0.11.0: unknown revision cqrs/v0.11.0`: `go-tidy-stable`, `pin-drift`, `fleet-lint` (the integration lint), `test (./integration)` (vet). `proxy-smoke (config)` failed on a `sum.golang.org` HTTP/2 `INTERNAL_ERROR` (network, transient). `ci-preflight` is the designed red. Every other job was green, including the other modules' tests and proxy smokes.
6. **`cqrs/v0.11.0` is published.** Annotated, SSH-signed, on commit `193eb053d`, message "cqrs v0.11.0: native query-log writer, QueriesForUser/QueriesForActor, audit-log trim (additions-only API)". ~~The daemon pushed it between 00:05 and 00:21 CET, after the foreign tags were gone; I did not push it.~~ Correction 2026-12-04, verified against the daemon's config and journal: the daemon does not push (`auto_push: false` since 2026-12-02 14:41, zero push lines in its journal), so ~~a manual push outside this session carried it between 23:33 and 00:29 CET~~ (origin's tag list at 23:33 still lacked it; `/tmp/appkit-tags/classified.tsv` at 00:29 lists it as identical on both sides). Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that pushing hint was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the tag (integration pinned it, the tag was local-only, origin was reachable, it was on origin by 00:29, and no CI run followed the tag-only push), by elimination because git keeps no push log; the daemon does not push. The proxy serves it.
7. **Interrupted sync finished.** `git town continue`: `[master] git push --tags`, "Everything up-to-date", exit 0.
8. **Post-push canonical check green:** `check-gosum-canonical.sh integration`, exit 0 against proxy and sumdb.
9. **Pre-tag gate baseline taken** (exit 1, 00:16 to 00:22 CET). Eleven guards pass; the red legs are named in b.
10. **Stale floor check in `scripts/pre-tag-checks.sh` fixed** (daemon commit `88454063c`, not pushed). The tagged-artifact check took its floor from `go.work` (the max member directive, 1.27.4) instead of the published floor (root `go.mod`, `go 1.27`), so it would have failed `cqrs/v0.11.0` at `go 1.27.2` and core's own `go 1.27` tags. It now reads the root `go.mod`, the same source as `check-go-directives.sh`. Proof by the extracted section: four real tags pass, `v0.1.0` (`go 1.26.3`) fails.
11. **Facts for the release-state truth pass collected**, so the edits need no further lookup:
    - AGENTS.md line 30: "Latest per module: core v0.13.1, cqrs v0.10.0, ..." (the pin-drift claim anchor).
    - AGENTS.md consumer line: "setup/v4.18.0 (2026-11-23, published-tag verified) pins core v0.12.0"; newest published `setup/*` is `v4.18.1` (2026-11-24), which pins core v0.13.0.
    - FEATURES.md line 81: "Shipped through cqrs **v0.10.0**"; line 142: security pin "v0.13.0" while `security/go.mod` requires v0.13.1; line 402: "Consumed version: **`go-appkit v0.12.0`**" with `setup/v4.18.0`.
    - `docs/MODULE_INVENTORY.md` is generated (`./scripts/module-inventory.sh`) and stale for `cqrs`.
    - TODO_LIST.md row "cqrs: adopt the native query log" (P2) is still open; its acceptance criteria are met by the tag.

## b) Partially done

| Item                              | Works now (evidence)                                                                    | Still open                                                                                                                                                                                                                                                                                                                                      | Blocker                             | Effort |
| --------------------------------- | --------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- | ------ |
| CI green on master                | The `unknown revision` cause is gone (tag on origin, proxy `.info` OK)                  | The claims that four guards read are not edited: AGENTS "Latest per module" says `cqrs v0.10.0`, FEATURES says `v0.10.0`, consumer claims say `setup/v4.18.0` / `v0.12.0`, security claim says `v0.13.0`, inventory says `cqrs/v0.10.0`. `pin-drift` and `features-claims` fail in the other direction until then. No CI run after the push yet | None; stopped on instruction        | S      |
| Pre-tag gate for `cqrs/v0.11.0`   | 11 of 17 guards green at 00:16; gosum-canonical green after the push; floor check fixed | Red at baseline: `check-go-tidy-stable.sh` (integration, 2-line `go.sum` diff, not re-run since), `check-pin-drift.sh`, `check-consumer-claims.sh` (2 lines), `check-features-claims.sh`, `check-module-inventory.sh`. Four of the five are doc claims                                                                                          | The edits above                     | S      |
| Release close-out of cqrs v0.11.0 | Tag, proxy, integration `go.sum` canonical, `go doc` delta additions-only               | Hermetic integration suite; integration lint under a quiet box; fresh-`GOMODCACHE` `go get`; release-state docs; TODO row close-out; plan-of-record errata; the AGENTS lines the earlier passes owed                                                                                                                                            | Stop instruction; load 194 at 01:15 | M      |
| Evidence hygiene                  | Restore list is durable                                                                 | Classification tables, the baseline gate log, the CI log and the section-2 harness live in `/tmp/appkit-tags` and `/tmp/appkit-ci`; an extracted copy of `cqrs/v0.10.0` sits in `/tmp/appkit-tags/old`                                                                                                                                          | Not moved yet                       | S      |

## c) Not started

- Every release-state edit: AGENTS.md (claim line, release bullet, consumer claim), FEATURES.md (three lines), `docs/MODULE_INVENTORY.md` (regenerate), TODO_LIST.md (row close-out, "Updated:" header entry), plan of record (section 10 row, section 11 errata).
- The BuildFlow error findings from the pasted run: `file-size-check` (24 files over 350 lines), `docs-gates` (audit-all, cadence, freshness red), `todo-check` (2 "critical" lines in `httpx/httpxtest/assert_test.go`).
- The 20 shellcheck warnings, among them the unused `workgo_n` in `scripts/check-go-directives.sh`.
- A guard against foreign tags, the hunt for their entry vector, and the AGENTS gotcha line for the class.
- The audit of today's `go-mod-update` train (the daemon commits that rewrote 13 `go.sum` files) for fossilized junk lines.
- A CI rerun for the sumdb flake and a CI check of the final state.
- The two local branches `chore/otel-go-floor` and `chore/otel-go-floor-2` (their remotes are gone; one still has a git-town parent entry).
- The HARVEST of this report into TODO_LIST.md (the status-report skill's closing step).

## d) Totally fucked up

1. **Master was red for six hours with a pin to a tag that did not exist.** `integration/go.mod` pinned `cqrs/v0.11.0` while the tag was local-only; master was pushed four times in that state (~~daemon at 19:13, 20:17 and 20:43 CET, the owner manually at 22:43~~ correction 2026-12-04, verified against the daemon's config and journal: all four pushes at 19:13, 20:17, 20:43 and 22:43 CET came from this checkout by hand; the daemon does not push). Three CI runs failed. Root cause: the release order (master before tag) plus a tag push that could not succeed. Mitigation now in place: the tag is published. Still open: the stale claims.
2. **Every tag push from this checkout was broken, and I do not know since when or why.** The 1030 foreign tags were packed at 17:36:57 CET at the latest. ~~The daemon's own tag pushes must have failed the same way, since the release tag reached origin only after the cleanup.~~ Correction 2026-12-04, verified against the daemon's config and journal: the daemon pushes nothing, so there was no daemon tag push to fail; ~~the tag reached origin through a manual push after the cleanup.~~ Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that pushing hint was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the tag (integration pinned it, the tag was local-only, origin was reachable, it was on origin by 00:29, and no CI run followed the tag-only push), by elimination because git keeps no push log; the daemon does not push. Entry vector unknown: one remote (`origin`), no tag refspec, `FETCH_HEAD` shows origin only, tags have no reflog, the zsh history has no fetch command. Until the vector is known, the next release can hit the same wall.
3. **`cqrs/v0.11.0` shipped without a green pre-tag gate.** I ran the baseline gate before pushing, and ~~the daemon published~~ correction 2026-12-04, verified against the daemon's config and journal: ~~the tag was published by a manual push outside this session while it ran.~~ Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that pushing hint was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the tag (integration pinned it, the tag was local-only, origin was reachable, it was on origin by 00:29, and no CI run followed the tag-only push), by elimination because git keeps no push log; the daemon does not push. The gate was red on six legs at that moment. Five are doc-claim staleness and one the stale floor check; none points at a code defect in the tag (its API delta is additions-only, the CHANGELOG section is dated, the artifact carries no `toolchain` line and no filesystem `replace`). That is a fact about the six legs, not a green gate.
4. **The pre-tag gate was unusable for ten days and nobody noticed.** Since the 2026-11-23 floor-policy change it would have failed every satellite whose tidy-stable directive is below 1.27.4, and core at `go 1.27`. No tag was gated in that window (`cqrs v0.10.0` and `docs v0.3.4` "shipped in a window without a wave narrative"). Fixed in `88454063c`, unpushed, untested by shellcheck.
5. **Release claims rotted silently.** `check-consumer-claims.sh` has been red since 2026-11-24 (`setup/v4.18.1` published) and the FEATURES security pin since 2026-11-29. That guard runs only inside the pre-tag gate (it needs the sibling clones), so a ten-day-old false claim surfaced at release time.
6. **My own mistakes this session:**
   - Two broken classification attempts before the right one: an unsorted `join`, then an awk that printed the tag name twice instead of the SHAs. The second printed a 1,100-line "everything is local-only" table, which I first misread as a clobbered root tag `v0.1.1`. In truth origin never had a `v0.1.1`.
   - I assumed I controlled the push order. ~~AGENTS.md says the daemon pushes tags; deleting the foreign tags released that push at once.~~ Correction 2026-12-04, verified against the daemon's config and journal: AGENTS.md's "the daemon pushes tags" was stale (its `auto_push` has been false since 2026-12-02 14:41); ~~a manual push outside this session published the tag.~~ Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that pushing hint was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the tag (integration pinned it, the tag was local-only, origin was reachable, it was on origin by 00:29, and no CI run followed the tag-only push), by elimination because git keeps no push log; the daemon does not push. The gate-before-push sequence I intended did not happen.
   - `xargs` is blocked in this permission mode; one command was refused before I switched to a read loop.
   - I piped `gh run view ... | head -80` and lost the tail of the job list, then refetched to a file. AGENTS.md says never to pipe verification output.
   - I wrote all evidence to `/tmp`, which is the anti-pattern the seventh pass already recorded as "AGENTS line: verification logs off `/tmp`".
   - Sequencing: 85 minutes into the session the one set of edits that turns CI green is unwritten. I read status reports, guards and plans before writing the five claim lines.

## e) What we should improve

1. **A guard against foreign tags.** Rule: a local tag that is not on origin and whose commit no local branch reaches is foreign. Fail on it in `pre-tag-checks.sh` and before any `--tags` push. The check is fleet-relevant, so by the buildflow skill's rule it belongs in BuildFlow, with this repo's script as the interim.
2. **Tag-push mechanics.** `git town sync` pushes every local tag. The release ritual pushes named tags. One of the two should go (question 3).
3. **Release order under ~~a pushing daemon~~ (there is none, see the correction).** The pin bump into `integration/go.mod` must not reach origin before the tag does. ~~Either the daemon holds master pushes while a pinned family tag is local-only (`git ls-remote --tags origin <tag>` decides), or~~ the pin lands only after the tag push. Correction 2026-12-04, verified against the daemon's config and journal: the daemon pushes nothing; the rule binds whoever pushes by hand (owner, agent session), so the check belongs in front of `git push` (a pre-push guard), not in the daemon. Today's cost: three red CI runs.
4. **Release-window shape of the guards.** `check-gosum-canonical.sh` says DEFERRED in the window; `go-tidy-stable`, `pin-drift` and `features-claims` go red. Pick one shape and write it down.
5. **A self-test for the gate.** The section-2 harness I ran ad hoc (extract the tagged-artifact block, run it on known tags) is a cheap regression test and would have caught the floor drift on 2026-11-23.
6. **Daily checks for the claims.** The offline legs of `check-consumer-claims.sh` (newest published tag by `ls-remote`) and `check-features-claims.sh` could run in CI or pre-commit, so a claim cannot rot for ten days.
7. **Evidence off `/tmp`.** Third report in this series to say it; it should become an AGENTS line and a habit (`~/.cache/<topic>/`).
8. **Triage the 29 BuildFlow error findings as a decision, not a cleanup.** `file-size-check` (24 files) is a policy question; `todo-check`'s two "critical" lines look like a tool defect; `docs-gates` needs a docs-health pass. Until decided, a plain `buildflow` run exits 1 in this repo.
9. **History quality.** The daemon committed a real bug fix in the release gate as "chore: auto-commit 1 changed file(s) (heuristic)". The guard fix deserves a message that says what it fixed.
10. **Box load.** 114 at 00:16, 194 at 01:15, 210 to 300 earlier. The `quiet-run` gate at `--load-max 100` did not open all evening; the lint and perf verdicts that depend on it stay open.

## f) Up to 50 things to get done next

Impact first. Items 1 to 9 are the release close-out of this session; none is in TODO_LIST.md yet.

1. AGENTS.md: set "Latest per module" to `cqrs v0.11.0`, add the 2026-12-03 cqrs v0.11.0 release bullet (native query-log writer, `QueriesForUser`/`QueriesForActor`, trim passthroughs, the go-cqrs-lite wave pins, the foreign-tag incident), and move the consumer claim to `setup/v4.18.1 (2026-11-24, published-tag verified) pins core v0.13.0`. Critical, S, Documentation. <!-- fresh:skip -->

2. FEATURES.md: "Shipped through cqrs **v0.11.0**" with the v0.11.0 summary; security pin to v0.13.1; Consumers block to v0.13.0, `setup/v4.18.1`, `run_appkit.go:145-146`. Critical, S, Documentation. <!-- fresh:skip -->

3. Regenerate `docs/MODULE_INVENTORY.md` with `./scripts/module-inventory.sh`. Critical, S, Documentation. <!-- fresh:skip -->

4. Re-run `check-pin-drift.sh`, `check-features-claims.sh`, `check-consumer-claims.sh`, `check-module-inventory.sh`, `check-go-tidy-stable.sh` and `check-gosum-canonical.sh` until all are green. Critical, S, Quality. <!-- fresh:skip -->

5. Confirm CI green on the first pushed commit after the claims; rerun the failed jobs if the sumdb stream error repeats. Critical, S, Quality. <!-- fresh:skip -->

6. Hermetic integration suite after the tag is public: `GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` in `integration/`, plus `golangci-lint run ./...` there under the quiet gate. High, M, Quality. <!-- fresh:skip -->

7. Fresh-`GOMODCACHE` `go get github.com/larsartmann/go-appkit/cqrs@v0.11.0` in a scratch module. High, S, Quality. <!-- fresh:skip -->

8. TODO_LIST.md: close "cqrs: adopt the native query log" with receipts, add the 2026-12-04 "Updated:" entry, and harvest items 10, 11, 15 and 22 to 24 of this list into rows. High, S, Documentation. <!-- fresh:skip -->

9. Plan of record (`docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md`): a section 10 row and a section 11 errata line (the wave is four modules; `system.DomainConfig.QueryAudit` and the trim methods are published at v4.20.0; the go-appkit half of the section 9.4 re-pin row is done). Medium, S, Documentation. <!-- fresh:skip -->

10. Find the entry vector of the 1030 foreign tags: session logs and daemon logs around 2026-12-03 17:36 CET, BuildFlow's `go-mod-update` and `gomod-check` providers for a `git fetch` run inside the current checkout, release scripts that touch sibling checkouts. High, M, Bug. <!-- fresh:skip -->

11. Foreign-tag guard (rule in e1) in `pre-tag-checks.sh`, proposed upstream as a BuildFlow step. High, S, Feature. <!-- fresh:skip -->

12. AGENTS.md gotcha line for the class: symptom (`git push --tags` 500 wall, sync stuck, release tag blocked), detection, the backup path, the guard. AGENTS.md is at 166 of 220 lines. High, S, Documentation. <!-- fresh:skip -->

13. Decide the tag-push mechanics (question 3) and write the answer into the release ritual and `git-town.toml`. Medium, S, Cleanup. <!-- fresh:skip -->

14. Check the sibling checkouts (go-cqrs-lite, cqrs-htmx, PapDashboard, BuildFlow) for tags that are not on their origin. Medium, S, Bug. <!-- fresh:skip -->

15. Release-window rule for the daemon's master pushes while a pinned family tag is local-only (e3), written into the release ritual. High, S, Process. <!-- fresh:skip -->

16. `shellcheck` on the edited `scripts/pre-tag-checks.sh`, and a committed self-test of the tagged-artifact section (the section-2 harness). Medium, S, Quality. <!-- fresh:skip -->

17. The 20 shellcheck warnings, starting with the unused `workgo_n` in `scripts/check-go-directives.sh`: `buildflow -s shellcheck --format finding`, then fix. Medium, S, Quality. <!-- fresh:skip -->

18. `check-go-tidy-stable.sh`: give it the release-window DEFERRED shape of gosum-canonical, or document why it is red in the window. Medium, S, Quality. <!-- fresh:skip -->

19. Run the offline legs of `check-consumer-claims.sh` and `check-features-claims.sh` in CI or pre-commit. Medium, M, Quality. <!-- fresh:skip -->

20. The lines the earlier passes owed AGENTS.md: client-id stamping has no site in this module; the `cqrs/audit.go` top comment names the native writer; go-cqrs-lite pins are invisible to `check-pin-drift.sh`; verification logs off `/tmp`. Medium, S, Documentation. <!-- fresh:skip -->

21. Audit today's `go-mod-update` train (daemon commits `993746474`, `4ca57994d` and neighbours) for fossilized `go.sum` lines: hermetic `go mod tidy -diff` per module. At 00:16 thirteen modules were tidy-stable and `integration` showed a two-line diff. Medium, S, Quality. <!-- fresh:skip -->

22. `todo-check`: run `buildflow -s todo-check --format finding`, read `httpx/httpxtest/assert_test.go` lines 13 and 48, fix the text or file a BuildFlow issue if the excerpt is a tool defect. High, S, Quality. <!-- fresh:skip -->

23. `docs-gates`: run `docs-gates freshness . --audit-all`, `docs-gates cadence .` and `docs-gates freshness .`, then clear the three red gates with a docs-health pass. High, M, Documentation. <!-- fresh:skip -->

24. `file-size-check`: decide split or configure (question 2), then do it. High, L, Quality. <!-- fresh:skip -->

25. If the split is chosen: same-package file moves per module, one package comment per package, `docs/agents/module-details.md` file tables updated, art-dupl baseline re-checked, structure-linter run. High, L, Refactor. <!-- fresh:skip -->

26. `proxy-smoke`: a retry or a clear annotation for `sum.golang.org` HTTP/2 stream errors in the workflow. Low, S, Quality. <!-- fresh:skip -->

27. `ci-preflight`: restore the `SSH_PRIVATE_KEY` repo secret (owner-only; the existing P1 row). Medium, S, Infrastructure. <!-- fresh:skip -->

28. Move the evidence from `/tmp/appkit-tags` and `/tmp/appkit-ci` to `~/.cache/go-appkit/tag-cleanup-2026-12-03/` and trash the extracted `cqrs/v0.10.0` tree. Low, S, Cleanup. <!-- fresh:skip -->

29. Delete or keep the two local branches `chore/otel-go-floor` and `chore/otel-go-floor-2` (remotes gone) and the `git-town-branch.chore/otel-go-floor.parent` config entry. Low, S, Cleanup. <!-- fresh:skip -->

30. TODO_LIST.md row "Define v1.0.0 exit criteria for core": it still says `setup/v4.17.0` pins core v0.10.0; the consumer is at `setup/v4.18.1` on v0.13.0. Low, S, Documentation. <!-- fresh:skip -->

31. The 48 erraudit warnings: one triage. Most are by design (`errors.Join` in `Shutdown`, public functions returning a bare `error`); the three example mains with `fmt.Errorf ... %w` could use the family constructors. Low, M, Quality. <!-- fresh:skip -->

32. The 17 library-policy warnings: record a verdict per line (charm.land/log/v2 migration, the samber/do companions, the cqrs-htmx companion for the docs module) as a ROADMAP row or a declined note. Low, M, Documentation. <!-- fresh:skip -->

33. `encoding/json` to `encoding/json/v2` in `config/file.go` and `httpx/bind.go`: the auto-upgrade skipped both because it could not resolve the target type; evaluate by hand. Low, S, Quality. <!-- fresh:skip -->

34. The quiet-run ceiling (owner question 2 of the eleventh pass): decide a time-boxed pinned run, so lint and perf verdicts stop waiting on a gate that never opens. Medium, S, Process. <!-- fresh:skip -->

Carry-overs from the eleventh pass, untouched here and not re-verified: go-cqrs-lite CI run `47138610305`, the go-cqrs-lite Benchmarks workflow, the cqrs-htmx root release and stage 2, the recipe 2.53 snippet check.

## g) Questions I can not answer myself

1. **Where did the go-cqrs-lite tags in this checkout come from?** Did you, or a session you know of, import them today at or before 17:36 CET: a `git fetch <go-cqrs-lite path or URL> --tags` run inside `/home/lars/projects/go-appkit`, a release script, a BuildFlow step, the daemon? What I tried: `git remote -v` (origin only), `.git/config` (no tag refspec, no second remote), `FETCH_HEAD` (origin only, written 20:43), loose-ref times (all foreign refs were packed at 17:36:57, so the import time is only bounded from above), the zsh history (no fetch command; tool calls of agent sessions are not recorded there). Tags keep no reflog.

2. **`file-size-check`: split or configure?** BuildFlow fails the run with 24 files over 350 lines (`cqrs/eventservice.go` 759, `realtime/realtime_test.go` 782, `service.go` 421, ...). I can split them into same-package files (API-neutral, but it touches file tables in the docs and the art-dupl baseline), or leave them and set a threshold or exclusions in `.buildflow.yml`. This is a taste and policy call that reshapes 24 files.

3. **Should `git sync` keep pushing every local tag?** Today the default (`git push --tags`) turned a polluted checkout into a blocked release, and ~~the daemon's tag push~~ ~~a manual tag push~~ (correction 2026-12-04, verified against the daemon's config and journal: the daemon pushes nothing; Second correction 2026-12-04, verified against the script the first session ran: the pre-tag gate itself pushed; `scripts/check-gosum-canonical.sh` line 115 held `$(git push origin master $stuck_tag)` inside the echo of its DEFERRED branch, the shell ran the command substitution, and that pushing hint was live from `025c5c538` (2026-11-06 23:27, with backticks inside the double-quoted echo; `cd1b2e914` on 2026-11-07 01:12 rewrote them to the `$(...)` form, both are command substitutions) to `5350edd5b` (2026-12-04 13:22:57); the gate run of 00:16 to 00:22 CET published the tag (integration pinned it, the tag was local-only, origin was reachable, it was on origin by 00:29, and no CI run followed the tag-only push), by elimination because git keeps no push log; the daemon does not push.) published `cqrs/v0.11.0` while the pre-tag gate was red on stale claims. Options: keep it, or set `sync-tags = false` in `git-town.toml` and leave tag pushes to the release ritual and the daemon. Both are defensible; the second needs a rule for who pushes tags when the gate is red.

## Notes for the harvest

Section f carries the fleet's `<!-- fresh:skip -->` marker on every item, as the earlier passes of this series do, so this report does not change the freshness count by itself. The items are open. They are not in TODO_LIST.md.
