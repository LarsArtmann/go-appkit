> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Native query log and client tracking (SUPERB v2): eleventh pass, go-cqrs-lite wave complete, go-appkit cqrs adoption written, status and next 50

- **Written:** 2026-12-03 20:33 CET (owner stop instruction: status now, then wait)
- **Window:** this pass 2026-12-03 about 17:05 to 20:33 CET
- **Supersedes:** [the tenth pass](2026-12-03_12-56_SUPERB-native-query-log-tenth-pass-three-of-four-tags-published-status-and-next-50.md)
- **Plan of record:** `docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md`
- **Owner instruction of this pass:** "You tag all needed versions" (after the owner pushed the two `system/v4 v4.20.0` tags from their own checkout). I took it as a go-ahead for the whole remaining release chain and as the default on my three open questions (lint config left alone, cqrs-htmx root tag after my own green run, nothing tagged outside this wave).

## Verdict in one paragraph

The go-cqrs-lite half of the wave is **complete and on origin**: all four tags are published, served by the public proxy from fresh caches, and the final pin sweep to system v4.20.0 is master (`2040b55f2`). The go-appkit `cqrs` adoption is **written and verified locally**: one native writer of the query log, `QueriesForUser`/`QueriesForActor`, `TrimQueryLogBefore`/`TrimCommandLogBefore`, suite green under `-race`, lint 0, cqrs-lint clean, CHANGELOG dated `0.11.0`, tag `cqrs/v0.11.0` cut locally, integration re-pinned and its new E2E green against the local tag. **Nothing of the go-appkit part is pushed**, because the integration pin needs the tag on the proxy first. The cqrs-htmx root release is **not done**: master had moved by 20 commits, my release branch is rebased and the release-train gate is green, but the full preflight (lint, test, tree check, e2e) did not run: the box sat at load 210 to 300 and the lint timed out on package loading. Stage 2 of cqrs-htmx is not started.

## a) Fully done

**go-cqrs-lite (all on origin)**

1. `system/v4 v4.20.0` smoke: `tag-release.sh --smoke` exit 0, proxy served it at attempt 1 (log `rel/gcl8-smoke-system.log`).
2. Final pin sweep to system v4.20.0: 14 modules (go.mod and go.sum), tidy + build + compile of tests per module, module-sums gate 106 of 106, cqrs-lint taskmanager golden tests green with the golden from HEAD (the no-build sweep had written a wrong one again; restored from HEAD as in the last two sweeps).
3. Commit `2040b55f2` "build(deps): sweep every pin to system/v4 v4.20.0", hook green, pushed to master.
4. Guards after the push, all exit 0: `check-tag-existence.sh`, `check-package-surface.sh`, `check-versions-manifest.sh --remote` (120 module trains, origin tags), `pin-sweep.sh --check --remote`, `check-version-drift.sh`.
5. Fresh-cache proxy check of all four tags (own `GOMODCACHE` each, public proxy, `go mod download -json`): metaengine v4.27.0, sqliteengine v4.10.0, query v4.11.0, system v4.20.0, each a zip, no error.
6. Cleanup: my five `wt2:` stashes dropped, worktree `/home/lars/.cache/gcl-trim/wt` removed, `scratch/` and `proxycache/` trashed. The main checkout `/home/lars/projects/go-cqrs-lite` was not touched (it is one commit behind origin and carries two modified skill reference files that are not mine).

**go-appkit `cqrs` adoption (local only)**

7. Re-pin `cqrs/go.mod`: metaengine v4.26.1 to v4.27.0, sqliteengine v4.9.2 to v4.10.0, query v4.10.1 to v4.11.0, system v4.19.1 to v4.20.0, otel v4.5.4 to v4.5.5 (pulled by system).
8. One writer: `mergeDomain` feeds `system.DomainConfig.QueryAudit` from `EventConfig.Audit` and `AuditPayload` in both branches (nil Domain and consumer Domain). With `Audit` off, a consumer-set `Domain.QueryAudit` passes through. The hand-installed `query.AuditMiddleware` is deleted; `installQueryCorrelation` installs the local correlation guard as the first consumer query middleware. Read at source: `system.New` installs the native recorder before the `Queries` callback and before any later `Use`, so it stays outermost and records a rejected query; it reads the query metadata after the handler ran, so the stamped correlation ID lands in the record.
9. `EventService.QueriesForUser(ctx, userID)` and `QueriesForActor(ctx, actorID)` over `query.ForUser`/`ForActor` (`query.ErrJournalRequired` without a store).
10. `EventService.TrimQueryLogBefore` and `TrimCommandLogBefore` (delegation to the system; `system.ErrTrimUnavailable` on other engines). Added because the README sync guard refused two names that appeared in the README and nowhere in module code; the passthroughs are the better shape anyway.
11. Tests in `cqrs/queries_test.go`: `TestEventService_QueriesForUser`, `QueriesForActor`, `QueriesForUserWithoutStore`, `TestMergeDomain_QueryAudit` (5 cases), `TestEventService_QueryLogTrim` (real SQLite in `t.TempDir()`: 2 records, trim removes 2, read returns 0), `TestEventService_LogTrimUnavailable` (memory engine, both methods). The eight existing `TestEventService_Audit*` tests pass unchanged, which pins that the native path writes exactly one record per dispatch and survives consumer rejection.
12. Verification: `GOWORK=off GOTOOLCHAIN=go1.27.4 go test -race -count=1 ./...` green in `cqrs`; `golangci-lint run ./...` 0 issues; `cqrs-lint .` no findings; `cqrs-lint scorecard` 10/32 relevant modules, Modernity Modern (recorded in the CHANGELOG).
13. Docs: `cqrs/README.md` audit section rewritten (native writer, read by issuer, trim recipe, `ErrTrimUnavailable` contract); `cqrs/CHANGELOG.md` `[Unreleased]` dated `[0.11.0] - 2026-12-03` with three new bullets and the old "known limit" sentence replaced; `FEATURES.md` audit row; `docs/agents/module-details.md` (five dependency rows, the audit wiring paragraph, the table date).
14. API-break check per ritual: `go doc -all` of `cqrs/v0.10.0` against the working tree, 0 removed lines, additions only (two config fields, four methods, two store accessors). Minor bump.
15. Tag `cqrs/v0.11.0` (annotated) on `193eb053d`, local.
16. Integration: `cqrs` pinned to v0.11.0 and the four go-cqrs-lite modules to the new tags (`go get` one module at a time; the local tag resolved through the documented local-repo URL rewrite, unset afterwards). `documentedPins` moved to `v0.11.0`. New `integration/audit_query_log_test.go` (`TestCQRSQueryLogPerUserThroughPublishedPins`): one record per dispatch, per-user read with request IDs and correlation IDs, zero user matches the anonymous read, four records in total. It passes against the local tag; `TestGoModPinsMatchDocumentedPins` passes.

**cqrs-htmx (prep only)**

17. Release worktree `/home/lars/.cache/ch-tracking/root`: my changelog commit rebased cleanly onto origin master (20 commits moved). The result is right: the dated `[v4.20.0] - 2026-12-02` section holds every root entry including the four new 2026-12-02 ones, and the two `setup` receipts stay under `[Unreleased]`.
18. `check-release-train.sh --refresh-cache --strict-lag 0`: 1078 internal requires, 0 unpublished, 0 train lag. No `bump-dep` sweep needed.

## b) Partially done

1. **CI on go-cqrs-lite master `2040b55f2`:** the `CI` run `47138610305` was still in progress when I last looked (35 minutes in). The `Benchmarks` run `47138611121` failed for two reasons I read in the log: the noise gate ("headline metrics moved too much between runs") and the quick benchmark build dying on `iroh-go` ("disallowed LTO section in #cgo LDFLAGS"), the same host limitation that kills the quic module locally. Both are the same red as on the three commits before mine; I did not rerun or re-check the `CI` run afterwards.
2. **cqrs-htmx preflight:** first attempt ran `nix run .#lint` at load 241 to 300 and died with "context loading failed ... context deadline exceeded" in every module, so I killed it. Second attempt is queued behind `scripts/quiet-run.sh --wait 7200 --load-max 100 --pin-cores 12` (background shell 089: lint, test, tree check, e2e in sequence, logs `rel/ch-lint.log`, `ch-test.log`, `ch-tree.log`, `ch-e2e.log` with `.exit` files). At 18:39 the load was still 211, so it had not started. I did not look at it again; it may have run since, or may still be waiting.
3. **go-appkit integration lint:** `GOWORK=off golangci-lint run ./...` reported "0 issues" and exit 4 with "Timeout exceeded" in the same run, at load about 290. That is not a verdict. Needs a rerun.
4. **go-appkit docs:** `TODO_LIST.md` row "cqrs: adopt the native query log" is still open (it needs the close-out with receipts after the tag is on origin). `AGENTS.md` ("Latest per module: core v0.13.1, cqrs v0.10.0 ...") and the Release State bullet need `cqrs v0.11.0` after the tag. The plan of record still says three modules; the wave is four. Not corrected.
5. **go-appkit commits:** the auto-commit daemon committed most of my cqrs work in four heuristic commits (`238ed4751`, `dcbfeeeed`, `e469ce909`, `b228e6ed3`), interleaved with a sibling's appshell design files. I added one proper commit `193eb053d` (release prep, CHANGELOG dating, integration test) and the daemon committed the integration bumps as `d54050a1a` and `4567e2898`. Five-plus commits ahead of origin, nothing pushed.

## c) Not started

1. cqrs-htmx root `v4.20.0`: preflight result, push, CI green, `verify-tag.sh --dry-run` then `--push`, proxy and `go get` check, carrier sweep.
2. cqrs-htmx stage 2 (`feat/client-tracking-setup` in `/home/lars/.cache/ch-tracking/wt`): rebase, pin bumps, `GOEXPERIMENT=jsonv2 nix run .#check-modules`, push, CI, setup tag `v4.19.0`.
3. The push half of the go-appkit release (see d1).
4. Node parity test, real-engine `signals` sweep test (cqrs-htmx side), recipe 2.53 snippet check.

## d) What went wrong

1. **I committed the integration E2E test before the tag it needs was public.** Commit `193eb053d` added `integration/audit_query_log_test.go` while `integration/go.mod` still pinned `cqrs v0.10.0`, so that one commit does not compile the integration module on its own. The next daemon commit (`d54050a1a`) carries the go-cqrs-lite bumps and `4567e2898` the `cqrs v0.11.0` pin, so HEAD compiles. Had the daemon or I pushed in between, master would have been red. The tag `cqrs/v0.11.0` sits on that one non-compiling-for-integration commit; the tagged `cqrs/` directory itself is complete.
2. **Wrong `go get` invocation:** `go get A@v B@v ...` in `integration/` resolved the `go-appkit/cqrs` path against the wrong module twice ("found, but does not contain package") and once "upgraded" to `github.com/larsartmann/go-appkit v0.11.0`, the root module's old tag, in its download list. No pin changed in `go.mod` from it. One module per `go get` worked.
3. **Three sloppy edits that broke the build:** my `edit` on `commands.go` wrote a literal backslash into the import block, and my two `sed` repairs made it worse (`t"`, then `t"` again) before the third fixed it. The same `sed` pass left a dead `wantNilLog` field and a stray `nolint` in the test table. All caught by build, vet and lint, all fixed.
4. **A test bug of mine failed the suite twice:** `TestMergeDomain_QueryAudit` set `cfg.Domain` twice in one case, which hid the consumer level and pointed at the production code; the first fix attempt was in the wrong place. Found by reading the test, not the code.
5. **I ran the cqrs-htmx lint into a loaded box** (load 241 to 300) without the quiet gate, lost the run, and had to kill it with `pkill -9 -x golangci-lint`. The same class then hit the integration lint. The repo's own AGENTS note says perf and lint verdicts get taken under `quiet-run` only.
6. **`rm -f` in a command line was blocked by the shell hook.** Nothing lost (the files were stale `.exit` markers, none existed); rewritten without it.
7. **LSP symbol tools failed** ("connection is closed") twice; fell back to text edits.

## e) What I could have done better and what we should improve

1. **Order of the go-appkit release.** Correct order: tag locally first, bump integration, write and run the E2E, then one commit, then push the tag. I interleaved the test commit ahead of the pin bump and let the daemon split the result into three commits. Fix for the future: stage and commit the integration test, the pin bumps and `documentedPins` as one change, and check `git log origin/master..HEAD` for a compiling HEAD at every commit before any push.
2. **The daemon interleaves sessions.** Four of my commits are heuristic one-liners mixed with a sibling's files. A proper message exists only for the last one. The code is reviewable through the git log of `cqrs/`, but the history is poor. Improvement: finish a unit of work in a scratch worktree (as I did for go-cqrs-lite) and land it with one message, instead of editing the main checkout that the daemon sweeps.
3. **`go get` with several module arguments is unreliable in a multi-module workspace checkout.** Write the per-module loop into the release recipe.
4. **Lint under load.** Put the `quiet-run` gate in front of every lint and perf run from the start; the failed runs cost about 15 minutes and gave no verdict. Open point: the gate at `--load-max 100` never opened in the 90 minutes I watched (floor about 210). The gate needs either a higher ceiling with core pinning, or a time box after which it runs pinned anyway; otherwise it is a wait without end on this box. This is a decision for the owner (question 2).
5. **Benchmarks CI in go-cqrs-lite is structurally red.** The quick benchmark builds `iroh-go` and dies on the LTO section; the noise gate fails on runner variance. It was red on `eac724f4`, `5206f36`, `a536bd8` and now `2040b55`. It should be fixed or taken out of the required set, otherwise "CI green" cannot be reached on that repo.
6. **`pin-sweep.sh --no-build` writes a wrong cqrs-lint golden every time** (three for three this wave). The script should skip the golden refresh in no-build mode, or refresh after tidy.
7. **The trim contract deserved first-class methods from the start.** I documented `es.System().TrimQueryLogBefore` first; the README guard pushed me to the better API. Lesson: when a README recipe names a foreign type the module does not use, that is the signal to wrap it.
8. **"Verify the final state" slipped at the end.** I have not re-checked the `CI` run on `2040b55f2`, the quiet-run preflight, or the integration lint. Each is a two-minute check that I left open when the box got slow.

## f) Next steps

<!-- fresh:skip -->

1. ~~Re-check go-cqrs-lite `CI` run `47138610305` on `2040b55f2`; name every red job and its cause.~~ moot — the run is on a commit many master-generations stale and go-cqrs-lite later re-triaged its CI reds wholesale, so no verdict on run 47138610305 is left to track

<!-- fresh:skip -->

2. ~~Decide the fate of the go-cqrs-lite `Benchmarks` workflow (iroh LTO build failure, noise gate).~~ done — the Benchmarks workflow was kept and repaired, not removed: iroh LTO strip steps landed in that repository's Benchmarks workflow and later runs go green (go-cqrs-lite checkout, 2026-12-05_12-56_thirteen-issues-fixed-in-tree-12-lint-findings-open-full-gates-not-run.md line 40)

<!-- fresh:skip -->

3. ~~Check background shell 089 (cqrs-htmx quiet-run preflight); read `rel/ch-*.exit`, rerun whatever did not run.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root tag" (cqrs-htmx checkout, TODO_LIST.md line 221; judged 2026-12-15)

<!-- fresh:skip -->

4. ~~Settle the quiet-run ceiling question (question 2) and write the answer into the recipe.~~ routed to TODO_LIST "quiet-run ceiling: decide a time-boxed pinned run" (TODO_LIST.md:144; judged 2026-12-15)

<!-- fresh:skip -->

5. ~~go-appkit: rerun `GOWORK=off golangci-lint run ./...` in `integration/` under the quiet gate.~~ done — the release close-out ran the integration lint to a real verdict, golangci-lint --timeout 30m printing 0 issues beside go vet 0 (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:19)

<!-- fresh:skip -->

6. ~~go-appkit: `git log origin/master..HEAD`, confirm every commit compiles for the modules it touches, or land a fix-up commit before pushing.~~ moot — the five commits went to origin/master in the 05:13:20 push recorded in the reflog (2026-12-04_05-15_release-claims-levelled-daemon-never-pushed-hooks-inert-push-order-guard-red-status-and-next-30.md:19), so no unpushed commit is left to vet

<!-- fresh:skip -->

7. ~~go-appkit: run `./scripts/pre-tag-checks.sh cqrs/v0.11.0`; the gosum-canonical integration leg is expected to fail until the tag is on the proxy.~~ done — ./scripts/pre-tag-checks.sh cqrs/v0.11.0 ran 00:16-00:22 with exit 1 and six failing legs as predicted, then fully green at 14:02 (2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md:24)

<!-- fresh:skip -->

8. ~~go-appkit: push only the tag `cqrs/v0.11.0`; wait for the proxy `.zip`; rerun `./scripts/check-gosum-canonical.sh integration` until green; then push master.~~ done — cqrs/v0.11.0 published on origin and proxy-served, scripts/check-gosum-canonical.sh integration exit 0, master pushed 05:13:20, CI green but for designed ci-preflight (2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:10)

<!-- fresh:skip -->

9. ~~go-appkit: fresh-`GOMODCACHE` `go get github.com/larsartmann/go-appkit/cqrs@v0.11.0` in a scratch module.~~ done — fresh-GOMODCACHE go get github.com/larsartmann/go-appkit/cqrs@v0.11.0 resolved in a scratch module and go list -m prints v0.11.0 (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:20)

<!-- fresh:skip -->

10. ~~go-appkit: full `integration` suite hermetic after the tag is public (`GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`).~~ done — the hermetic integration suite ran green after the tag went public, GOWORK=off go test -race ok in 7.994s with vet 0 (2026-12-05_13-05_manager-session-guards-wired-three-venues-both-mystery-pushers-proven-13-of-24-files-split-archive-debt-mapped-status-and-next-30.md:19)

<!-- fresh:skip -->

11. ~~go-appkit: update `AGENTS.md` (latest per module, Release State bullet) to `cqrs v0.11.0`.~~ done — AGENTS.md release claims levelled: Latest per module names cqrs v0.11.0 with the dated release bullet (2026-12-04_05-15_release-claims-levelled-daemon-never-pushed-hooks-inert-push-order-guard-red-status-and-next-30.md:41)

<!-- fresh:skip -->

12. ~~go-appkit: close the `TODO_LIST.md` row "cqrs: adopt the native query log" with receipts.~~ done — the TODO_LIST row cqrs: adopt the native query log is closed with receipts and its acceptance criteria marked met (TODO_LIST.md:89)

<!-- fresh:skip -->

13. ~~go-appkit: correct the plan of record (`docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md`): the wave is four modules, `system.DomainConfig.QueryAudit` and the trim methods exist as published at v4.20.0.~~ done — the plan of record is annotated in place with a dated header update, a section 10 cqrs re-pin row and a section 11 errata bullet (2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md:15)

<!-- fresh:skip -->

14. ~~go-appkit: the two AGENTS lines still owed from the earlier passes (client-id stamping has no site in this module; `audit.go` top comment now names the native writer).~~ done — the four owed AGENTS lines landed: client-id stamping has no call site in this module and the cqrs/audit.go top comment names the native writer (2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md:150)

<!-- fresh:skip -->

15. ~~go-appkit: snippet check on recipe 2.53 (cqrs-htmx cookbook) against the new pins.~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-15)

<!-- fresh:skip -->

16. ~~cqrs-htmx root: finish the preflight on the rebased tree (`release/root-v4.20.0`), restore hook churn with `git show HEAD:<path> > <path>`.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root tag" (cqrs-htmx checkout, TODO_LIST.md line 221; judged 2026-12-15)

<!-- fresh:skip -->

17. ~~cqrs-htmx root: push `HEAD:master`, CI green on the exact tagged commit.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root tag" (cqrs-htmx checkout, TODO_LIST.md line 221; judged 2026-12-15)

<!-- fresh:skip -->

18. ~~cqrs-htmx root: `verify-tag.sh . v4.20.0 --dry-run`, then `--push`; proxy and `go get` check; `bump-dep` carrier sweep.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root" (cqrs-htmx checkout, TODO_LIST.md line 220; judged 2026-12-15)

<!-- fresh:skip -->

19. ~~cqrs-htmx stage 2: rebase `feat/client-tracking-setup` in `/home/lars/.cache/ch-tracking/wt`, receipts under `[Unreleased]`.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root" (cqrs-htmx checkout, TODO_LIST.md line 220; judged 2026-12-15)

<!-- fresh:skip -->

20. ~~cqrs-htmx stage 2: hermetic builds, `GOEXPERIMENT=jsonv2 nix run .#check-modules` (115 of 115), push, CI.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root" (cqrs-htmx checkout, TODO_LIST.md line 220; judged 2026-12-15)

<!-- fresh:skip -->

21. ~~cqrs-htmx stage 2: setup tag `v4.19.0`, close the TODO row, remove the two tracking worktrees.~~ routed to the cqrs-htmx TODO_LIST "Client tracking, setup stage: land after the next root" (cqrs-htmx checkout, TODO_LIST.md line 220; judged 2026-12-15)

<!-- fresh:skip -->

22. ~~cqrs-htmx: real-engine `signals` sweep test (an aged row is removed on SQLite).~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-15)

<!-- fresh:skip -->

23. ~~cqrs-htmx: Node parity test for the embedded tracker.~~ done — the parity ask shipped as drift test TestTrackerDeviceKeyMatchesSyncClient pinning the device-key block tracker.js duplicates from sync-client.js (cqrs-htmx checkout, tracking_test.go line 853)

<!-- fresh:skip -->

24. ~~cqrs-htmx: `TrackerScriptTag(path)` cannot emit `data-track-url` (filed in their TODO list).~~ done — TrackerScriptTag(path, endpoint...) landed on cqrs-htmx master 2026-11-29, renders data-track-url, CI run 46231318468 green (2026-11-29_10-31_SUPERB-native-query-log-seventh-pass-tracker-endpoint-and-plan-close-out-status-and-next-25.md:9)

<!-- fresh:skip -->

25. ~~go-cqrs-lite: `pin-sweep.sh --no-build` must not refresh the cqrs-lint golden before tidy.~~ routed to TODO_LIST "The query engine repository: the nightly benchmark gate" (TODO_LIST.md:173; judged 2026-12-15)

<!-- fresh:skip -->

26. ~~go-cqrs-lite: Benchmarks workflow, the iroh LTO build (skip or exclude the iroh-dependent bench).~~ done — the iroh LTO blocker in Benchmarks was fixed by strip steps, a strip script wired into the build jobs of that repository's Benchmarks workflow, instead of skipping the bench (go-cqrs-lite checkout, 2026-12-05_12-56_thirteen-issues-fixed-in-tree-12-lint-findings-open-full-gates-not-run.md line 40)

<!-- fresh:skip -->

27. ~~go-cqrs-lite: Benchmarks workflow, the noise gate under runner variance.~~ done — the Benchmarks noise gate verifiably passes again; its one later failure was transient and green on retry as run 47854242000 (go-cqrs-lite checkout, 2026-12-08_11-08_release-prep-red-classes-cleared-retracts-gate-fixed-master-push-stalled-no-tags-cut.md line 40)

<!-- fresh:skip -->

28. ~~go-cqrs-lite: decide the `[Unreleased]` drain (90 bullets, question 3 of the tenth pass still open).~~ routed to TODO_LIST "The query engine repository: the nightly benchmark gate" (TODO_LIST.md:173; judged 2026-12-15)

<!-- fresh:skip -->

29. ~~go-cqrs-lite: the lint-config dispute (sibling's slimmed `.golangci.yml` versus the guard that heals it; question 1 of the tenth pass still open).~~ routed to the go-cqrs-lite TODO_LIST "Lint-config guard: install the systemd timer (OWNER, one" (go-cqrs-lite checkout, TODO_LIST.md line 1835; judged 2026-12-15)

<!-- fresh:skip -->

30. ~~go-cqrs-lite: main checkout is one commit behind origin with two modified skill reference files (`.agents/skills/go-cqrs-lite/references/modules.md`, `recipes.md`); owner or sibling to commit or discard.~~ moot — the described state is gone: the go-cqrs-lite working tree is clean today and the checkout sits 6 commits ahead and 0 behind origin, with neither skill reference file modified

<!-- fresh:skip -->

31. ~~go-appkit: the sibling's appshell design files ride the same unpushed master; a push of mine publishes them. Tell that session before pushing.~~ moot — master was pushed 2026-12-04 05:13:20 CET and the appshell session continued unperturbed, landing appshell on master 2026-12-05, so no heads-up is left to chase

<!-- fresh:skip -->

32. ~~go-appkit: `docs/agents/module-details.md` dependency table still lists older versions for rows I did not touch (command v4.14.1 versus go.mod v4.14.2, id v4.7.5 versus v4.7.6, event v4.15.2 versus v4.15.3, projectionhost v4.7.1 versus v4.7.2, systemscenario v4.3.0 versus v4.3.1); trued from `cqrs/go.mod` in one pass.~~ routed to TODO_LIST "docs/agents/module-details.md: true the cqrs dependency tabl" (TODO_LIST.md:248; judged 2026-12-22)

<!-- fresh:skip -->

33. ~~go-appkit: add a runnable godoc Example for `QueriesForUser` beside `ExampleNewEventService_queryAudit`.~~ routed to TODO_LIST "cqrs: a QueriesForUser runnable example" (TODO_LIST.md:249; judged 2026-12-22)

<!-- fresh:skip -->

34. ~~go-appkit: `cqrs/README.md` retention recipe could name a concrete schedule (for example a daily shutdown-hook trim); decide whether the module should offer it.~~ routed to TODO_LIST "Native query-log plan: two open legs" (TODO_LIST.md:149; judged 2026-12-22)

<!-- fresh:skip -->

35. ~~go-appkit: integration test for the trim on a SQLite DSN through the published tags (today only the unit test covers it).~~ routed to TODO_LIST "integration: prove the audit-log trim through published tags" (TODO_LIST.md:250; judged 2026-12-22)

<!-- fresh:skip -->

36. ~~go-appkit: CI check on the final pushed code-bearing commit after the release.~~ done — After the release wave the final pushed commit's CI was read job by job: run 47337433114 on 7b41b9fba, 46 jobs, 44 green, only the designed ci-preflight red — 2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:23

<!-- fresh:skip -->

37. ~~go-appkit: trash `/home/lars/.cache/appkit-apidiff` (old and new `go doc` dumps of this pass).~~ done — The dumps are gone: ~/.cache/appkit-apidiff was trashed 2026-12-22 during the sweep, so nothing is left to clean

<!-- fresh:skip -->

38. ~~cqrs-htmx: the tag window race rule from go-appkit AGENTS (tag pushed, then docs) applies to `verify-tag.sh --push` too: date first, tag last.~~ moot — The cqrs-htmx release mechanics were rebuilt after this pass (their release-checklist gate now requires a CHANGELOG version section before any release and a wave-tag flow orders guards, push, tag, sweep and carriers) and their root v4.20.0 release completed, so the verify-tag push race-rule transplant has no remaining target

<!-- fresh:skip -->

39. ~~go-appkit: after the release, `docs-gates freshness .` and `bash scripts/check-routed-destinations.sh` on the two living docs I will edit.~~ done — The release close-out ran the docs gates green over the edited living docs: annotate CLEAN with freshness and routing PASS — 2026-12-04_14-23_pre-tag-gate-pushed-tags-itself-hooks-rewired-tag-guards-live-gate-and-ci-green-status-and-next-26.md:71

<!-- fresh:skip -->

40. ~~Fleet: write the "one `go get` per module in a multi-module checkout" lesson into the release ritual text.~~ superseded — the ritual no longer runs the hand-driven multi-argument go get the lesson guarded: the integration pin bump is mechanized by scripts/tag-module.sh --tidy-integration under GOWORK=off with the insteadOf rewrite, repaired and proven live 2026-12-08 (AGENTS.md:153)

<!-- fresh:skip -->

41. ~~Fleet: write the "commit the integration pin and its test together, after the local tag" ordering into the release ritual text.~~ done — The release ritual step 6 now orders the pin bump after the tags exist: go get, tidy, the fixture row and ONE commit through scripts/tag-module.sh (AGENTS.md:153); the 2026-12-08 repair and live proof are recorded in the same step

<!-- fresh:skip -->

42. ~~Fleet: quiet-run gate in front of every lint run; document the ceiling problem.~~ routed to TODO_LIST "quiet-run ceiling: decide a time-boxed pinned run" (TODO_LIST.md:144; judged 2026-12-22)

<!-- fresh:skip -->

43. ~~cqrs-htmx: confirm on origin that `setup/v4.19.0` and root `v4.20.0` still do not exist before cutting (they did not at 17:10).~~ moot — Both tags the pre-cut confirmation guards now exist and were consumed — the cqrs-htmx root v4.20.0 and setup/v4.19.0 tags are cut and go-appkit integration pins the root at v4.20.0 — so there is no pre-cut moment left to confirm; integration/go.mod:7

<!-- fresh:skip -->

44. ~~cqrs-htmx: after the root tag, sweep the consumers that pin the root module (the carrier sweep) and record the commit.~~ done — The carrier sweep's receipt is on this side: integration pins the cqrs-htmx root module at v4.20.0 — integration/go.mod:7

<!-- fresh:skip -->

45. ~~go-appkit: consumer heads-up to cqrs-htmx once `cqrs/v0.11.0` is public (their `setup` can read one user's queries through `QueriesForUser`).~~ routed to TODO_LIST "Query-log and tracking: the cross-repository remainders" (TODO_LIST.md:168; judged 2026-12-22)

<!-- fresh:skip -->

46. ~~go-appkit: re-read `cqrs/audit.go` top comment and `eventservice.go` build-system comment after the daemon commits, to confirm the wording matches the shipped behavior (I wrote them before the trim methods existed).~~ done — The re-read confirms both comments match shipped behavior: the audit.go top comment names the native query writer installed by system.New through DomainConfig.QueryAudit plus the local commandAuditor, and the eventservice.go header still truthfully describes the system.New composition — cqrs/audit.go:23

<!-- fresh:skip -->

47. ~~go-appkit: `integration/README.md` documented pins table, if it lists `cqrs v0.10.0`.~~ moot — The conditional ask has no target: integration/README.md carries no documented pins table at all — it points at the pin contract in doc.go and the documentedPins fixture checked by pin_drift_test.go — so it never listed cqrs v0.10.0 and there is nothing to update

<!-- fresh:skip -->

48. ~~go-appkit: the tenth-pass report's "next" list beyond the release chain (client tracking quality items) is not re-harvested here; harvest after the tags.~~ done — the tags landed, the tenth-pass report is judged and archived with every section-f item carrying a verdict, and its client-tracking quality items were routed to the cqrs-htmx stage-2 row and the go-appkit cross-repo remainders row (2026-12-23 archive judging)

<!-- fresh:skip -->

49. ~~Monitoring: a standing check that prints load and refuses lint and bench runs outside the gate, so this failure class cannot repeat silently.~~ routed to TODO_LIST "quiet-run ceiling: decide a time-boxed pinned run" (TODO_LIST.md:144; judged 2026-12-22)

<!-- fresh:skip -->

50. ~~Session close: status report for the release completion, indexed, guards green, pushed on the final code-bearing commit.~~ done — The release-completion session-close report exists and is indexed with its receipts: the published cqrs/v0.11.0, the pushed master, CI green but for the designed ci-preflight and the docs guards green — docs/status/README.md:74

## g) Questions I can not answer myself

1. **cqrs-htmx root `v4.20.0`:** master carries a sibling session's backlog commits. "You tag all needed versions" reads to me as: tag master once my own lint, test, train gate and e2e are green. Confirm, or tell me the sibling owns the root tag. (Asked in the tenth pass, not answered.)
2. **The quiet-run gate never opens on this box.** Load has been 210 to 300 on 32 cores for the whole pass; the gate waits for 100. Should I run lint and e2e pinned to 12 cores regardless of load after a time box (say 30 minutes), or wait for a quiet window that may not come today? This decides whether the cqrs-htmx release happens this evening or later.
3. **Pushing go-appkit master publishes the sibling's appshell files too** (five unpushed daemon commits mix my cqrs work with their design notes). The integration pin needs `cqrs/v0.11.0` on the proxy before master can go, so there is a window. May I push master with their files in it once the tag is public, or should that session push first?

## Repo state at stop (2026-12-03 20:33 CET)

- **go-cqrs-lite:** origin master `2040b55f2` (final sweep). Tags on origin: `metaengine/v4/v4.27.0`, `metaengine/sqliteengine/v4/v4.10.0` and `sqliteengine/v4.10.0`, `query/v4/v4.11.0` and `query/v4.11.0`, `system/v4/v4.20.0` and `system/v4.20.0`. No worktree of mine left. CI run `47138610305` last seen in progress; `Benchmarks` run `47138611121` failed (noise gate, iroh LTO).
- **cqrs-htmx:** origin master `871c5117`. Worktree `/home/lars/.cache/ch-tracking/root` on `release/root-v4.20.0`, rebased, clean, unpushed. Stage-2 worktree `/home/lars/.cache/ch-tracking/wt` on `feat/client-tracking-setup` at `3864c612`, untouched this pass. Background shell 089 holds the queued preflight.
- **go-appkit:** origin master `50be41c`. Local master `4567e2898`, 7 commits ahead (4 daemon commits of my cqrs work plus sibling files, `193eb053d` mine, `d54050a1a` and `4567e2898` daemon). Tag `cqrs/v0.11.0` local on `193eb053d`. Working tree clean except this report and its index row.
- **Logs:** `/home/lars/.cache/superb-query-log/logs-2026-11-29/rel/` (`gcl8-*`, `gcl9-*`, `ch-*`, `app-*`, `msg-*.txt`).
