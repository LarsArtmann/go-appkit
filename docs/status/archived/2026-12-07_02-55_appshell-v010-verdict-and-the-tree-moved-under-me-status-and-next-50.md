> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status report — the appshell verdict, and the tree that moved under me

**Session:** 2026-12-06 ~22:45 → 2026-12-07 02:55 CET (continuous; this is the SECOND report of the same session).
**First report:** `docs/status/2026-12-07_00-55_thirteen-tag-release-wave-verified-and-stale-hash-repaired-status-and-next-50.md` (pushed; carries a dated errata block appended at 02:50).
**Owner sequence this window:** "appshell should get its v0.1.0 or not?" → "get it all done and solved!!!" → (interrupt) "full status update, right now, then wait".
**Verdict on the appshell question: YES — tag `appshell/v0.1.0`.** Nothing has been changed for it yet: recon only, zero edits, **no tag exists** (`git tag -l 'appshell/*'` = 0). Nothing is half-wired.

---

## 0. What actually happened since the 00:55 report

1. I answered the appshell question from a **stale gotcha** and got the reasoning wrong (see `d`). The verdict (tag it) survived; the justification did not.
2. I ran a 12-point readiness recon and produced a concrete train (13 documents + 2 CI matrices + 1 guard script). **None of it is applied.**
3. The owner said "get it all done", and before I could execute, the tree changed under me: the **auto-commit daemon bumped four already-released modules** onto the new tags with no CHANGELOG line (`565915794`, on origin), and a **second writer** (a docs-health agent) appended an annotation to the 2026-12-06 report (`f871ef60c`, still unpushed).
4. The owner then asked for this report.

**Current repository state at 02:55 (a snapshot, not a guarantee — three writers share this tree):** working tree clean; `origin/master` = `565915794`; local HEAD = `f871ef60c` (1 commit ahead, not mine); 0 `appshell/*` tags; 13 tags from the release wave unchanged since push.

---

## a) FULLY DONE

**The thirteen-tag release wave (recap; details in the 00:55 report)**

1. Readiness assessed, CI baseline established (the only red was the designed `ci-preflight`).
2. API-break check for 14 modules via old-tag archive vs tree (order-insensitive `go doc -all`).
3. **Found an undocumented exported API** — `health.WithStrictReadiness` was in the tree, tested, with no CHANGELOG entry. Documented → health became a **minor** bump.
4. 13 CHANGELOGs dated, 10 FEATURES claims + 6 row markers corrected, AGENTS/CAPABILITIES/module-details/TODO/endpoints/drafts updated, repo-wide `unreleased` sweep for the new contract.
5. `integration` re-pinned to all 13 tags + `documentedPins`; graph gained `httputil/endpoints` as indirect.
6. Integration E2E green twice — local tags, then **proxy-served bytes** in a fresh `GOMODCACHE`.
7. Full pre-tag gate GREEN over 13 tags (integration leg correctly `DEFERRED` in the release window).
8. 13 tags pushed; master pushed twice; `check-push-order` green.
9. **Checksum repair**: the midnight re-cut invalidated every artifact's bytes; `go.sum` held the old hashes; stripped 24 lines, re-resolved through proxy+sumdb, `check-gosum-canonical` green.
10. Module inventory regenerated in-window (local-only column) and post-push (origin truth).
11. Fresh-consumer proxy check **13/13 PASS**.
12. Post-push guards green: pin-drift, features-claims, inventory, tagged-changelogs, go-directives, module-licenses, gosum-canonical.
13. CI on the released tree: 49 jobs, 47 success, 1 skipped (`structure-linter`), only the designed `ci-preflight` red.
14. Two latent doc landmines defused: the P1 preset recipe that would have reverted #84/#85, and two "endpoints seam unreleased" claims.
15. Self-inflicted `go.sum` pollution (318 lines) fully reverted, verified as exactly 318 deletions / 0 insertions.
16. Cross-repo ritual: `go-service-template` tuple stamped, `vendorHash` recomputed, `nix build .#app` green, dogfood probe clean — committed locally, **not pushed**.
17. Status report #1 written, indexed, `check-status-index` green, pushed.

**This window**

18. **appshell readiness recon, 12 facts verified** (below), and the verdict recorded.
19. **Self-correction published**: a dated errata block appended to report #1, naming the wrong reason and pointing at the artifacts that refute it.
20. **Post-release tree audit**: identified the daemon's undocumented four-module pin bump and the foreign unpushed commit, and read both diffs rather than assuming.

### The 12 appshell facts the verdict rests on

| #  | Fact                                                                                                                                                                                        | Evidence                                     |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| 1  | Design note is at **v4.2** (2026-12-05), not "moving to v5"                                                                                                                                 | note header + revision history               |
| 2  | **v4** applied the ten REQUIRED §11.3 rows (`Shell.Region`, `IsPartial`, `Page.Render` writer, nav policy, `Header`, `PageProps`, `DatastarSrc`, asset order, surface knobs, `CarryParams`) | v4 revision line                             |
| 3  | **v4.2** is the implementation record and states **no exported symbol changed**                                                                                                             | v4.2 revision line                           |
| 4  | `exported_test.go` freezes section 4.2 against the code and **passes**                                                                                                                      | CI `test (./appshell)` green                 |
| 5  | `go.mod`: `go 1.27`, templ v0.3.1100, templ-components v1.28.0 (+ datastar/icons/utils), go-error-family v0.12.0 — **zero go-appkit siblings, no `replace`, no `toolchain`**                | `appshell/go.mod`                            |
| 6  | LICENSE present                                                                                                                                                                             | `check-module-licenses` green for 15 modules |
| 7  | `go.work` lists `./appshell`                                                                                                                                                                | `go.work:11`                                 |
| 8  | dependabot entry `/appshell` exists                                                                                                                                                         | `.github/dependabot.yml:14`                  |
| 9  | CI test matrix iterates `./appshell`                                                                                                                                                        | `ci.yml:87`                                  |
| 10 | `templ-fresh` job covers appshell (`working-directory: appshell`)                                                                                                                           | `ci.yml:277-294`                             |
| 11 | nightly govulncheck matrix includes `./appshell`                                                                                                                                            | `govulncheck.yml:29-32`                      |
| 12 | **`proxy-smoke` does NOT cover appshell** (hand-kept matrix of 13 paths, comment says "all thirteen released modules")                                                                      | `ci.yml:126-145`                             |

Guard-side consequences of a tag: `check-pin-drift.sh` **already** knows `appshell` in its tag map (line 424), but `check-features-claims.sh`'s `tag_pattern()` does **not** — so a new `Shipped through appshell **v0.1.0**` claim fails the guard until that function is extended. `scripts/module-inventory.sh` derives modules from `go.work`, so its appshell row flips from `(none)` to the tag automatically.

---

## b) PARTIALLY DONE

1. **`appshell/v0.1.0` train — decision and recon only.** The exact remaining work (13 documents, 2 CI matrices/files, 1 guard function, then tag/gate/push/verify) is enumerated in `f` items 1-14. Nothing applied.
2. **The 00:55 report** is on origin but its appshell reasoning was wrong; the errata block is **written and committed locally only** (subject to the next push).
3. **`go-service-template`** is fully verified but **2 commits unpushed**.
4. **The daemon's four-module pin bump (`565915794`)** is on origin and untested-by-me: `otel`, `preset`, `security`, `systemd` now require core v0.14.0 (preset also errorpages v0.1.4, health v0.4.0, otel v0.4.1, realtime v0.2.1, security v0.3.1) with **no CHANGELOG line anywhere**. I have not re-run those four modules' suites after the bump.
5. **docs-gates** (annotate / audit-all / cadence) untouched by this session.
6. **`tag-module.sh`** still broken for multi-tag waves; I worked around it by hand both times.

---

## c) NOT STARTED

1. `appshell/v0.1.0` (all 14 train steps).
2. GitHub Releases for the 14 tags (repo has never had one — policy unanswered from report #1).
3. pkg.go.dev render checks for 14 modules.
4. govulncheck at the released tree.
5. `structure-linter` (skipped in CI, never run locally).
6. P1 preset route-registry adoption (unblocked since core v0.14.0).
7. `GET /endpoints` integration E2E through a published tag.
8. `WithStrictReadiness` in `health/README.md`; `WithStatus` in `httpx/README.md`; preset v0.1.2 release-state in `preset/README.md`.
9. integration's cqrs-htmx / go-cqrs-lite pin refresh.
10. Dependabot PR #122 reconciliation.
11. Retiring `ci-preflight` (the single permanent red).
12. CHANGELOG documentation of the daemon's four-module pin bump (or deciding to revert it).
13. Harvesting either report into TODO_LIST.

---

## d) TOTALLY FUCKED UP

**Self-inflicted, from the release wave (all repaired — detail in report #1):**

1. `GOFLAGS=-mod=mod` in my inspection script wrote 318 junk `go.sum` lines into 13 modules.
2. Cut the tags at 23:44 while dating every CHANGELOG `2026-12-06`; the gate ran at 00:13 on `2026-12-07` → 13 date-drift failures → full re-cut.
3. The re-cut changed the artifact bytes (the zip contains the CHANGELOG), `go.sum` kept the old hashes, and **my own integration test passed from cache** — a fresh consumer build would have died with `SECURITY ERROR`. Caught only by the canonical check after the tags were on origin.
4. Piped a commit attempt through `tail -20` and lost the guard failure (the explicit "never pipe verify output" rule).
5. Used `git config --local insteadOf`; `go` runs git in its cache clone, so only `--global` works.

**This window — the one that matters:**

6. **I answered the owner's question from a gotcha instead of from the artifact.** I said appshell was held because "the contract is still moving to note v5". The note is v4.2; v4 already applied the ten REQUIRED §11.3 rows; v4.2 records that the landed code changed **no exported symbol**; `exported_test.go` freezes that list and passes. Two greps refute my claim, and one of them is a file I had already read the top of. **The fix takes a minute; I gave an answer that cost the owner a decision round-trip.**
7. **I put that wrong reason into a committed, pushed status report.** A point-in-time report is allowed to be wrong, but this was not a measurement that aged — it was a claim I could have verified before writing. Errata appended.
8. **I reported "clean tree / 0 ahead of origin" as a fact** when it was a snapshot in a tree with three writers. Within 70 minutes the daemon had pushed a four-module dependency change and a foreign agent had a commit queued. A state claim needs its timestamp and a "concurrent writers" caveat.
9. **I stopped at recon when told "get it all done".** Defensible ordering (recon before edits), but I burned the window on reading when the plan was already clear after the first four facts.

---

## e) WHAT WE SHOULD IMPROVE

1. **Answer from artifacts, never from a gotcha.** The AGENTS gotchas are prose about the past; the design note's revision history and the freezing test are the present. Order: revision history → the test that enforces it → the tag list.
2. **The stale gotcha is the root cause and must be rewritten on sight.** `AGENTS.md` still says "appshell is a design, not a module (2026-12-04)" and the module bullet still says "first tag is the owner's act". Both are living-doc lies now. Fixing the gotcha would have prevented my wrong answer.
3. **Automation must document what it bumps.** The daemon moved four released modules' pins with no CHANGELOG line. Either the go-mod-update step writes the `[Unreleased]` entry, or it must not touch a module that is within its drift window.
4. **A pin bump on a just-released module is drift tax.** `otel/v0.4.1`, `preset/v0.1.2`, `security/v0.3.1`, `systemd/v0.2.1` were tagged an hour before the daemon moved them onto core v0.14.0. Consumers pinning the fresh tags get the older core; the next cut pays a double bump.
5. **A tag train needs to be one artefact.** The appshell train touches 13 documents + 2 CI matrices + 1 guard function. Enumerated prose is not a checklist; it should be a script or a `docs/agents/` runbook, exactly like the release ritual became `tag-module.sh`.
6. **Report state claims need a clock and a caveat** ("at HH:MM, with N concurrent writers").
7. **When interrupted mid-train, say what is half-wired in one line** (here: nothing — that was the only good part of the ordering).

---

## f) UP TO 50 THINGS TO GET DONE NEXT

**appshell `v0.1.0` train (1-14, ordered and complete)**

1. ~~`appshell/CHANGELOG.md`: `## [Unreleased]` → `## [0.1.0] - 2026-12-07` (verify `date` first — the midnight class bit me once).~~ done — the changelog entry carries the release date: the heading of the 0.1.0 section reads "## [0.1.0] - 2026-12-07" (appshell/CHANGELOG.md:16)
2. ~~`appshell/README.md`: three claim sites — line 12 ("This module is UNRELEASED: no tag exists"), line 53 ("It is unreleased: no tag exists…"), line 310 ("Unreleased. The first migration app is browser-history…") → `v0.1.0`, and keep the migration statement as _not yet migrated_.~~ done — the three unreleased claim sites now state v0.1.0 and the migration statement stays not-yet-migrated (appshell/README.md:12)
3. ~~`FEATURES.md`: section heading (line 411) drop "— unreleased", the paragraph at 413 rewritten to a release record, and a `Shipped through appshell **v0.1.0** (2026-12-07: …)` claim added.~~ done — heading carries the version and a Shipped-through release claim exists (FEATURES.md:413)
4. ~~`scripts/check-features-claims.sh`: extend `tag_pattern()` with `appshell) echo "appshell/v*"` **before** the claim lands, or step 3 fails its own guard.~~ done — tag_pattern() matches appshell (scripts/check-features-claims.sh:31)
5. ~~`docs/CAPABILITIES.md`: the `As of` list (line 13) and the appshell row (line 19, "unreleased (landed 2026-12-05)") → `v0.1.0`.~~ done — the As-of list and the appshell row show v0.1.0 (docs/CAPABILITIES.md:19)
6. ~~`ROADMAP.md`: line 183 status, and line 20's module arithmetic ("14 released modules plus the unreleased integration suite" → 15 + integration).~~ done — arithmetic reads 15 released modules plus integration, appshell bullet says shipped at v0.1.0 (ROADMAP.md:20)
7. ~~`README.md`: module-table cell at line 102 ("unreleased until its first tag").~~ done — the module-table cell shows (v0.1.0) (README.md:102)
8. ~~`AGENTS.md`: the module-count sentence (line 8), the appshell module bullet (line 23), the "Latest per module" tail (add `appshell v0.1.0`), a wave bullet, **and rewrite the stale "appshell is a design, not a module" gotcha**.~~ done — module count, appshell bullet, Latest-per-module tail, wave bullet and released-state gotcha all landed (AGENTS.md:23)
9. ~~`docs/agents/module-details.md:257`: "is UNRELEASED: no tag exists, and the first tag is the repository owner's act" → released at v0.1.0.~~ done — the section opens "has shipped as v0.1.0 (2026-12-07)" (docs/agents/module-details.md:257)
10. ~~Design note: add a **v4.3** revision line recording that `appshell/v0.1.0` shipped with **no contract change** (the section 4.2 list is unchanged).~~ done — v4.3 revision line records the tag shipping with no contract change (docs/planning/2026-12-03_ui-composition-shell-design-note.md:19)
11. ~~`ci.yml`: add `github.com/larsartmann/go-appkit/appshell` to the `proxy-smoke` matrix and change the "thirteen released modules" comment to fourteen.~~ done — appshell added to the proxy-smoke matrix (.github/workflows/ci.yml:155)
12. ~~`git tag -a appshell/v0.1.0 -m "appshell v0.1.0: initial release — builder/shell freeze, gates, slots, frame and region, five partial detectors, four policy axes"` + `./scripts/pre-tag-checks.sh appshell/v0.1.0`.~~ done at `345398aa3`
13. ~~Push the tag alone, confirm proxy resolution, run `docs/recipes/_proxycheck/main.go github.com/larsartmann/go-appkit/appshell@v0.1.0`, then push master.~~ done — the tag was pushed alone at 13:54 and the fresh-consumer proxy check PASSED for appshell@v0.1.0 (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:100)
14. ~~`./scripts/module-inventory.sh` post-push; verify CI on the final code-bearing commit and record the run id.~~ done — inventory row regenerated at 13:59 and CI run 47856449248 on d97d9ddaf is green except designed ci-preflight (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:34)

**The daemon's four-module pin bump (15-21)**

15. ~~Write `[Unreleased]` lines in `otel`, `preset`, `security`, `systemd` CHANGELOGs for the core v0.14.0 bump (and preset's five family pins).~~ done — [Unreleased] bump entries exist in all four module CHANGELOGs, preset also listing the family pins (preset/CHANGELOG.md:33)
16. ~~Re-run `GOWORK=off … go test ./... -race` + lint in those four modules after the bump (nothing has verified them).~~ done — race tests green for all four modules, hermetic GOWORK=off with private GOCACHE (2026-12-07_07-02_appshell-train-published-ahead-of-its-tag-three-ci-guards-red-templ-stale-status-and-next-50.md:26)
17. ~~Run `check-go-tidy-stable.sh` for those four (the daemon tidied; prove it is stable).~~ done — scripts/check-go-tidy-stable.sh otel preset security systemd exited 0 (2026-12-07_07-02_appshell-train-published-ahead-of-its-tag-three-ci-guards-red-templ-stale-status-and-next-50.md:27)
18. ~~Decide whether `preset`'s family bump ships as `preset/v0.1.3` or rides the P1 adoption train.~~ done — the family bump shipped as preset v0.1.2 on 2026-12-07, so nothing was left to ride the adoption train (preset/CHANGELOG.md:38)
19. ~~Make the daemon's go-mod-update step write CHANGELOG lines, or scope it away from modules inside their drift window.~~ routed to TODO_LIST "Automation asks, six legs" (TODO_LIST.md:169; judged 2026-12-22)
20. ~~Confirm the 13 released tags' SHAs are unchanged (immutability audit after this much movement).~~ done — all tags audited equal to origin, 93 of 93, the 13 wave tags included (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:147)
21. ~~Decide the fate of the foreign unpushed commit `f871ef60c` (another writer's annotation) — leave, or push with the next train.~~ moot — The foreign commit f871ef60c is on origin (a sync pushed it) and the 07-02 report declares the item moot, so nothing remains to decide

**Release leftovers (22-50)**

22. ~~Decide GitHub Releases policy; if yes, generate 14 release pages from the CHANGELOG sections.~~ routed to TODO_LIST "appshell after the first tag: the open follow-ups" (TODO_LIST.md:57; judged 2026-12-10)
23. ~~pkg.go.dev render checks for the 14 modules; record.~~ routed to TODO_LIST "Watchlist refresh (standing; swept 2026-10-13, v7 T24" (TODO_LIST.md:228; judged 2026-12-10)
24. ~~govulncheck at the released tree (root, otel, preset, cqrs, integration, appshell).~~ done — the nightly govulncheck CI job is green on the pushed tip run 48197859319 (2026-12-09_14-13_superb-ui-ux-onramp-manager-run-nine-tasks-done-tc-companion-green-in-a-worktree-twelve-hour-daemon-stall-status-and-next-40.md:160)
25. ~~Run `scripts/check-structure-linter.sh` locally and record the verdict (CI skipped it).~~ done — scripts/check-structure-linter.sh ran locally at 0 findings and the verdict is recorded (2026-12-08_11-48_appshell-release-closed-out-templ-hygiene-proxy-wait-push-order-and-the-usage-wall-status-and-next-24.md:77)
26. ~~Apply the parked preset route-registry adoption (P1) by porting hunks, not restoring the old tree.~~ done — the route-registry adoption was applied by porting hunks: Config.Endpoints, realtime through svc.Handle, endpoints_test.go, README, CHANGELOG (2026-12-10_00-47_superb-ui-ux-onramp-third-report-thirteen-of-24-done-appshell-v0-1-1-published-t10-hardened-uncommitted-preset-ui-leg-begun-paused-on-the-owners-word-status-self-review-and-next-40.md:58)
27. ~~Add a `GET /endpoints` E2E to integration (auth path + negotiation through a published tag).~~ done — GET /endpoints is under five integration E2E tests plus two example-smoke probes, all green (2026-12-09_20-31_fix-it-all-continued-linter-pin-proven-claims-hardened-route-listing-under-e2e-and-smoke-structure-linter-pin-unproven-status-and-next-27.md:39)
28. ~~Document `WithStrictReadiness` in `health/README.md` (two-line recipe + the 503-on-any-fail contract).~~ done — health/README.md documents WithStrictReadiness with the 503-on-any-fail contract (health/README.md:117)
29. ~~Document `WithStatus`/`Status[T]` in `httpx/README.md`.~~ done — httpx/README.md documents WithStatus and Status[T] (httpx/README.md:62)
30. ~~Update `preset/README.md` release-state for v0.1.2 (#84/#85).~~ moot — preset/README.md carries no release-state block at 565915794, in the v0.1.2 tag tree or on master, so there is nothing to update
31. ~~Refresh integration's cqrs-htmx (v4.19.1) and go-cqrs-lite pins.~~ done — integration pins cqrs-htmx v4.19.1 with the refreshed go-cqrs-lite set and the pin hold lifted (TODO_LIST.md:200)
32. ~~Reconcile Dependabot PR #122 (likely stale after the re-pin).~~ routed to TODO_LIST "Dependabot's open updates against the pins of 2026-12-07" (TODO_LIST.md:166; judged 2026-12-10)
33. ~~Retire or fix `ci-preflight` so CI can be genuinely green.~~ routed to TODO_LIST "CI: restore the SSH_PRIVATE_KEY Actions secret" (TODO_LIST.md:61; judged 2026-12-10)
34. ~~Fix `tag-module.sh`: create tags before `--tidy-integration`, and use `--global` insteadOf.~~ done — scripts/tag-module.sh now creates the tags (step 2) before --tidy-integration (step 3), and the insteadOf rewrite ships as GIT_CONFIG_* env, repaired and proven live 2026-12-08 (AGENTS.md:153)
35. ~~Add the clock step / automation to the CHANGELOG dating in the release ritual.~~ done — the release ritual step 2 says to run date first and demands the section date equal the tag creation date, with the midnight re-date rule and scripts/check-tagged-changelogs.sh comparing the two (AGENTS.md:149)
36. ~~Extend the AGENTS stale-cache gotcha with the **local re-cut** variant and this session's exact purge recipe.~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-15)
37. ~~Land the API-diff script as `scripts/check-api-delta.sh` and wire it into the pre-tag gate (`--expect-additions-only`).~~ routed to TODO_LIST "Release ritual step 1: file the" (TODO_LIST.md:55; judged 2026-12-15)
38. ~~Add `scripts/purge-module-cache.sh <module> <ver>` (download dir + extracted dir + VCS clone, read-only aware).~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-15)
39. ~~Audit every script for `GOFLAGS=-mod=mod`.~~ done — the audit is recorded: the scripts carry no mod=mod anywhere (scripts/, .githooks/, .github/) and every script clears GOFLAGS itself (2026-12-10_03-37_manager-session-15-fourteen-judge-passes-applied-154-strikes-three-reports-archived-p1-row-closed-citation-audit-verify-all-read-harvest-batch-written-not-landed-status-self-review-and-next-50.md:34)
40. ~~Harvest report #1 and this report into TODO_LIST with `--pre-flight` on each line.~~ done — both reports are harvested: report #1's asks ride the rows of the 2026-12-10 batch, this report's remainder rides the eleven rows landed today (2026-12-15_07-25_manager-judge-session-142-strikes-harvest-batch-landed-stale-citations-repointed-parallel-manager-owns-the-floor-train-status-and-next-40.md:29)
41. ~~Measure the docs-gates state (`annotate`, `audit-all`, `cadence`) — untouched for two sessions.~~ done — the docs-gates state was measured and recorded on 2026-12-10: annotate PASS, audit-all FAIL at 71 unharvested items, cadence FAIL at 39 unarchived reports with the oldest 27 days (2026-12-10_03-37_manager-session-15-fourteen-judge-passes-applied-154-strikes-three-reports-archived-p1-row-closed-citation-audit-verify-all-read-harvest-batch-written-not-landed-status-self-review-and-next-50.md:126)
42. ~~Write the appshell train as a runbook in `docs/agents/` (13 documents is too much to re-derive).~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-15)
43. ~~Add a release close-out checklist file (the order I reconstructed from prose twice).~~ routed to TODO_LIST "Release tooling, four remainders" (TODO_LIST.md:174; judged 2026-12-15)
44. ~~Verify the next master CI run end-to-end and record it.~~ done — the next master runs were verified job-by-job and recorded: run 47856449248 on d97d9ddaf with 49 jobs, 47 success, only the designed ci-preflight and structure-linter pair off, then runs 47862015111 and 47892975009 the same way (2026-12-07_21-18_appshell-v010-published-and-green-integration-leg-two-guards-second-session-overlap-status-and-next-50.md:34)
45. ~~Re-run the full pre-tag gate on the final pushed tree for a green record on the closing commit.~~ done — the release gate ./scripts/pre-tag-checks.sh appshell/v0.1.0 exited 0 on 2026-12-08 at 22:20 on the closing tree with the proxy pass in place (TODO_LIST.md:50)
46. ~~Confirm `example-smoke` exercises the new `Endpoints` config (or add it).~~ done — example-smoke exercises the new Endpoints config: two green probes hit /endpoints, 401 unauthenticated and 200 with ops plus ENDPOINTS_PASS (2026-12-09_20-31_fix-it-all-continued-linter-pin-proven-claims-hardened-route-listing-under-e2e-and-smoke-structure-linter-pin-unproven-status-and-next-27.md:39)
47. ~~Add a metrics byte-identity assertion for `AggregatesOnly: false` in integration.~~ routed to TODO_LIST "Metrics: a byte-identity assertion for" (TODO_LIST.md:175; judged 2026-12-15)
48. ~~Clean the template's `result`, `result-1`, `result-2` links (vulnix poison class).~~ done — the three stale build links (result, result-1, result-2) were trashed in the go-service-template checkout, the vulnix poison class of the standing rule (2026-12-10_03-37_manager-session-15-fourteen-judge-passes-applied-154-strikes-three-reports-archived-p1-row-closed-citation-audit-verify-all-read-harvest-batch-written-not-landed-status-self-review-and-next-50.md:36)
49. ~~Decide whether appshell needs any integration presence at all (it has zero sibling imports; likely a composition smoke only).~~ done — decided by landing: integration pins the published appshell/v0.1.0 and integration/appshell_e2e_test.go mounts a shell on a core Service through Shell.Mount(svc), one composition E2E as the item guessed (TODO_LIST.md:56)
50. ~~Re-baseline `art-dupl` if any of the above lands test churn (currently green).~~ moot — the test churn landed but the gate stayed green: the two clone groups this churn could add were not reported, so no re-baseline was needed (2026-12-09_20-31_fix-it-all-continued-linter-pin-proven-claims-hardened-route-listing-under-e2e-and-smoke-structure-linter-pin-unproven-status-and-next-27.md:101)

---

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **Do I execute the appshell `v0.1.0` train now?** You said "get it all done and solved", then asked for this report — so the go is ambiguous again and the tag is immutable. Steps 1-14 above are ready to run in one pass; say the word and it lands in this session.
2. **The daemon's four-module pin bump (`565915794`, already on origin): keep and document, or revert?** It moved `otel`, `preset`, `security`, `systemd` onto core v0.14.0 (and preset onto five new family tags) one hour after those modules were tagged, with no CHANGELOG line. Keeping it means a fast follow-up cut; reverting it means the tree matches the tags again until a deliberate train.
3. **Push the two `go-service-template` commits?** They are verified (`nix build .#app` green, dogfood probe clean) but sit on that repo's master unpushed, and I do not push other repos unasked.

_(Still unanswered from report #1, not re-asked: GitHub Releases policy for the tags — item 22 above.)_

---

## How this report was produced

Nothing outside this session. Evidence: `~/.cache/go-appkit/release-2026-12-06/` (all release logs, listed in report #1), plus this window's reads — the design note's revision history, `appshell/go.mod`, `appshell/exported_test.go`, `appshell/README.md`, `go.work`, `.github/dependabot.yml`, `.github/workflows/ci.yml` (test matrix, `templ-fresh`, `proxy-smoke`), `.github/workflows/govulncheck.yml`, `scripts/check-pin-drift.sh`, `scripts/check-features-claims.sh`, `scripts/module-inventory.sh`, and `git show 565915794` / `git show f871ef60c`.

Guards re-run at close (report #1): features-claims (10), module-inventory (15 rows), tagged-changelogs (13), go-directives, module-licenses (15), pin-drift, gosum-canonical `integration` — all green.

## Errata (appended 2026-12-07 07:05)

- Correction 2026-12-07, verified against `origin/master` at `fcfd161dd` and CI runs `47736185223` and `47742550126`: "nothing has been changed for it yet … nothing is half-wired" held until 02:55 only. Between 02:52 and 04:26 the documentation half of the train (section f items 1 to 11) was applied in the live tree, committed by the auto-commit daemon and pushed by `git sync` runs, so master claims `appshell/v0.1.0` while no tag exists (`module-doc-claims`, `pin-drift` and `proxy-smoke (appshell)` are red). The record is the 07:02 report of the same day.
- Correction 2026-12-07, verified against CI run `47722502443` and a scratch regeneration with `templ@v0.3.1100`: fact 10 (the `templ-fresh` job covers appshell) is true, but the job has been red since the push run for `565915794` (01:27 CET): daemon commit `e88e9e375` reformatted `appshell/frame.templ` without regenerating `frame_templ.go`. The "templ-fresh green" wording of the session summary was wrong. `check-status-index` green for this file.
- Outcome 2026-12-07 16:50 CET, verified against `git ls-remote --tags origin` and the push log `~/.cache/go-appkit/who-pushed.log`: the tag exists. `appshell/v0.1.0` was created at 13:40 CET on commit `345398aa3` and pushed at 13:54 by another session; the proxy serves it, and the fresh-consumer proxy check printed `PASS` at 15:40. The other appshell reports of the day are the 07:02 report (the train on origin ahead of its tag) and the 11:34 report (the second session's status, with the fix and the formatter probes).
