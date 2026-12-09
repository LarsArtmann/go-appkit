# TODO List — go-appkit

> Short-term, actionable, bounded work. Open items only.
> Completed work lives in [CHANGELOG.md](CHANGELOG.md) and each module's CHANGELOG. Long-term vision lives in [ROADMAP.md](ROADMAP.md).

**Updated:** 2026-12-07 (release wave): the thirteen-tag drift-close wave shipped and now sits on origin — core v0.14.0 (route registry + `MetricsConfig.AggregatesOnly`), health v0.4.0 (`WithStrictReadiness` + the boot-panic fix), httpx v0.3.0 (`WithStatus`/`Status[T]`), preset v0.1.2 (go-appkit#84 + #85), and nine dependency-sweep patches (security v0.3.1, otel v0.4.1, flightrecorder v0.2.1, frh v0.1.8, realtime v0.2.1, docs v0.3.5, errorpages v0.1.4, config v0.1.2, systemd v0.2.1); cqrs took no cut (package split only, zero API delta). Integration re-pinned to all thirteen, which UNBLOCKS the P1 preset route-registry adoption below. appshell took its first tag the same day, `appshell/v0.1.0` (2026-12-07; its frozen export contract, golden tests, LICENSE, README and `.golangci.yml` were ready the day before), and its integration leg is in the suite.

**Updated:** 2026-11-21 (adoption-corpus pass + SUPERB v17 routing): the fleet's `docs/review/libs/go-appkit.md` corpus read IN FULL — 28 files / 27 projects (five landed mid-census and were folded in) — rendered as the adoption review (`docs/review/apps/2026-11-17_go-appkit-adoption-review.html`): 7 direct adopters of 27 reviewed, 9 warm with named triggers, 11 fit/doctrine declines, ZERO docs-driven rejects; the "why not the default yet" diagnosis (timing, unit-of-adoption, opinion collisions, no on-ramp) routed as the SUPERB v17 default-onramp package (plan: `docs/planning/2026-11-21_01_56-SUPERB-v17-the-default-onramp-plan.html`; new P2 row below).

**Updated:** 2026-11-13 (docs-health corpus pass + the preset shutdown fix): the audit-all regression (archived staleness report item 42) closed with a verified Won't-implement verdict, and the stale "STILL OPEN" verdict in the archived core-v050 report corrected (the statusRecorder USER GATE was DECIDED 2026-10-13 — declined at source level, errorpages CHANGELOG). The 2026-0* docs corpus swept: the samber/do health review's 8 roadmap items verified against code + annotated inline (F1-F7 SHIPPED: go-health#7 closed completed, the integration health-stack E2E, `health/doadapter.AsShutdowner`, the deliberate 1.27.3 floor; F8 auditlog stays demand-gated), SIX resolved outgoing asks archived with a manifest (`docs/feedback/outgoing/archived/` — gosse/httputil drafts, go-health sentinel, golicenses dropped-premise, httputil-v160, both posted consumer heads-ups), today's dedup report indexed in docs/status/README.md. **TWO REAL FINDINGS fixed en route:** (1) **master's `test (./preset)` job was RED since 2026-11-08** — the daemon dep bump (`e1a1b55`) moved preset onto core v0.12.0 without a suite re-run, exposing the root bug: preset wired the realtime hub drain into `ShutdownHooks` (AFTER the bounded server wait), so any open SSE stream burned the whole 15s `ShutdownTimeout` and failed graceful shutdown; FIXED at root — hub drain → `DrainHooks` per `Hub.Shutdown`'s own contract (shutdown with an open stream: 15s failure → ~2ms, pinned by `TestRealtime_StreamsEvents`; preset CHANGELOG [Unreleased]; the bisect's fossilized v0.11.0 pin downgrade `92c34f7` superseded — pin restored to v0.12.0). (2) **the nightly govulncheck failure triaged: GO-2026-6859** (net/http@1.27.3, fixed in 1.27.4, callable from otel/OTLP paths) — floor train is the P1 row below. Also landed: cqrs `scanner.Err()` final check + 5 redundant test-site type args dropped (the 2 production passthroughs KEEP explicit instantiation deliberately — dropping trips v2.15 wrapcheck), the testkit-twin structural comment at root `testhelpers_test.go`, the art-dupl snapshot generator header + gate mode-note, AGENTS truth-sync (Recovery finding resolved, consumer notices POSTED, govulncheck clean-record marked stale). Report: `docs/status/archived/2026-11-13_14-43_dedup-to-zero-session.md` (this pass executes its §f harvest, question g3 granted).

**Updated:** 2026-11-08 (folded-contract release wave): the 20.2 folded contract SHIPPED as **cqrs v0.9.0 + realtime v0.2.0** (`NotifyFolded`/`FoldedEvent`/`FoldedNotifier` + `FoldedSource[S FoldedSignal]` — broadcast-strictly-after-fold, zero cross-imports, single drop counter; the W5-C2 discriminator E2E lives in integration with a deterministic negative control), the **W3 remainder batteries SHIPPED as httpx v0.2.0** (B3 WrapWriter+httpxtest, B4 Conditional on go-etag/server + IMS precedence, B5 negotiation on go-codec, B7 WriteDeadline; LICENSE rides the tag; integration pins httpx for the first time with a B4-through-default-stack E2E), and **systemd v0.2.0** (`Install` returns the wired Hooks — failed-start watchdog stop; source-compatible signature change). v1.0.0 exit-criteria criterion 1 MET (two consecutive additions-empty core tags); criterion 5 (PapDashboard overlap + joint release cycle) is the sole blocker. Two harness bugs root-caused on the way (helper-scoped ctx cancels killing the SSE stream and — the subtle one — the projectionhost run-ctx); one real engine lesson recorded: a gated fold deadlocks watermill's synchronous bus publish (GoChannel.Publish waits for the worker rendezvous) — the control now defers its marker non-blockingly. **WAVE CLOSED 2026-11-08 (~10:0x): all four tags PUSHED + proxy-verified (`.zip` 200 ×4); integration re-pin repaired against the published trees (the first insteadOf tidy predated the httpx+systemd re-cuts — two stale zip hashes replaced via the stale-VCS-cache recipe, gosum-canonical GREEN, no tag moved); fresh-consumer ×4 compile-level GREEN; verify-all + boot smoke + all offline guards green; CI on final code commit `6c6c9e6` 43/44 green (only the designed ci-preflight secret red). Two post-push fixes rode the close-out: verify-all.sh's lint loop now prints FAIL verdicts instead of dying silently under set -e, and httpx's wrapcheck suppression is version-proof across golangci 2.14/2.15 (config ignore-sig, not inline nolint). Full narrative: the two 2026-11-08 status close-outs.**

**Updated:** 2026-11-07 (continued mandate — C1 + capability trains): **C1 SHIPPED as core v0.12.0** (the composition swap executed exactly per the spike plan-of-record: `Service` composes on `httputil.Server` via `NewServerListener`, fresh-server-per-Start, all pins preserved, restart-after-shutdown GAINED, G1 TLS sketch in spike §6; ZERO API diff — freeze-cycle anchor semantics hold) and the **otel rename train SHIPPED as otel v0.4.0** (semconv v1.26.0→v1.43.0 + `deployment.environment.name` TOGETHER, watch row closed) plus **config v0.1.1** (x/sys v0.49.0 clears GO-2026-5024 entirely + the collectFields lint-red refactor from v0.1.0). Verified: full core suite `-race`, preset + health satellites, integration against the three tags, example-smoke GREEN, lint 0 on all touched modules, guards green (features-claims 7, pin-drift 32 OK, consumer-claims). CONTINUED same session: **C2+C3+C4 SHIPPED as httpx v0.1.0** (the handler-DX battery module: B1 ResultHandler, B2 bind + validation, B9 no-leak errors, test-pinned errorpages parity oracle; full satellite onboarding — CI matrix, govulncheck matrix, dependabot, go.work, lint config, structure-linter 0). C5 subtask 20.1 ALSO DONE same session: the W5-C2 folded-contract DESIGN NOTE landed (`docs/planning/2026-11-07_w5-c2-folded-contract-design-note.md` — the race timeline, the broadcast-strictly-after-fold contract, `cqrs.NotifyFolded` + `realtime.FoldedSource` API sketches adapted to the engine's Projection interface, ordering hazards, the CV discriminator acceptance test spec, and the 20.2 train plan). OPEN TAIL: httpx/v0.1.0's TAGGED tree lacks the module LICENSE (added in-tree 2026-11-07 post-tag; the health v0.3.1→v0.3.2 precedent — pkg.go.dev renders unlicensed until the next httpx tag carries it). NEXT in queue: 20.2 contract implementation (cqrs+realtime trains through published tags), then the W3 remainder batteries (B3/B4/B5/B7, B6/B8 owner-gated on H8).

**Updated:** 2026-11-07 (SUPERB v14 tag wave + session partials): the accumulating tag train SHIPPED and consumer-verified — **core v0.11.0** (WrapOnce hook classification + floor 1.27.3; zero API delta, `go doc -all` proof), **health v0.3.2** (LICENSE on the module page), **systemd v0.1.1** (runnable Examples + README truth), **errorpages v0.1.3** (Mount 405-swallow godoc) — integration re-pinned + suite green, fresh-consumer 4/4, setup/v4.17.0 consumer-claims refresh. Session partials CLOSED: L1 fleet lint ALL GREEN, L2 govulncheck 14/14, L3 example-smoke GREEN, L4 counts true, L5 nightly CI govulncheck workflow (pinned scanner), L6 quiet-run captured probes + grounded default, L7 SigNoz flip SUBSTANTIALLY MET (otel semconv-repin + attribute-rename train unblocked). Owner asks PACKAGED: H8 seam (`docs/planning/2026-11-07_h8-route-seam-owner-ask.md`) + auth-bridge (`docs/planning/2026-11-07_auth-bridge-owner-decision-memo.md`) — both decisions open (owner-gated). THE TAG-MOVE INCIDENT + deferred-leg lesson recorded as an AGENTS gotcha. Report: `docs/status/archived/2026-11-07_08-50_four-tag-wave-tag-move-repair-and-session-partials.md`. Execution plan: `docs/planning/2026-11-07_04-09_SUPERB-v14-pareto-ship-adoption-and-core-trains.md`.

**Updated:** 2026-11-07 (whole-list execution session): FLOOR TRAIN EXECUTED standalone — go 1.27.3 across all 14 go.mods + go.work + the 13 satellite lint pins + the integration fixture + every living-doc prefix, fleet build+vet+test ALL 14 GREEN, GO-2026-6809 cleared, govulncheck clean (row closed; config carries one informational UN-CALLED windows-only x/sys finding, deferred to its next train); machine go default RESOLVED by execution (per-user nix profile go1.27.2 + `GOTOOLCHAIN=auto` — open question 1 retired, AGENTS toolchain paragraph rewritten); pkg.go.dev flightrecorder page RENDERS (the 10-18 404s were crawler lag, row closed); go-sse v0.7.0 (2026-11-04, carries DefaultSubscriberBuffer) + cqrs-htmx v4.16.0 confirmed HELD by the recorded 2026-11-06 templ-breakage hold — watchlist re-stamped; scaffold DECIDED = template repo, generator declined with triggers (`docs/planning/2026-11-07_appkit-scaffold-verdict.md`); systemd runnable Examples + README release-state truth fix landed; quiet-run resource gates (/tmp space + cache writability) shipped; battery-swap template leg confirmed already done (A-train), per-repo instances remain.

**Updated:** 2026-11-06 (cross-app integration audit + SUPERB v12 routing): consumer-side fleet audit landed (`docs/review/apps/2026-11-06_integration-burden-audit.md` — 39 Go apps; go-appkit 6/39 direct adopters, below every block it composes; 22 config packages, 16 embedded-migration sets, 10 JWT, 9 SSE, 9 shutdown hand-rolls). Routed: preset spine (config F1 + `appkit/preset`), scaffold decision, adoption-wave recipes, auth-bridge owner gate — plan: `docs/planning/2026-11-06_01-00-SUPERB-v12-app-composition-preset-plan.html`. Battery-spec D1/D3/C2 demand numbers strengthened by the same audit (no new rows — the W3-W5 row owns them). **Numbers CORRECTED 2026-11-06 late:** the audit's population/adopter figures were counter-undercounts (case-mismatched meta names dropped ~10 Go apps incl. 2 adopters); the fixed counter (`scripts/count-adopters.sh`, re-baselined) computes **41 Go apps, go-appkit any 9/41, direct 7/41** — the audit's raw per-app table stands, its headline denominator and the "22 config packages" class claim are corrected in the audit doc's Errata 2.

**Updated:** 2026-11-03 (fleet-audit + composition-mission session): server_timing adopted into core's default stack (outermost, `ServerTiming *bool` knob), `appkitotel.Recovery` delegated to httputil `RecoveryWithConfig`+`OnPanic`, `appkit.RegisterClassifications()` fleet-default registry shipped, 12-lib fleet audit landed (`docs/review/libs/`), 13 owner decisions recorded (SUPERB v11 plan: `docs/planning/2026-11-03_21-31_SUPERB-v11-composition-mission-execution-plan.md`), all W3-W5 batteries blanket-promoted. HARVEST routed the repair backlog + adoption rows below (sources: the three 2026-11-03 status reports §f).

**Updated:** 2026-11-02 (docs-health full pass): master tip's CI reds fixed in-tree — the 2026-11-01 daemon commit carried dependabot's integration bump (health v0.3.0, go-health v0.8.1) past the `documentedPins` fixture and the AGENTS release state; both re-aligned and re-verified (integration `-race` green hermetic, pin-drift 28 OK). Same pass: README floors 1.27.1→1.27.2 + the retired-`GOEXPERIMENT` jsonv2 note rewritten; FEATURES gained the health v0.3.0 rows; the 2026-06..09 status reports annotated + archived (`docs/status/README.md`); completed rows purged — dispositions live in module CHANGELOGs, AGENTS.md, and the status reports, never here.

**Updated:** 2026-11-02 (SUPERB v10 full execution): the plan's M3–M26 + F95 all executed — routed-destinations guard + corpus sweep (a467328), PR wave fully disposed (5 merged, 7 superseded), three new composition E2Es (security×errorpages, flightrecorder, i18n Language) green under `-race`, testkit helper family landed + root migrations (satellite/integration ride the next core train — import-cycle + hermeticity constraints discovered), ghost-API KEEP verdict, core-v1 blockers re-verified (criterion 1 ARMED), watchlist as-of refreshed (nixpkgs drift verdict: unstable at 1.26.10, below our floor), pma owner checklist + ignore-ask final text, samber/do draft ruled FILE-WORTHY, exact-token lesson committed in crush-config (local, unpushed). Full verdicts annotated on the plan's M-table; narrative in the status report.

**Prior waves:** every wave has a point-in-time report indexed in `docs/status/README.md` (the canonical status tree) — verdicts are annotated inline there; this header no longer duplicates them (charter: completed work lives in module CHANGELOGs + reports, never here).

> **Release-state ownership (decided 2026-09-16):** `AGENTS.md` → _Release State_ is the SINGLE OWNER of release facts. This header links history only; status reports are point-in-time snapshots with as-of dates and never get updated afterward. Index: `docs/status/README.md`.

**Updated:** 2026-11-28 (route-registry adoption): core's `Service.Routes` seam + opt-in `GET /endpoints` listing landed UNRELEASED; the preset half is parked on the next core tag (P1).

**Updated:** 2026-11-28 (native query log close-out, SUPERB plan T23): the go-cqrs-lite half of the native query log is on that repo's master (`9d5d3014c`, unreleased) and the cqrs-htmx transport is on its master, with the setup half on a branch behind root `v4.20.0`; this module's adoption of the upstream additions is the new P2 row.

**Updated:** 2026-12-04 (cqrs v0.11.0 release close-out + the foreign-tag incident): the native query-log adoption SHIPPED as cqrs v0.11.0 (2026-12-03; its P2 row is closed below). Its tag push had stalled for hours behind 1030 go-cqrs-lite tags that sat in this checkout, so master carried an integration pin to a local-only tag through four manual pushes (three red CI runs); tags cross-checked and deleted, release tag on origin + proxy, gosum-canonical green, release claims brought level (AGENTS, FEATURES, MODULE_INVENTORY, consumer pin `setup/v4.18.1` on core v0.13.0, security pin v0.13.1), pre-tag gate floor check fixed (published floor, not go.work). Machine facts corrected: the auto-commit daemon does NOT push (`auto_push: false` since 2026-12-02) and this checkout's commit-time hook directory override is unset, so the tracked commit checks are inert (rows below). Report: the 2026-12-04 01:15 report under `docs/status/`.

## Status Legend

- [ ] **OPEN** — actionable, not yet started.
- [~] **PARTIALLY DONE** — started but incomplete.

> No `[x]` items here. When a task finishes, it moves to the module CHANGELOG and is removed from this list.

---

## P1 — High impact (release correctness)

- [ ] **preset: adopt the core route registry (UNBLOCKED 2026-12-06 by core v0.14.0; parked 2026-11-28):** core's `Service.Handle`/`HandleFunc` + `ServiceConfig.Endpoints` were unreleased, and preset's hermetic builds (CI test matrix, fleet-lint, example-smoke all run `GOWORK=off`) resolve PUBLISHED core, so the prepared preset half was parked to keep those jobs green. That gate is gone. Re-apply by PORTING the endpoints half, NOT by `git restore --source=54370ac --worktree -- preset/`: that commit predates the #84/#85 boot fixes and the dependency sweeps, so a blind restore reverts 12 files and silently deletes both fixes. Read the prepared half (`git show 54370ac:<path>`, `git diff 54370ac^ 54370ac -- preset/`) and apply the passthrough hunks onto the CURRENT tree: the `Endpoints` passthrough, the realtime leg mounted through `svc.Handle`, `preset/endpoints_test.go` (fix the response-drain finding: drain `resp.Body` before `Close`), README + CHANGELOG `[Unreleased]`; then bump `preset/go.mod` to core v0.14.0, verify hermetic (`GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` + lint from `preset/`), then flip the preset FEATURES row.
- [ ] **Integration re-pin: a proxy-resolution pass as the mandatory final step (routed 2026-12-06 from `docs/status/archived/2026-11-08_12-13_release-wave-closeout-verified-and-self-review.md` §f item 2; the standing-rule yes/no is §g item 3 there, owner gate):** `scripts/tag-module.sh` runs its optional integration flag only when asked; make the pure proxy-resolution pass (fresh `GOMODCACHE`, no `GOPRIVATE`, `GOPROXY=https://proxy.golang.org`) the default LAST step of every integration re-pin, so a go.sum built from a stale VCS clone or a moved tag fails before the push. The stale-hash class of the 2026-11-07 four-tag wave (three incidents) would have been caught pre-push. Acceptance: the pass runs unless an explicit opt-out flag is given, `./scripts/pre-tag-checks.sh` stays green, and release-ritual step 6 in `AGENTS.md` names the step. CLAIM 2026-12-07 22:10 (the manager session): this row is being executed now. `scripts/tag-module.sh` gets the pass after the appshell session's push-order change of 21:42 (still uncommitted when this claim was written, so that file stays the appshell session's until its change is committed), and the release ritual steps 5 and 6 in `AGENTS.md` get the sentence that names the pass.
- [ ] **Claims guards: a same-day venue for the offline legs (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 19):** `scripts/check-consumer-claims.sh` and `scripts/check-features-claims.sh` run only before a tag; run their offline legs (claims parsing against the tree) in the pre-commit hook or a CI guard job so a stale claim fails the day it lands; the network legs stay where they are. Done when a planted stale claim fails the chosen venue.
- [ ] **Pre-tag gate: a committed self-test for the tagged-artifact section (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 16):** `scripts/pre-tag-checks.sh` asserts the TAGGED artifact's go.mod (directive at or above the floor, no toolchain line, no filesystem replace) through an inline harness that has no committed self-test; add one that plants each bad artifact shape in a throwaway worktree and asserts the gate fails on it. Done when the self-test runs in CI and fails on a planted bad shape.
- [ ] **`check-go-tidy-stable.sh`: release-window shape (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 18):** give the guard the DEFERRED shape `check-gosum-canonical.sh` already has inside a release window (a pinned family tag that is local-only or not yet on the proxy), or document in the script header and the release ritual why it reads red there. Done when one release-window run prints DEFERRED or the documented reason instead of FAIL.
- [ ] **proxy-smoke: retry or annotate the `sum.golang.org` stream error (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 26):** the fresh-consumer proxy smoke died once on a checksum-database stream error and went green on a plain rerun; add a bounded retry around the download step, or an annotation in the workflow naming the transient class and the rerun command. Done when the workflow carries it and one forced failure shows the retry or the note.
- [ ] **Release ritual step 1: file the `go doc -all` diff for core v0.12.0 to v0.13.0 and script it (routed 2026-12-06 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 12):** the source diff already confirms the zero-API-delta claim, but the literal ritual step was never run or filed and can be skipped again; run it once, file it with the train record, then ship `scripts/check-api-diff.sh` so the step is one command. Done when the ritual text names the script and the filed diff is linked.
- [x] ~~**appshell release train: commit, publish and the first tag (routed 2026-12-06 from `docs/status/2026-12-06_08-11_appshell-landed-unreleased-lint-zero-twenty-guards-green-first-tag-is-the-owners-act-status-and-next-8.md` section f items 1 to 3):**~~ done (2026-12-07): the module is on master and on origin (CI run `47695944491`: the appshell slot of the test matrix, `templ-fresh`, `art-dupl-gate` and `fleet-lint` green on their first live runs), and the first tag `appshell/v0.1.0` was cut with its same-train steps: the dated changelog, the release-state wording of every document that said unreleased, the proxy-smoke slot, a green gate, the proxy check (a fresh consumer resolves the tag through proxy.golang.org) and the module inventory row. The integration leg landed the same day: `integration/go.mod` pins the published tag, `documentedPins` lists it, and `integration/appshell_e2e_test.go` mounts a shell on a core `Service` through `Shell.Mount(svc)` (document, partial, lock banner, `TestPartialsScriptFree`). Never skip a red guard.
- [ ] **appshell after the first tag: the open follow-ups of the 2026-12-07 release (routed 2026-12-07 from `docs/status/2026-12-07_07-02_appshell-train-published-ahead-of-its-tag-three-ci-guards-red-templ-stale-status-and-next-50.md` section f):** (1) owner decision, GitHub Releases: tags only (the standing practice: every earlier release tag has no release page) or one page per module tag from its CHANGELOG section; (2) owner decision, when the second leg of the appshell module row below starts (the one-call composition with appkit's own contributors): now that `appshell/v0.1.0` is published, or after the browser-history migration; ~~(3) `scripts/tag-module.sh` sends master and the tag in one command, so the first CI run of a module with a `proxy-smoke` row can resolve before the proxy serves the tag: send the tag first and master after the proxy answers (the 2026-12-07 order)~~ (3) half done 2026-12-07 — since commits `2b935cae6` and `b0cd0b07c` the script sends the tags, waits (`scripts/wait-for-proxy.sh`: proxy.golang.org only, a throwaway module cache, a self-test whose second leg must fail) and sends master last; the release ritual names that order; still open: repair or retire its flag that bumps the integration pin, reported broken (it sits with the 22:10 claim on the integration re-pin row above); ~~(4) templ hygiene: one templ CLI version for the repository (the machine CLI and the pinned generator differ on two comment positions in `navlist.templ` and `views.templ`), and a `templ fmt -fail` step in the CI `templ-fresh` job~~ (4) done 2026-12-07 — both templates carry the layout the pinned `templ fmt` writes and stay byte-equal under the machine CLI's `fmt` (5 of 5 templates), and the CI `templ-fresh` job runs `fmt -fail` before it regenerates, as `scripts/check-templ-fresh.sh` does (its self-test proves a fresh copy, a stale file and a misindented template); (5) one owner per release train: a P1 row gets a claim sentence before the first edit, so a second session stops — CLAIM 2026-12-07 22:50 (the session of the 21-18 report): this row, the integration section of `FEATURES.md`, the CI job `templ-fresh`, `scripts/check-claims-before-push.sh` and `scripts/install-hooks.sh`; (6) the agent notes' version claims (the Latest per module sentence) are judged at the tag gate and by CI only, not by the new pre-push claims guard, which reads `FEATURES.md`.

_The live P1 is NARROWED AGAIN (2026-10-14, owner-ruled workflow split): the test matrix no longer waits on the secret at all — it runs UNAUTHENTICATED on every push (every `larsartmann/*` dependency repo is public; SSH steps remain as a secret-conditional fallback). The secret now gates exactly one CI leg: the `structure-linter` job, whose binary repo is the one family repo that is private. ci-preflight stays as the single loud red carrying the restore instruction until then._

- [ ] **CI: restore the `SSH_PRIVATE_KEY` Actions secret (P1, integration audit 2026-09-23; NARROWED 2026-10-14):** owner-only fix (repo secrets are invisible to agents) — GitHub → Settings → Secrets → Actions. Acceptance: one push where the `structure-linter` job RUNS (not skipped) and is green — the matrix, guards, proxy-smoke, and example-smoke already run unconditionally. (History: ssh steps gated off `pull_request` since `1c4d9b9`; one-loud-failure preflight shipped as `67c2a61`; matrix decoupled from the secret by the 2026-10-14 split, actionlint-validated.)
- [ ] **Branch protection: require the guard jobs on master (owner-only; routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 10):** this repository has no branch protection (the 2026-11-29 07-03 report, its line 78), so the guard jobs run after a push and no check refuses a red one; the owner turns on "Require status checks to pass before merging" under GitHub → Settings → Branches for `master` with the offline jobs that must never be red there (`go-directives`, `go-tidy-stable`, `pin-drift`, `fleet-lint`, `routed-destinations`, `status-index`, `art-dupl-gate`) and leaves the designed-red `ci-preflight` and the `structure-linter` job, which waits for a secret, out of the required set. Done when a push that fails a required job is refused, or the owner states the decision to keep `master` unprotected.
- [x] ~~**Heal master CI (P0, docs-health audit 2026-11-21: `docs/status/archived/2026-11-21_02-10_docs-health-audit-floor-drift-and-master-ci-red.md`):** the 1.27.4-floor downgrade (daemon `b04fc20`, 2026-11-13 19:40, gvac normalize fired because the floor sat ABOVE the machine toolchain) has kept every master push run RED since 11-15 — 4 consecutive failed CI runs (go-directives, agents-deps, pin-drift, art-dupl-gate, fleet-lint, cqrs-lint, proxy-smokes, tests), unattended; the 4 local commits (floor restore + doc fixes + SUPERB v17 rows) are UNPUSHED; on owner go: push → tip-CI green → triage each still-red job as cascade vs genuine → re-run the blocked 2026-11-20 dependabot PRs off the healed base → byte-verify the daemon-carried commits against the verified tree.~~ **CLOSED 2026-11-21 03:30 (push + triage, owner-authorized via the audit's question 1):** pushed `2292838..abbd36f` — the healing run flipped go-directives, agents-deps, art-dupl-gate, fleet-lint, cqrs-lint, ALL proxy-smokes, and the ENTIRE test matrix GREEN (the 6-day red wave is over; run 44852930481); byte-verify DONE (worktree at HEAD: build+vet+root `-race` green on the committed tree); the ONE genuine remaining red was pin-drift's catch of a FRESH upstream release — httputil v1.9.0 published while integration pinned v1.8.0 (LATEST-only charter) — fixed by the charter re-pin ritual (fixture `pin_drift_test.go` + `go.mod` together; `check-pin-drift` GREEN; integration suite `-race` 7.8s GREEN, no contract broken) and pushed `6fe45c7` (final tip verdict run 44856249713: failure with EXACTLY the two designed legs — ci-preflight secret-red + structure-linter secret-skip; EVERY real job GREEN, pin-drift included); ci-preflight stays DESIGNED-red and structure-linter stays secret-skipped by design; all 10 open dependabot PRs `@dependabot rebase`-triggered off the healed base (74/73/72 are httputil v1.9.0 module bumps, consistent with the release).
- [x] ~~**Floor train go 1.27.3 → 1.27.4 (GO-2026-6859, triaged from the 2026-11-13 nightly failure, run 43358725891):** stdlib `net/http@go1.27.3` vulnerability, fixed in `go1.27.4`, CALLABLE from otel's OTLP paths (`otel.init` → `otlptracehttp` chains + `Provider.Shutdown`) — the "14/14 clean" record is stale until this lands. Recipe = the 2026-11-07 standalone floor train: all 14 go.mods + go.work + the 13 satellite lint pins + the integration `documentedGoDirective` fixture + every living-doc `GOTOOLCHAIN` prefix, then verify `check-go-directives` 14/14, the fleet build+vet+test sweep, govulncheck CLEAN, and push + tip-CI. (`GOTOOLCHAIN=auto` picks the toolchain from go.mod; the first build fetches 1.27.4 into the shared cache.)~~ **CLOSED 2026-11-13 (standalone floor train, same-day):** all 15 go.mods (14 released + integration) + go.work at `go 1.27.4`; the 14 `.golangci.yml` pins (13 satellites + integration; root stays major.minor `1.27`); integration `documentedGoDirective` fixture + workspace-guard instruction string + charter-guard default + `config/example` comments + example-smoke/quiet-run script pins + every living-doc `GOTOOLCHAIN` prefix and current-floor prose (README/AGENTS/TODO/18 module docs; HISTORICAL train facts kept verbatim). VERIFIED: check-go-directives green; parity/charter/touched-modules OK; `verify-all.sh` fleet sweep ALL GREEN (30 PASS, 0 FAIL); root + integration `-race` green; govulncheck CLEAN on root/otel/preset/cqrs/integration — GO-2026-6859 cleared; the 11-11/11-12 nightly failures confirmed = the SAME finding (all three were GO-2026-6859; DB published ~2026-11-10); AGENTS toolchain ¶ + govulncheck record rewritten CLEAN.

## P2 — Medium impact (quality & docs)

- [ ] **appshell module: the UI composition shell (routed 2026-12-03 from the owner's "pluggable frontend" ask; canonical record `docs/planning/2026-12-03_ui-composition-shell-design-note.md` v3 (section 11 carries the spike findings), brief `docs/planning/2026-12-03_appshell-design-brief.html`, diagrams `docs/architecture-understanding/2026-12-03_17-33_appshell-ui-composition{,-improved}.{d2,svg}`):** the missing layer is composition, not components: templ-components ships `AppShell`/`SidebarNav`/`Base`, yet five surveyed apps (dnsblockd, webphone, bank-sync, CV, browser-history) each re-assemble a shell, each re-declare a page registry (CV `brainPage` and browser-history `appPage` are the identical four-field struct), and they diverge across four htmx versions, three nav wirings, four partial-detection mechanisms and three theme policies. Design: a boot-time `Builder` that checks and freezes into a concurrent-safe `Shell`; `Page` descriptors declared once and projected into sidebar, mobile nav, command palette and `<title>`; tri-state gates (`Hide`/`Lock`/`Allow`, declared by name); seven independent policy axes (runtimes loaded, nav wiring, partial detection, theme, CSP posture, mobile nav, identity gates); partials never render the shell and never carry scripts; a `Contributor` contract and a `Router` interface of one method, `Handle(pattern, handler, summary) error`, the shape of unreleased core `Service.Handle`, with a `MuxRouter` adapter for a plain `*http.ServeMux` (zero core dependency). Readiness verified per cqrs-htmx panel in the note §4.6: the event-store panel plugs in today through its `Config.Layout LayoutFunc`, the login page at component level (Option B), the identity-admin panel cannot host until cqrs-htmx adds a frame hook. Cross-repo state (note §7): templ-components' embedded htmx and its CDN default agree on 2.0.10 at v1.28.0 and `master` (issue #105 tracks the move to 2.0.11, whose commit sits unmerged on `integrate/open-work`), so there is nothing to file there; one candidate ask is recorded, not filed (repo: templ-components): `icons.NameIsValid` rejects the `icons.HandThumbUp` alias the library renders (note §11.3); the cqrs-htmx `adminui` frame-seam ask is drafted in its own row; per-item attributes for `SidebarNavItem`, needed for `PartialSwap` on the library sidebar (webphone), stay deferred (note §6). Legs: (1) satellite module `/appshell`: the module bay (go.mod requiring templ-components v1.28.0 and go-error-family, LICENSE, standalone `.golangci.yml`, doc.go, README with a Build and verify block, CHANGELOG); the descriptor types (`Page`, `Link`, `NavEntry`, `Section`, `Access`, `Gate`); `Builder` with `Section`, `Gate`, `Page`, `Link`, `Slot`, `Contribute` and a `Build()` that is the one error gate and returns one Rejection listing every problem (note §4.8); the contract hooks `Wrap`, `ErrorView` and `LockView` (note §4.8 to §4.12) and the spike-derived proposals of note §11.3 (`Shell.Region`, a document banner, a Datastar source, a page-props overlay, region attributes, a custom header); the immutable `Shell` with `Mount(Router)`, the handler (gate, detect, render), `Frame`, the `Nav` projection and the exported partial answer (`Region`, proposed in note §11.3); the four shell slots (`header-status`, `header-action`, `sidebar-footer`, `tail`) with asset declaration, deduplication and linking; the policies (`Runtimes`, `NavWiring`, `PartialDetector` on `wire.IsHTMX` and `wire.IsDatastar`, `ThemePolicy`, `CSPPosture`, `MobileNav`); the request hooks (`Nonce`, `CSRFHeaders` through `PageProps.BodyDataAttrs`, `HeadExtra`, `BodyClass`); the projections (sidebar, mobile nav, command palette, document title); a freeze test pinning the exported API surface, golden composition tests per policy combination and `TestPartialsScriptFree`; (2) preset leg: `Assemble` and `Mount(svc)` in one call, an env switch only after the module ships, plus appkit's own contributors (the health UI page and status pill, the endpoints listing page, the version and metrics pill); (3) migration train browser-history → CV → bank-sync → dnsblockd → webphone, each proving one policy surface (the first three were measured by the 2026-12-04 throwaway spikes on copies: note §11). Owner decisions (the five open gates of note §10, consolidated 2026-12-04; every later appshell row waits on them): (1) module home and name, `github.com/larsartmann/go-appkit/appshell` and `appshell` proposed; (2) the first migration app, browser-history proposed; (3) dnsblockd's script-free public pages: a `Minimal`-audience shell in v1, or a shell with `Runtimes: none` (proposed: the latter); (4) the runtime source of truth for htmx and Datastar in the fleet: the shell embeds its own pinned copy, templ-components' embed becomes the source and moves to 2.0.11 (issue #105), or the shell only wires URLs the app gives it; (5) `adminui` in v1: a frame seam in cqrs-htmx first (the drafted ask), or v1 without the admin panel (listed through a `Link`). Default already taken unless overruled: the first migration app is browser-history. No appshell work starts before the owner's go (the 2026-12-03 instruction was: status, then wait). **State 2026-12-07:** leg (1) is DONE and released as `appshell/v0.1.0` (tag cut 2026-12-07 on a lint-at-0, guards-green landing: 16 source files, 86 tests; the integration leg that pins the published tag is `integration/appshell_e2e_test.go`, a shell mounted on a core `Service` through `Shell.Mount(svc)`). Legs (2) and (3) stay open, and leg (2) no longer waits for a tag: preset requires published siblings and the tag is published. The last sentence above no longer applies: the owner closed the five gates and gave the go for module code on 2026-12-04, and said "get this all done" on 2026-12-05.
- [x] ~~**appshell design closure: note v3 before any code (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f items 4 to 14):** add an "open contracts" section to the design note and specify every contract v2 leaves open: (1) the error contract, what the handler does when a page's `Render` fails (errorpages through an interface) and on `Hide` (404); (2) per-page middleware and mount composition (setup mounts its panels behind `sessionMW(csrfMW(...))`, `setup/mount.go:66-104`); (3) href derivation for literal, parametrized and home patterns: an `Href` function or a reverse-route table; (4) the lock frame: who renders a page in `AccessLock` (CV's `AuthBanner` pattern); (5) i18n: a label resolver hook, or labels resolved by the app before registration; (6) the Datastar partial contract: what the shell renders and which `Datastar-Selector` and `Datastar-Mode` headers it sets for a `wire.TransportDatastar` request; (7) the types the sketch references but never defines: `Config`, `PageMeta`, `SlotContribution`, `AssetKind`, `SectionFooter`; (8) the audience decision (v1 had audience shells as types, v2 has shells as values) and its consequence for CV's public page, console and dashboards; (9) read CV's sidebar markup and confirm or drop the claim that `hx-boost` on a wrapper is enough for `navigation.SidebarNav`; (10) how `Mount(svc.Mux)` coexists with setup's catch-all (`setup/run_appkit.go:79`) and with published core, which has no `HandleFunc` before its next tag.~~ **CLOSED 2026-12-04 (design note revision v3, commit `1d5622de1`; section 11 in revision v3.1):** every contract is now specified in the note: detector semantics and Datastar fragment responses in §4.3, the error contract with one gate at `Build()` in §4.8, per-page middleware and the setup composition in §4.9, href derivation in §4.10, the lock frame in §4.11, i18n in §4.12, the undefined types in §4.2; the 27 errors of v2 are kept visible in the §2.1 table, and §11 records the 2026-12-04 spike findings.
- [x] ~~**appshell de-risking spike: throwaway, on copies (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f items 15 to 18):** prove the builder-freeze-projection model on real apps before the module exists, one app per step: browser-history first (`Plain` wiring, header-or-query partial detection, cookie theme, body `hx-headers`; count the lines it deletes), then CV's console (`Boost` wiring, sidebar OOB, the `Lock` state), then bank-sync (both runtimes, `CarryParams`, `NotSecFetchNavigate`); write down what the spikes disproved and fold it into the design note.~~ **CLOSED 2026-12-04 (design note §11: revision v3.1, commit `1acf29ef2`, completed in revision v3.2):** all three spikes ran on throwaway copies and none touched a real repo: a prototype of the section 4 model (build, vet and race test green); CV's agent console rewired green (seven files, +398/−148, two of 64 test assertions adapted); browser-history rewired green (seventeen files, +659/−237, eight test functions adapted, two weakened); bank-sync rewired green against a known-red baseline of one unrelated test (four shell files, +445/−186, one test adapted). What the spikes disproved is folded into note §11.3: its scope table names the contract changes the next revision of section 4 must make (`Shell.Region`, `Render` with the writer, two first-class ways to use a shell, a per-request navigation policy, a custom header, a page-props overlay, runtime sources the app gives, asset ordering, navigation knobs).
- [x] ~~**appshell test plan beyond the two named tests (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f items 29 to 36):** a freeze test pinning the package's exported symbol set; freeze-validation tables (duplicate ID, duplicate pattern, unknown gate, unknown section, invalid icon, nil render); active-matching tables (exact, `AlsoActive`, sibling views, trailing slash); handler tests per detector, document against partial, including a history-restore request; contributor error attribution (the error names the contributor); an integration E2E through published tags with `dashboardui` behind `Frame`.~~ **CLOSED 2026-12-04 (design note revision v3, commit `1d5622de1`):** the test plan is the fourteen-row table of note §9, naming what each group pins (golden composition per policy combination, the exported-symbol freeze test, freeze-validation tables, active matching, detector tables including a history-restore request and a request without `Sec-Fetch-Mode`, lock behaviour, the error contract, contributor attribution, Datastar fragments, the script-in-partial refusal, `MuxRouter`, mount composition and the integration E2E through published tags); the tests themselves ride leg (1) of the appshell module row.
- [x] ~~**appshell module-bay extras, one integration rule, first-tag docs (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f items 20, 21, 39 and 50):** at the module bay: the go.work entry, the dependabot entry, `docs/MODULE_INVENTORY.md` and a section in the module-details doc under `docs/agents/` (the charter and parity guards compute the first two), plus `STACK.md` for the module and `stack-drift-check.sh` (owed at inception by the stack-selection skill); at the first tag: the appshell terms in `docs/DOMAIN_LANGUAGE.md` (Shell, Builder, Page, NavEntry, Gate and Access, Contributor, Slot) and the FEATURES and ROADMAP rows. Done 2026-12-04: the integration rule (pages register once, and `/endpoints` stays a separate projection that appshell never feeds) is written in design note §4.9, commit `1d5622de1`, and rides leg (1) of the appshell module row; everything else in this row waits on the owner's go.~~ **CLOSED 2026-12-06 (in the working tree, uncommitted; `docs/status/2026-12-06_08-11_appshell-landed-unreleased-lint-zero-twenty-guards-green-first-tag-is-the-owners-act-status-and-next-8.md`):** the go.work entry (through `./scripts/check-workspace-charter.sh --fix`), the dependabot entry, the module-details section, `STACK.md` (the stack drift check passes), the domain terms (38 rows), the FEATURES and ROADMAP rows and the module inventory row (`appshell`, newest tag `(none)`) are landed; the tag steps proper live in the appshell release-train row of P1.
- [ ] **appshell follow-ups after the landing (routed 2026-12-06 from `docs/status/2026-12-06_08-11_appshell-landed-unreleased-lint-zero-twenty-guards-green-first-tag-is-the-owners-act-status-and-next-8.md` section f items 6 to 8):** the two upstream items of the component library (its issues 108, the Datastar self-host ask, and 105, the htmx 2.0.11 move): switch the default of `Config.DatastarSrc` and close the ask in section 7 of the design note when 108 ships, and bump with a regenerated golden and an explained diff when 105 lands; a performance baseline for the module, measured under `scripts/quiet-run.sh` for a frame, a region and `Shell.Nav`, noted under Performance Baselines in the agent notes; and the follow-up cases of the closed spike row below (CV's write responses through `Shell.Region`, dnsblockd with `Runtimes: none` and hidden-input CSRF, webphone with `NoInline`, `Preload` and `PartialSwap`, `dashboardui` behind `Frame`), settled on the real migrations of the train and on the integration leg instead of on throwaway spikes.
- [ ] **SUPERB UI/UX onramp (routed 2026-12-09 from the owner's ask "What could WE do to make it EVEN easier to integrate superb UI/UX into my projects?"; plan of record `docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md`):** 24 tasks in four tiers, none executed yet: three README chapters in appshell (stylesheets; runtime and assets; nonce, CSP and CSRF) and an `appshell` agent guide that routes to them; appshell's scanned-names file plus companion inventories in `tc`, so the synced stylesheet layout carries the shell; the service scaffold on appshell with its gate legs; the BuildFlow ask for `tc css check`; the one-call module's UI leg behind owner question Q1, design first. Done when the plan's six success conditions hold: a recipe that compiles from the published tag, a born-red `tc css check` for appshell, a refused unguarded POST in the scaffold, a first styled page within 60 minutes, appshell named in `stack-selection`, and no API break.
- [ ] **appshell cross-repo ask: cqrs-htmx `adminui` frame seam (repo: cqrs-htmx) (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f item 40):** a `Config.Layout` hook in the `LayoutFunc` shape with an exported meta type carrying the panel's own nav and its asset URLs, so `adminui` can host in a foreign shell (its `Layout` templ takes an unexported parameter type and is hard-called by every page; `NavEntry` is already exported). Drafted 2026-12-04 at `docs/feedback/outgoing/2026-12-04_cqrs-htmx-adminui-frame-seam-ask.md` (commit `5350edd5b`, evidence at cqrs-htmx `master` `3c17a48a16b4`); NOT filed: filing is the owner's word (the github-voice and verify-before-filing skills apply). Whether v1 waits for the seam is owner gate 5 (note §10).
- [x] ~~**appshell cross-repo ask: d2 syntax reference defect (repo: SKILLS) (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f item 43):** replace `style.border-dashed: true` in `architecture-visualization/references/d2-syntax.md` with `style.stroke-dash: 3`; d2 v0.9.0 rejects the first form ("invalid style keyword") and renders the second.~~ **CLOSED 2026-12-04 (SKILLS repo commit `175ae90`):** `architecture-visualization/references/d2-syntax.md:71` now documents `style.stroke-dash: 3`; proven against d2 v0.9.0 (the old form exits 1 with "invalid style keyword: border-dashed", the new form exits 0) and the SKILLS repo's own skill check exits 0.
- [x] ~~**appshell evidence: persist the scout reports (routed 2026-12-03 from `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` §f item 49):** the six scout reports behind the design (plugmarket, the cordis fork, monitor365-ui-sdk, the five-app layout survey, the cqrs-htmx panel seams, transport wiring) existed only in the design session's conversation; re-run them with the output written under `docs/research/` so the brief's provenance paragraph can be followed.~~ **CLOSED 2026-12-04 (six files under `docs/research/`, six rows in the research index):** `2026-12-04_appshell-scout-five-app-layout-survey.md`, `2026-12-04_appshell-scout-transport-wiring.md`, `2026-12-04_appshell-scout-cqrs-htmx-panel-seams.md`, `2026-12-04_appshell-scout-plugmarket.md`, `2026-12-04_appshell-scout-monitor365-ui-sdk.md` and `2026-12-04_appshell-scout-cordis-go.md`, each carrying `path:line` evidence at a named ref; design note §1.1 cites them as its provenance.
- [x] ~~**appshell record alignment: note §10 owner decisions and the brief's snapshot line (routed 2026-12-04 from `docs/status/2026-12-04_05-38_appshell-report-closing-loop-subagent-managed-self-review-and-next-44.md` §f items 5 and 6):** the owner-decision list was consolidated on 2026-12-04 in the "appshell module" row (four decisions), while the design note §10 still lists only the module name, the first migration app and the public-pages gates, and the HTML brief mirrors the note. Add the runtime source of truth for htmx and Datastar and the `adminui` scope for v1 to note §10 as part of note v3, and state on the brief's first screen that it is a dated snapshot of note v2 (2026-12-03), to be marked superseded once v3 lands.~~ **CLOSED 2026-12-04 (design note revision v3 §10, commit `1d5622de1`; brief notice at `docs/planning/2026-12-03_appshell-design-brief.html:915-925`):** §10 carries owner gate 4 (the runtime source of truth for htmx and Datastar) and owner gate 5 (`adminui` in v1), each with its options and consequences; the brief's first screen carries a dated-snapshot notice naming the note as the canonical record that wins where the two differ, so the snapshot is marked superseded without being rewritten.
- [ ] **appshell cross-repo ask: a self-check for the HTML report kit (repo: SKILLS) (routed 2026-12-04 from `docs/status/2026-12-04_05-38_appshell-report-closing-loop-subagent-managed-self-review-and-next-44.md` §f item 34):** a small checker next to `splice-report.sh` that fails on any `style=` attribute, an anchor that does not resolve, a leftover placeholder, or a `<title>` left at "Report Title"; the 2026-12-03 first brief broke two of these and was caught only by a throwaway script.
- [ ] **status index hygiene and a report-close script (routed 2026-12-04 from `docs/status/2026-12-04_05-38_appshell-report-closing-loop-subagent-managed-self-review-and-next-44.md` §f items 41 and 44):** the index table under `docs/status/` is not newest-first (the 2026-11-29 05-30 row sits above the 2026-12-03 rows); move that row, add a newest-first order check to `scripts/check-status-index.sh`, and write `scripts/report-close.sh`, which inserts a report's index row and runs the index, routed-destinations and docs-gates checks as one matrix so the closing loop stops being re-derived by hand for every report. Add (2026-12-04, from the 17-45 report §f item 20): a row-landing helper that generates candidate TODO lines from files, pre-flights them and applies them byte-exact with a land-parity check (the manager pattern that landed seven rows on 2026-12-04 without one retyping error).
- [ ] **docs-gates upstream asks (repo: docs-gates) (routed 2026-12-04 from `docs/status/2026-12-04_05-38_appshell-report-closing-loop-subagent-managed-self-review-and-next-44.md` §f item 42):** let `--dump-items` print each item's verdict (it prints none; a verdict costs one `--explain-item` call per item, fifty for one report); print the matched tokens on every `binds:` and `WOULD-DRIFT` line of `--pre-flight` (finding the culprit token by hand cost two simulation rounds); and accept an explicit harvest citation on a living-doc row (the item numbers a row says it carries) so that a harvest stops depending on token overlap.
- [ ] **record the subagent-manager rules in the crush-config cross-project notes (repo: crush-config) (routed 2026-12-04 from `docs/status/2026-12-04_05-38_appshell-report-closing-loop-subagent-managed-self-review-and-next-44.md` §f item 43):** for mechanical documentation steps run through `zai/glm-5.3-flash` subagents: take the tool's semantics from its `--help` and from what it prints, never from memory; ask for the tool's token table in the first brief when a pre-flight reports binds; give one write scope of one file per subagent and land byte-exact from files with `--land-parity`; simulate in a scratch worktree, never in the real tree; keep scratch in its own namespace and never remove by wildcard a folder that is still being written into; and budget steps, because the four rounds of 2026-12-03 and 2026-12-04 ran about seven hours of wall-clock at box load 136 to 357. Two facts from the 2026-12-04 afternoon run, to record with the rest: a subagent can hang for hours on an auto-backgrounded trivial shell call plus a blocking `job_output` (brief every subagent to keep commands short, poll without waiting and never block; stop a hung writer that has made zero edits and redispatch with the corrections folded into the brief, because messages queued to a hung agent are never read), and the five-hour usage wall of the dispatching service ("usage limit reached", with a reset hours away) cleared within the hour, so retry a failed dispatch a few minutes later before planning around the announced reset. Three more rules from the 2026-12-04 afternoon (the 17-45 report §f item 21): a subagent whose last tool call is still running while its target file is unchanged for fifteen minutes is dead (stop it and redispatch with the corrections folded into the brief; messages queued to it are never read; the hung v3 writer cost three and a half hours); at most one heavy build spike on the large model at a time, with a findings file under scratch as the primary artifact (the five-hour usage wall killed two spikes mid-run and cleared within half an hour); and verify every lead with one command before it enters a brief, or label it a lead.
- [ ] **appshell design note v4: apply the spike-proven contract changes (routed 2026-12-04 from `docs/status/2026-12-04_17-45_appshell-design-v3.2-three-spikes-green-hung-writer-and-usage-wall-status-and-next-36.md` §f items 7 to 10 and 25):** revise section 4 of `docs/planning/2026-12-03_ui-composition-shell-design-note.md` (v3.2) so that its code block, request flow, validation layer and test plan carry the ten REQUIRED rows of the scope table in §11.3: `Shell.Region` and `Shell.IsPartial`, `Render` with the writer (a nil component after a written response means done), the two first-class ways to use a shell (served pages and framed handlers), a per-request navigation policy separate from the route gate, `Config.Header`, `Config.PageProps`, `Config.HTMXSrc` and `Config.DatastarSrc` (no `Runtimes` value may pull a CDN script), asset ordering before `HeadExtra`, the navigation surface knobs (sidebar aria-label and class, mobile navigation brand, title and footer, `Config.Brand`), and `CarryParams` keeping every value of a repeated parameter. In the same revision: refresh the §8 migration-order rows with the spike facts (browser-history tests `?partial=1` by value and has document-only pages; CV passes cqrs-htmx's `RenderPartial` as its detector; bank-sync frames its own handlers instead of mounting pages); settle the Datastar 1.0.4 header contract by reading the `go-datastar/static` v0.8.0 artifact and annotate the three other unverified cells of §1.1 (served runtime bytes, bank-sync's `datastar.js` byte identity, CV's CSP emission order) as verified or accepted-unverified; trim the appshell module row to a pointer at this note; add one dated errata line to the HTML brief naming v4 (annotate, never rewrite); and file the `icons` validator candidate ask of note §7 item 3 only on the owner's word. Not gated on the owner gates: no code is written.
- [x] ~~**appshell spike artifacts: export the diffs, then trash the scratch (routed 2026-12-04 from `docs/status/2026-12-04_17-45_appshell-design-v3.2-three-spikes-green-hung-writer-and-usage-wall-status-and-next-36.md` §f items 11 and 12):** before the throwaway clones under `/tmp/asv3-spike/` (CV's console at `e4fa954`, browser-history at `2e723b9`, bank-sync at `5c00976e`; 449 MB in 85 scratch entries under `/tmp/asv3-*`, on a RAM disk) are trashed, export each clone's diff as a patch file into the repo: about 1,500 changed lines of prior art for the module's implementer (`console_appshell.go`, `api/shell.go`, `internal/server/shell.go`), and index the three files in the research reports index as spike artifacts. Then, after the owner's look, trash the clones and scratch with `trash`, never `rm`.~~ **CLOSED 2026-12-06 (not recoverable; the appshell status report of 2026-12-05 21:12 records the loss):** the throwaway clones under `/tmp/asv3-spike/` and the scratch under `/tmp/asv3-*` were lost with `/tmp` before any export (they were already gone when the session of 2026-12-05 14:08 started: 142 entries), so the three patch files cannot be produced and the research index names none; the prior art stays readable in CV, browser-history and bank-sync themselves at the commits named above (`e4fa954`, `2e723b9`, `5c00976e`). The takeaway is recorded: work in progress lives outside `/tmp`.
- [x] ~~**appshell follow-up spikes after note v4 (routed 2026-12-04 from `docs/status/2026-12-04_17-45_appshell-design-v3.2-three-spikes-green-hung-writer-and-usage-wall-status-and-next-36.md` §f items 13 to 16):** on copies, never in the real trees: rebuild the throwaway prototype from the v4 code block and re-run CV's write responses through `Shell.Region` (the two-renderers finding); dnsblockd (script-free public pages as a shell with `Runtimes: none`, hidden-input CSRF) after owner gates 3 and 4; webphone (`NoInline`, `Preload` theme, `PartialSwap`, the `HeadExtra` config meta), expected to hit the deferred per-item attributes; and `dashboardui` behind `Frame` (the integration E2E of note §9). Fold what they disprove into the note before any module code.~~ **CLOSED 2026-12-06 (superseded by the module; `docs/status/2026-12-06_08-11_appshell-landed-unreleased-lint-zero-twenty-guards-green-first-tag-is-the-owners-act-status-and-next-8.md` section f item 8):** no spike ran: the owner's "get this all done" of 2026-12-05 put the module first, and the module answers a page whose `Render` writes to the writer itself (pinned by `TestMountRenderWrites` in `appshell/mount_test.go`), which settles the two-renderers finding for served pages; CV's own case (write responses through `Shell.Region`) and the other three cases (dnsblockd, webphone, `dashboardui` behind `Frame`) live on in the appshell follow-ups row of P2 and are proved on real migrations and the integration leg.
- [ ] **appshell finding, bank-sync golden test red at HEAD (repo: bank-sync) (routed 2026-12-04 from `docs/status/2026-12-04_17-45_appshell-design-v3.2-three-spikes-green-hung-writer-and-usage-wall-status-and-next-36.md` §f item 17):** `TestChartGapMonthsGolden` fails at bank-sync's committed HEAD `5c00976e` (`internal/server/fragments_chart_golden_internal_test.go`): the golden expects the muted tone `text-slate-600 dark:text-slate-400` while the template at HEAD still renders `text-slate-400 dark:text-slate-600`, and the real working tree carried the fix uncommitted on 2026-12-04. Their repo owns it: get the fix committed so the server package is green at HEAD; until then every bank-sync spike runs against a known-red baseline.
- [ ] **appshell report hygiene: the 20-31 report's mixed table (routed 2026-12-04 from `docs/status/2026-12-04_17-45_appshell-design-v3.2-three-spikes-green-hung-writer-and-usage-wall-status-and-next-36.md` §f item 18):** in `docs/status/2026-12-03_20-31_appshell-ui-composition-shell-design-session-status-and-next-50.md` the `## a)` table has one struck row of ten, so the standalone `check-rows` gate has been red on that file since the 05-38 closing loop struck row 10; strike the other nine rows with their `done at` evidence or record why they stay bare, then re-run the check.
- [x] ~~**cqrs: adopt the native query log (routed 2026-11-28 from the SUPERB plan `docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md` §9.4, close-out T23).** go-cqrs-lite master carries the upstream half since `9d5d3014c` (2026-11-28), UNRELEASED: `query.MetadataKeyClientID` + `query.WithClientID` (a query carries its device key under the event side's `client.id` convention), `query.ForUser`/`query.ForActor` (the query log read by who issued it; `query.ErrJournalRequired` without a journal), `system.DomainConfig.QueryAudit` (the composition root installs the native `query.AuditMiddleware`; the zero value is off), and the SQLite typed-WAL fix that lets `metaengine.JournalSweeper` age out command and query audit rows. Legs, in order: (1) at the go-cqrs-lite tag wave that carries them, re-pin `query/v4`, `system/v4` and `metaengine/sqliteengine/v4` in `cqrs/go.mod` (pinned today at `query/v4.10.1`, `system/v4/v4.19.0`, `metaengine/sqliteengine/v4/v4.9.1`) and move integration's `documentedPins` in the same step; (2) one writer: feed `DomainConfig.QueryAudit` from `EventConfig.Audit`/`AuditPayload` and delete the install in `cqrs/eventservice.go` once the pinned `system.New` does it (the local `commandAuditor` stays, no native twin exists); stamp `query.WithClientID` where a caller's context carries the device key; expose `ForUser`/`ForActor` through `EventService` for recommendation reads; (3) retention: teach `JournalSweeper.TrimJournalBefore` on the `commands`/`queries` collections in the cqrs README (the `System.Trim*LogBefore` accessors of the plan were deferred upstream) and reword the "known limit" sentence of the unreleased `cqrs` CHANGELOG entry. Cross-repo leg, owned by cqrs-htmx: a real-engine test that an aged `signals` row is swept (the pin on `feat/client-tracking-setup` checks the `received_at` stamp on an in-memory engine only). Also on that side: `TrackerScriptTag(path)` cannot emit `data-track-url`, so a moved `TrackingPath` needs the attribute by hand (filed in the cqrs-htmx TODO list). Acceptance: `cd cqrs && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` green, `./scripts/check-pin-drift.sh` green, an integration test reads one user's queries through the re-pinned tags.~~ **CLOSED 2026-12-03 (shipped as cqrs v0.11.0; closed 2026-12-04):** legs (1) to (3) DONE — re-pin onto `query/v4` v4.11.0, `system/v4` v4.20.0, `metaengine/v4` v4.27.0, `metaengine/sqliteengine/v4` v4.10.0 with the integration pins moved in the same step; one writer (`mergeDomain` feeds `system.DomainConfig.QueryAudit`, `system.New` installs the native `query.AuditMiddleware`, the local correlation guard stays first); `EventService.QueriesForUser`/`QueriesForActor`; `TrimQueryLogBefore`/`TrimCommandLogBefore` + the README retention recipe; acceptance met (`audit_test.go` 8 tests, `queries_test.go` 6, `ExampleNewEventService_queryAudit`, integration `audit_query_log_test.go`). NOT DONE here by design: `query.WithClientID` stamping has no site in this module (no caller context carries a device key through `cqrs`; zero `WithClientID` hits) — it is a cqrs-htmx transport concern; the cross-repo legs (the real-engine sweep test, `TrackerScriptTag`) stay in the cqrs-htmx TODO list.
- [x] ~~**SUPERB v11 repair backlog (routed 2026-11-03, owner-picked workstream; sources: the three `docs/status/2026-11-03_*` reports §f)**~~ **CLOSED 2026-11-06 (v13 R1a/b/c/d/e complete):** the invalid rg command fixed (errata block) and ALL 12 per-lib verify-blocks EXECUTED as written — ten GREEN as-written, two new errata (go-atomic-write tag drift v0.6.0→v0.6.2, no consumer impact; go-filewatcher pattern over-match — the claim is proven by the go.mod-absence line instead); go-retry MVS proof GREEN (`go mod why -m` chain via cqrs-lite middleware; v0.9.0/v0.8.0 indirect); `scripts/example-smoke.sh` GREEN on ALL EIGHT legs incl. preset (every graceful shutdown clean); ServerTiming real bench baseline recorded in the AGENTS perf section (14.7-16.6µs/op, 6165 B/op, 71 allocs — quiet-run pinned 4 cores, `-benchtime 1s -count 6`, load ~14; retires the 47-56µs load-contaminated 2026-11-03 bound; the `total` assertion was already pinned by the default-stack + knob tests in `middleware_test.go`); mobile-width screenshot of `docs/review/libs/index.html` committed at `docs/review/libs/index-mobile-390x844.png` (390×844, render-verified non-blank); dprint fmt+check green repo-wide over the new md/html (8 drifted session files re-formatted with it); the hub.go:80 doc-const note landed in realtime (`WithBufferSize` now states go-sse v0.6.2's 64 is unexported-upstream prose, swap for `DefaultSubscriberBuffer` when exported).
- [x] ~~**AGENTS deps-table version-drift guard**~~ **CLOSED 2026-11-06 (v13 R2):** script (530d71a) was already pre-tag-wired; the v13 train added the `agents-deps` CI job (actionlint green, mirrors go-directives) + the FIFTH fatal pre-commit guard — all three FAST+OFFLINE venues covered per the M14 matrix.
- [x] ~~**error-family adoption batch (audit `docs/review/libs/go-error-family.md` F2/F3)**~~ **CLOSED 2026-11-06 (v13 R3/R4a/R5a close-out):** every half landed — `RegisterClassifications()` README recipe + example call (`example/main.go:31`, once/idempotent) + security BodyLimit doc cross-link (`security/bodylimit.go:14`) + `WrapOnce`/`hook_index` context in runHooks (`service.go`; the hook's own classification survives) + `hookclassification_test.go` pinning via errorfamilytest (root's first) + the systemd test asserting via errorfamilytest; root/systemd/security lint 0, suites green.
- [x] ~~**Server-Timing follow-ups (audit `docs/review/libs/server_timing.md`)**~~ **CLOSED 2026-11-06 (v13 R4a; remainder re-owned):** the handler-phase recipe landed in the root module README (scratch-compiled — the package is `servertiming`) and dependabot coverage is verified for the server_timing direct require (root `/` gomod entry); the two leftover halves keep owners elsewhere — ST composition E2E rides the v13 P8 integration re-pin (R4b), the old-vs-new bench pair rides R1c's AGENTS perf write (data in hand: 14.7-16.6 µs/op, quiet-run pinned).
- [x] ~~**httpx shortlist (audit `docs/review/libs/httputil.md` F2/F3/F5)**~~ **CLOSED 2026-11-06 (v13 R5a):** the audit item is done — verdicts recorded below; the wiring legs are demand-gated by intent and live on the battery W3-W5 row: (1) CORS: **ADOPT as a W3-httpx battery row** — the gap is real (security OriginCheck is CSRF origin validation, NOT resource-sharing CORS; a browser-API consumer must today leave the framework); the wheel is `httputil.CORS(cfg)` (preflight, credentialed wildcards, LNA) — wiring lands in httpx/security-profile, never the default stack. (2) Trusted-proxy keying: **ADOPT on first proxy-deployed consumer** — one-line wiring (`KeyExtractorFromTrustedClientIP(cidrs)` + `TrustedProxySet` replaces `KeyExtractorFromRemoteAddr` in the rate-limit config); the demand signal is a consumer behind a load balancer. (3) Compression/Decompression: **DECLINE for now** — zero demand signal; joins only with a consumer, and the SSE interplay (streaming + Flush) gets designed THEN, not speculatively. (4) `LoggingFromContext`: **N/A in the root module, RECIPE-ONLY** — the completion-line recipe already ships in otel README/doc.go; the appkit Logging middleware is the integration point, the helper is consumer-side (zero runtime wiring is the correct posture). (5) MaxBodySize + Nonce consolidation: **WHEN-W3-httpx notes stand** (recorded F5, deliberate divergences).

- [x] ~~**Test-helper dedup into testkit**~~ **CLOSED 2026-11-08 (rode the cqrs v0.9.0/realtime v0.2.0/systemd v0.2.0 wave):** both halves executed — the 2026-11-02 in-tree half plus the satellite+integration migrations (flightrecorder's `httpGetURL` → `testkit.HTTPGetURL`; integration's `freeAddr` + issued-registry → `testkit.FreeAddr` (~30 sites) and `e2eGet` → `testkit.HTTPGetURL` (~12 sites)), all shipped through published tags. Standing dispositions: in-package `appkit` test files keep their local helpers permanently (import cycle — appkit.test → testkit → appkit); **realtime keeps its local 15-line helper BY DECISION** (importing core testkit would balloon realtime's 4-dep graph to ~25 indirect deps for a trivial dedup — owner-noted deviation, 2026-11-08).
- [x] ~~**cqrs engine-lesson documentation pair (parked from the 2026-11-08 folded-contract wave; both proven by instrumented probes + goroutine dumps)**~~ **CLOSED 2026-11-13 (SUPERB v16 M7):** (1) SHIPPED — the `StartProjections(ctx)` run-ctx warning landed in the cqrs README API table ("pass a long-lived context — a helper-scoped `defer cancel()` silently kills every worker at scope exit; goroutine-dump-proven 2026-11-08"); (2) the watermill ask SHARPENED AT SOURCE before drafting: `GoChannel.Publish` is NOT unconditionally synchronous — the blocking is `BlockPublishUntilSubscriberAck` (which go-cqrs-lite defaults TRUE and cqrs-lint E014 enforces), plus `sendMessage` fans out via goroutine so the raw non-blocking claim holds without the option; the real defect is the `pubsub.go:86` doc comment contradicting the option's semantics — draft staged at `docs/feedback/outgoing/2026-11-13_upstream-ask-watermill-gochannel-publish-doc.md` (EXTERNAL repo, filing user-gated, premise verified against watermill v1.5.3 source); the in-repo caveat lives in the cqrs README + the design note §4 erratum.
- [x] ~~**pkg.go.dev: flightrecorder module page STILL never indexed**~~ **RESOLVED 2026-11-07 — no action was needed:** the v0.2.0 page RENDERS (fetched 2026-11-07: Published Oct 6 2026, license-UNKNOWN banner, godoc hidden by the proprietary-license choice as on every go-appkit page; consumers unaffected, proxy serves all versions). The 2026-10-18 404s were crawler lag, not a rejection — the owner-gated re-tag ritual is retired unused. As of 2026-11-07 every released module page renders.
- [~] **go.work re-add class, leaks #1-7 — ACCEPT-CADENCE NOTE WRITTEN 2026-11-02 (M22 evidence pass):** leak #8's source (BuildFlow's own `go-work-sync`) is FIXED — upstream landed + verified 2026-10-18 (#46 CLOSED COMPLETED, `go_mod_ignore_dirs` honored; the refreshed binary ef32fa0 verified empirically). EVIDENCE: zero gopls-class go.work mutations in the three weeks since 2026-10-12 (the only two post-10-12 commits touching go.work are legitimate same-day train content — `24a0736` deliberate charter cleanup, `503a290` the daemon riding the 1.27.1→1.27.2 floor bump's go-directive line, no membership change); charter guard green throughout; journalctl path dead (memo evidence 1: 0 go.work mentions across 28.5k lines). Memo decision #4 stands: the inotify hunt fires ONLY IF leaks recur — none have. `check-workspace-charter.sh --fix` + CI remain the standing net. The mutator stays unnamed BY DECISION (hunt unconditionally justified), not by omission.
- [ ] **Root-cause the auto-commit daemon — LOCATION FOUND 2026-10-07 (dossier: `docs/status/2026-10-07_11-00_pma-daemon-root-cause-and-dossier.md`):** pma = `projects-management-automation.service` (system unit, `journalctl -t pma`, config `/etc/projects-management-automation/service.yaml`, Lars's own repo). Source-verified: pma is ONLY watcher/stager/committer (never mutates files; the go.work re-adds come from a different tool — editor/gopls-class, author still unknown); it DISABLES ALL GIT HOOKS by design (`core.hooksPath=/var/empty`), so the `.githooks/` guards cover human/agent commits only — daemon drift stays covered by the CI-side guards, which is where every leak was caught. REMAINING (owner): the four dossier §6 decisions carry recommendations in `docs/planning/2026-10-13_pma-owner-decision-memo.md` (hook bypass KEPT, cooldown for train repos, respect/skip staged messages, accept the go.work-mutator cadence). The 2026-11-01 integration go.mod ride-along (daemon committed dependabot's bump; the pin fixture caught the drift on the next CI run) is the class working as designed.
- [~] **SUPERB v12 preset spine (routed 2026-11-06 from the cross-app integration audit — the 1%→51% lever; plan: `docs/planning/2026-11-06_01-00-SUPERB-v12-app-composition-preset-plan.html`, evidence: `docs/review/apps/2026-11-06_integration-burden-audit.md`; §Errata 2026-11-06 01:25 + addendum 01:33 correct the quoted numbers):** (a) DONE 2026-11-06 — `appkit/config` shipped as config v0.1.0 (tag PUSHED — origin ls-remote verified 2026-11-06 06:59; lint 0 via the `tagalign align:false` deviation, module-details §config); (b) new `appkit/preset` module — one-call env-driven service composing ONLY shipped batteries (core + systemd.Install + health dashboard + errorpages + metrics/version + `RegisterClassifications`; optional otel/security-profile/realtime legs behind env switches, explicit code wins over env); constraint: satellite module, core stays thin, no invented capability; acceptance: example app main.go <40 LOC full production posture, integration E2E through published tags after v0.1.0. IN-TREE EXECUTED 2026-11-06: spine + all four legs + conflict/env/metrics tests landed, example main.go = 35 LOC (acceptance met); the earlier "suite GREEN (17.2s)" claim was ONE lucky pass over a real intermittent 5s `listener_close` shutdown hang — ROOT-CAUSED 08:35 as TEST HYGIENE (old probes closed response bodies without draining → RST-teardown conns sit server-side ACTIVE and block `server.Shutdown` past the 5s stop-timeout under load), FIXED by the drain-then-close test refactor (v13 plan §Errata), NOT a product bug; post-fix tree 25/25 clean under quiet AND loaded conditions; REMAINING: NONE of the spine asks — P8 integration E2E through PUBLISHED tags DONE 2026-11-06 (`2de5875`, integration/preset_e2e_test.go + documentedPins bump) and the P9 v0.1.0 release train SHIPPED (preset v0.1.0 = `21c1a78`, AGENTS/FEATURES/ci.yml synced); the row's six-month adoption re-sweep is the standing tail (`docs/planning/2026-11-06_07-10_SUPERB-v13-ship-the-spine-refresh-plan.md`). Success metric (six-month re-sweep): direct go-appkit adopters (fixed counter 2026-11-06 late: **any 9/41, direct 7/41** — the dual columns matter, the headline claim is true in the any column and false in the direct column since go-sse direct is 3/41) beat cqrs-htmx setup's 10 — presets get adopted, parts catalogs don't.
- [~] **Scaffold decision + template (SUPERB v12 tier 2; audit §2 bottom rows: 37/39 flake.nix, 20 buildflow, 16 Dockerfile, 6 systemd units — the new-app copy-paste class) — DECIDED 2026-11-07 (verdict: `docs/planning/2026-11-07_appkit-scaffold-verdict.md`):** TEMPLATE REPO (`go-service-template`, the go-website-template pattern — verified production-grade exemplar: cmd/<name> + internal layers + templ/HTMX/Tailwind + flake/distroless-Docker coexistence with a written why-table + AGENTS/CHANGELOG skeletons); `cmd/appkit-new` generator DECLINED with re-entry triggers (template drift bites twice between refreshes AND go-wizard-sdk ships its template engine); drift control = version stamp + refresh ritual on every preset/core-touching train; full template spec in the verdict doc. EXECUTED 2026-11-21 (SUPERB v17 T2/T3): `github.com/LarsArtmann/go-service-template` CREATED (public) and FILLED per the verdict spec (cmdguard v5 serve CLI + preset v0.1.1 spine + httpx route + templ page + build-tag-gated cqrs stub + flake via go-nix-helpers go-standard + BuildFlow/CI/systemd/distroless-Docker + version stamp); the dogfood probe PASSED same day (build, boot, `/healthz`+`/api/status`+templ `/`+pretty 404, SIGTERM five-phase drain, exit clean; friction recorded in the template CHANGELOG — the templ ≥0.3.1100 pairing (cmdguard v5.1.0 floor) forces the migrated stack: templ-components v1.27.2 + go-health-dashboard v0.13.3, all committed aligned). T23's stamp-bump ritual row lives in AGENTS.md Adoption & Drift Rituals. TEMPLATE TAIL (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 25): `views.Mount` in the template still returns an error it never produces (unchanged since the template's creation on 2026-11-21); drop the error from the signature, update the template's own callers and tests, and bump the template's stamp.
- [ ] **SUPERB v17 default-onramp package (routed 2026-11-21 from the 28-review adoption corpus — plan: `docs/planning/2026-11-21_01_56-SUPERB-v17-the-default-onramp-plan.html`, evidence: `docs/review/apps/2026-11-17_go-appkit-adoption-review.html`):** the goal-level question ("why isn't appkit THE default") answered with a 24-task Pareto plan. NEW legs: (a) **the-default policy ruling** (OWNER): "every NEW fleet service starts on appkit preset" encoded into stack-selection + fleet AGENTS + README claim — the seven decliners' shared trigger becomes executable; (b) **listener-injection/unix-socket seam** (demand FIRED: go-compliance AND nsfw-classifier name the same missing seam — "appkit core binds TCP only" / "grep WithListener: zero hits"; design note → core train); (c) **logging seam** (pluggable slog-native handler option — `Logger` already IS an `slog.Handler`; + owner memo: fleet log lane, charmbracelet/log v1 vs charm.land/log/v2 — dnsblockd blocker, go-compliance/testing friction); (d) **leaf-decoupling spike** (systemd adoptable without core hooks; nextd "unit of adoption is the service" + audiblesync wedge); (e) **adoption surfaces pack** (start-here preset-first page + named recipes; one-line-wins "replace your hand-rolled X" section; verify-recipes block; capability map with since/dep-surface columns); (f) **module inventory artifact** (machine-checkable module→newest-tag index — webphone's "inventory drifts in days" + dnsblockd's tag-computation trap); (g) **drift-tax ritual** (lockstep tags + [Unreleased] loudness in the release ritual). EXISTING legs sequenced by the same plan: scaffold execution (row above), battery-swap instances (dnsblockd/ChastityAPI/PapDashboard/pbx-lens), security/ tag train (unblocks PapDashboard's ~400-line swap), ROADMAP/limits stance rows for the four nsfw blockers, describe/MCP agent page. EXECUTION 2026-11-21 (same session): leg (b) SHIPPED as core v0.13.0 `ServiceConfig.Listener` (design note + tests + integration unix-socket E2E); leg (c) seam SHIPPED as core v0.13.0 `ServiceConfig.LogHandler` with the fleet-lane memo (`docs/planning/2026-11-21_fleet-log-lane-owner-memo.md` — option 3 recommended, ruling PENDING owner); leg (d) spike verdict at `docs/planning/2026-11-21_leaf-decoupling-spike.md` (option A: local Hook alias, routed P2 row below); leg (e) shipped in the README (start-here + one-line-wins + verify-recipes + fleet-default claim) + `docs/CAPABILITIES.md`; leg (f) shipped as `scripts/module-inventory.sh` + `docs/MODULE_INVENTORY.md` + the pre-tag `check-module-inventory` guard; leg (g) shipped as Release Ritual step 7; leg (a) ENCODED 2026-11-21 (owner directive): stack-selection SKILL.md greenfield default + STACK-template row + the global crush-config AGENTS policy line + the appkit README claim; the-default ruling IS the owner's 2026-11-21 directive ("make go-appkit THE default"); scaffold + dogfood executed (row above); ROADMAP divergence stances landed for the four nsfw blockers; T19 baseline re-run (42 apps, direct 7/42, `docs/review/apps/adoption-baseline.txt`); T24 DONE both halves (README related-projects names cmdguard; the fleet-default paragraph landed in the cqrs-htmx, go-cqrs-lite, and stack-selection skills). Success metric: the preset row's six-month re-sweep (direct 7/41 baseline at routing; re-baselined 7/42 on 2026-11-21).
- [ ] **SUPERB v17 plan: per-task verdicts on the plan's task table (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 18):** the plan page `docs/planning/2026-11-21_01_56-SUPERB-v17-the-default-onramp-plan.html` still shows every task as open (it carries no verdict marker), so a reader cannot tell which of its tasks shipped; annotate the task table in place, one strike and a one-line verdict with its evidence per task, taking the evidence from the execution record (the 08-54 report and the reports after it). Done when every task row of the plan carries a verdict and the three documentation gates that run before a tag stay green.
- [ ] **systemd leaf decoupling (T8 spike verdict: option A — routed 2026-11-21, rides the next systemd train):** local `Hook` type alias (`type Hook = func(context.Context) error`), go-appkit require → TEST-ONLY (hooks_test.go keeps the real Service compositions); production code touches appkit only through the alias today (3 refs in hooks.go) and aliases unify, so consumers' dep graph drops the root module with ZERO API break. Acceptance: `go mod why -m github.com/larsartmann/go-appkit` reports test-only; suite `-race` green; go.mod diff = the require annotation flip. Demand: nextd ("unit of adoption is the service") + audiblesync — the wedge the two decliners named. Spike: `docs/planning/2026-11-21_leaf-decoupling-spike.md`.
- [ ] **Fleet log lane — OWNER GATE (memo: `docs/planning/2026-11-21_fleet-log-lane-owner-memo.md`; SUPERB v17 T7.2 half-gate):** the seam SHIPPED (`ServiceConfig.LogHandler`, core v0.13.0) so option 3 (flex) is already executable; the ruling is the DEFAULT lane: stay charmbracelet/log v1 (recommended) vs adopt charm.land/log/v2. Re-open trigger recorded in the memo: a census majority picking the v2 lane flips the default (a major-window decision). dnsblockd's blocker is DISSOLVED by the seam regardless.
- [ ] **Consumer heads-up for the v0.13.0 seams (drift-tax ritual step 7a, first exercise):** when the accumulating train TAGS, post the lockstep notice to cqrs-htmx (#43 thread) + PapDashboard (#6 thread): core v0.13.0 carries `Listener`/`LogHandler` (additions-only) and security v0.3.0 is the fresh pin for their ~400-line swap. EXTENDED 2026-12-07 (routed from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 24): the 2026-12-07 thirteen-tag wave joins the notice, one post per consumer thread, each through the verify-before-filing gate: core v0.14.0 (the route registry: `Service.Handle` and `Service.Routes`), httpx v0.3.0, preset v0.1.2, the security and telemetry sweep patches, and health v0.4.0; the health line is the one consumers on health v0.3.2 or older need: their service can crash at boot on the plain probe mount once the module graph raises go-health to v0.9 or later (the trap the 17-32 report named for PapDashboard-class adopters), and health v0.4.0 fixes it.
- [x] ~~**Compose `Service` on `httputil.Server`**~~ **CLOSED 2026-11-07 (C1 executed as the SUPERB v14 first capability train):** the swap SHIPPED exactly per the spike plan-of-record — appkit binds + classifies `listen_failed` synchronously, constructs `httputil.NewServerListener` BEFORE the hooks (pure construction; upstream rejections surface as `server.config_invalid` Rejections before any lifecycle state), delegates only serve/shutdown ownership; FRESH `httputil.Server` per `Start` (single-serve ownership honored, `server.listener_consumed` unreachable in framework flow), the six `shutdown phase complete` lines + `server.shutdown_failed` re-wrap stay appkit-side (byte-identical, `shutdownlog_test.go` green), `Addr()`/`Running()` remain appkit's mutex-guarded `s.ln` view, `ServerConfig.ShutdownTimeout` = the SAME config field (no double-apply; deadline-less `Close()` now inherits that bound — recorded). ZERO public API changes; gain: restart-after-full-shutdown now serves again (pinned in `delegatedserver_test.go` with construction-rejection + config-mapping pins), the G1 Core TLS `StartTLS` seam is sketched in spike §6. Verified: full root suite `-race` green, golangci-lint 0, AGENTS/module-details/spike-doc truth-synced. Rides the next core tag.
- [~] **Define v1.0.0 exit criteria for core** — draft: `docs/planning/core-v1-exit-criteria.md` (7 hard criteria incl. the mechanical API-break check, 3 soft signals, explicit non-goals). **6/7 met as of 2026-11-08: criterion 1 MET** (two consecutive additions-EMPTY core tags — v0.10.0→v0.11.0 and v0.11.0→v0.12.0, both `go doc -all` zero-diff; future core tags must stay additions-empty to keep it); criterion 5 is the sole remaining blocker (setup/v4.18.1 pins core v0.13.0 since 2026-11-24 — every core delta since v0.10.0 is additions-only; PapDashboard still v0.4.0, their refresh is their call, guard watches; no observed joint release cycle). Fold in the documented-wiring-test lesson + the deeper OTEL backlog from `docs/status/archived/2026-08-18_12-45_otel-module-and-telemetry-hooks.md` §f when it graduates.
- [~] **SUPERB v12 micro-backlog (routed 2026-11-06 from the unified execution plan: `docs/planning/2026-11-06_01-48_SUPERB-v12-unified-execution-plan.md` §2) — COUNTER DONE 2026-11-06 (v13 G-CNT), then CORRECTED same day late:** `scripts/count-adopters.sh` shipped (dual any/direct columns; baseline committed at `docs/review/apps/adoption-baseline.txt` with the population-reconciliation note — the audit's 39-app snapshot predates meta tag drift; local-only instrument by nature, the wiring IS the baseline + re-run). LATE-SESSION CORRECTIONS (2026-11-06 ~14:3x): TWO counter bugs found + fixed + re-baselined — (1) case-sensitive dir resolution silently dropped 15 meta-name↔dirname mismatches (population 31→41, two adopters were invisible: PapDashboard, RR-golang); (2) the indirect check was per-go.mod not per-line, so PapDashboard's indirect `security` sibling poisoned its DIRECT core verdict (direct 6→7); TRUE numbers **any 9/41, direct 7/41**, baseline rewritten. CLOSED same session: process lesson "asserted-vs-computed counts" + pipe-trap reflex addendum → crush-config `references/lessons.md` (commit `20587f0`, local); dprint html coverage DECIDED = documented exclusion (`dprint.json` `**/*.html`, rationale in AGENTS.md linting ¶ — the 15 tracked html files are point-in-time rendered reports); single-membership archetype matrix DONE (41-app table, per-archetype gate-target input: daemons 25 apps / cli-daemon 11 / cli 5, appkit adoption 6+3+0 respectively — the frontier is daemons; CV ambiguity note: meta carries /CV AND /cv, byte-identical worktrees, counted once); TODO preset-row any/direct dual-number citation fix DONE (row 45). REMAINING: plan-revision convention ruling (owner). Ranking context: the v13 plan's comprehensive table holds ALL open work Pareto-ranked.
- [~] **Audit loose ends from the 01-25 cross-app audit (demand-gated research, minted at archive 2026-11-06):** three of four legs CLOSED 2026-11-06 late — (1) browser-render probe DONE: chromium headless scrollWidth probe (the honest overflow check per the 13-13 §e lesson) over ALL 15 tracked html artifacts: 12/15 overflow a 500px viewport (mobile), 3 clean (2026-10-11 sibling audit, 2026-10-25 brutal-self-review, 2026-09-15 otel status) — class observation, not 12 defects: the report corpus is desktop-designed by construction; a responsive-baseline ask for FUTURE reports belongs to the html-report-kit skill lane, point-in-time artifacts stay untouched; (2) config depth-audit DONE: verdict + class-claim correction recorded as Errata 2 in the audit doc (28 apps at any config path, 27 distinct, CV double-counted; top-5 all koanf/viper-backed — F1 deletes 15-30% per package, not the packages); (3) meta-side adoption tag DONE: `appkit` tag on all 9 adopters, one-liner = `meta tags --list` / `meta ls --tags appkit`; FOUND along the way: meta's tag filter matches null-tagged projects (`ls --tags zzznotarealtag` returns monitor365-ui-sdk) — FILED upstream: project-meta [#4](https://github.com/LarsArtmann/project-meta/issues/4) (repro + version in the issue). REMAINING: the planning-docs "rev N (expanded)" convention ruling (owner ask from the 01-33 report g3).
- [x] ~~**cqrs-lint tooling debts (from the 2026-11-06 12-49 release-train report)**~~ **CLOSED 2026-11-06:** CI PINNED at upstream stable tag v4.21.0 (verified green on the cqrs tree before the pin: `GOWORK=off go run …/cmd/cqrs-lint/v4@v4.21.0 .` exit 0; the bump ritual documented at the job); the F032 framework-wrapper memo drafted at `docs/feedback/outgoing/2026-11-06_cqrs-lint-f032-framework-wrapper-exemption.md` (local position + the reason-bearing inline suppression as the official pattern + the wrapper-marker ask; filing is the owner's maintainer act).

- [x] ~~**Guard/tooling improvements (from the 2026-11-06 11-47 issue54 session)**~~ **CLOSED 2026-11-06 late (all eleven asks shipped + wired):** claims parser STRICT with named offenders + the release-window rule (local-tag-not-on-origin = loud NOTE, not drift) in `check-pin-drift.sh`; gosum-canonical DEFERS family pins on local-only tags (probe-proven with a throwaway tag); `check-tagged-changelogs.sh` (tag's own tree must carry `## [version] - <tagdate>`; caught config/v0.1.0 as the known RE-CUT REVERTED artifact; wired into pre-tag-checks); `check-features-claims.sh` (Shipped-through == newest tag; born-green + drift-probe proven); `check-module-licenses.sh` (13 released modules + the integration exemption now STATED in integration/doc.go — the guard asserted the note into existence); `scripts/tag-module.sh` (the release dance: dirty-tree refusal, exactly-once annotated tags, pre-tag gate, push; --tidy-integration encodes the insteadOf trick); the response-body rule as a repo AST walker (`scripts/check_response_drain.go` + wrapper wired into all three venues; 44 sites drained, 10 SSE carve-outs suppressed with reasons; realtime suite hang during the first codemod pass is exactly why the SSE carve-out is explicit); the nightly `-count=5` integration leg (`.github/workflows/flake.yml`, cron + manual dispatch); the verification batch as `scripts/verify-consumer.sh` (scratch module + exact version + compile-level usage snippet; born-green on health@v0.3.1 with a NewProbe probe); ci-preflight designed-red annotation (own row below).- [x] ~~**integration JSON-v1 boundary warnings (from the 2026-11-02 21-35 verification)**~~ **CLOSED 2026-11-06 (STALE verdict):** both flagged files (`cqrs_lifecycle_test.go`, `health_durations_test.go`) already import `encoding/json/v2` and use v2 APIs (`MarshalWrite`, `Unmarshal`) — verified against the v2 godoc surface; `go vet` clean; there is nothing to migrate and no runtime rationale to record. The advisory predated the v2 migration.

- [x] ~~**Floor-train go 1.27.2 → 1.27.3 (govulncheck 2026-11-06, all 13 modules: ONE stdlib finding GO-2026-6809 `crypto/x509`, fixed in go1.27.3; ZERO dependency findings)**~~ **CLOSED 2026-11-07 (standalone floor train, landed on master):** all 14 go.mods + go.work at `go 1.27.3`; the 13 satellite .golangci.yml pins at 1.27.3 (root config stays major.minor `1.27`); integration `documentedGoDirective` fixture + workspace-guard instruction string + `config/example` comments + every living-doc `GOTOOLCHAIN` prefix + the two functional script pins (example-smoke, charter-guard default) bumped; AGENTS floor prose rewritten incl. the now-true machine default (go1.27.2 + `GOTOOLCHAIN=auto` — retires the stale go1.26.7+local note and RESOLVES Open question 1). VERIFIED: check-go-directives 14/14 green; full offline guard suite green (check-status-index caught a PRE-EXISTING drift — the 01:34 session's status report was unindexed; indexed); fleet sweep build+vet+test ALL 14 modules GREEN (154s); root + integration `-race` green; lint 0 on config/preset/systemd spot-checks; govulncheck CLEAN on root/integration/preset/systemd — GO-2026-6809 cleared; config carries ONE informational UN-CALLED module-level finding (GO-2026-5024, windows-only x/sys v0.1.0 via go-faster/yaml→segmentio/asm, fixed v0.44.0 — NOT called, defer the indirect bump to config's next train). Member go.mods carry the floor per the ritual: every future tag ships 1.27.3.

- [~] **docs-health corpus waves 3-4 (the standing archive plan, docs/planning/2026-11-06_09-37_SUPERB-docs-gates-green-and-corpus-archive.md):** WAVES DONE 2026-11-06 (`docs/planning/archived/2026-11-06_22-05_SUPERB-corpus-wave3-and-gate-ratchet.md` — corpus ZERO unarchived, 118 archived, battery 5/5); ~~ **CLOSED 2026-11-13 (SUPERB v16 M9/M16):** the upstream docs-gates notes DRAFTED at `docs/feedback/outgoing/2026-11-13_upstream-notes-docs-gates.md` (routed≠resolved + strict-list grammar + DF-decay ask; filing user-gated); the `annotate_max` leg is MOOT — `.docs-gates.json` already pins `annotate_max: 0` (strictest), battery green. Formatting defect repaired: this row and the integration-hygiene row below were GLUED (missing newline).
- [x] ~~**integration test-file hygiene (from the 16-13 close-out)**~~ **CLOSED 2026-11-06:** the JSON-v1 half is the stale-verdict row above; the `security_realtime_test.go` header is already DETACHED (blank line before `package integration_test` — a floating file-context comment, not a second package doc; vet/lint clean) — decision: keep as-is.
- [x] ~~**scripts/check-touched-modules.sh (16-13 improvement #1 made mechanical)**~~ **CLOSED 2026-11-06:** shipped and wired FATAL into pre-commit (build+vet for Go-bearing staged modules, doc-only sets skip; `--tests` for the full loop, `--all` for named runs; ran live on its own commit).
- [x] ~~**ci.yml ci-preflight expected-red visibility (16-13 item 30)**~~ **CLOSED 2026-11-06:** the job carries `name: ci-preflight (designed red until the SSH secret is restored)` + a `::warning title=Designed red (ci-preflight)` annotation alongside the error (actionlint green); retires with the secret restore.
- [x] ~~**Split the huge composition-gap watchlist row (16-13 item 26)**~~ **CLOSED 2026-11-06:** the row is now the compact pinned-compositions table below (all seven CLOSED, nothing remains — the table is the historical index, new gaps enter via the batteries-demand ledger).
- [x] ~~**errorpages godoc follow-up (16-13 item 10)**~~ **CLOSED 2026-11-06 (in-tree; publishes with the next errorpages tag):** `errorpages.Mount`'s doc now states the plain-405 claim holds ONLY while no catch-all is registered — with one, mismatches become pretty 404s (pinned by integration/security_errorpages_test.go).- [x] ~~**docs/research HTML deep-dive trio (from the 2026-11-02 07-14 sweep)**~~ **CLOSED 2026-11-06: KEEP-AS-REFERENCE ruling** — the three oldest reports (2026-08-15 ecosystem, 2026-09-04 go-cqrs-lite, 2026-09-16 ecosystem) stay canonical (indexed in docs/research/README.md; the cqrs EventConfig row cites the 09-04 finding 5), point-in-time artifacts are not moved. Defects fixed in place: the 09-04 placeholder `<title>` → real title; the 08-15 MISSING `<title>` → real title.
- [ ] **D014 wire-format ruling — OWNER GATE (question g1, dedup-to-zero §f#8; batched with seven other rulings in `docs/planning/2026-11-13_16-20_owner-decision-batch.md` D1):** `FoldedEvent.occurredAt` shipped in cqrs v0.9.0 without a json tag, so JSON encoding uses the Go field name (`occurredAt`). Tag it (`json:"occurredAt"` — a no-op for that spelling but locks the contract deliberately) or suppress D014 with a recorded reason? Consumers may already rely on either; decide before the next cqrs train.
- [ ] **art-dupl cadence + stale-entry policy — OWNER GATE (question g2, dedup-to-zero §f#6/#16; batched as D2 in `docs/planning/2026-11-13_16-20_owner-decision-batch.md`):** should `check-art-dupl.sh` move from new-groups-only to exact-count/stale-entry-failing semantics (go-etag precedent — catches accepted groups silently disappearing or rotting; costs re-baseline friction on every refactor)? Plus: put a cadence on the periodic deep audit (`art-dupl . --type-aware -t 1 --test-threshold 1 --rich-text`). The mode-note (user-mode 14 vs gate-mode 8) + binary-pin verification steps already landed in the gate header 2026-11-13.
- [x] ~~**cqrs test-debt batch (routed 2026-11-13 from the dedup-to-zero §f; the scanner.Err check at sse_test.go:174, 5 redundant test-site type args, and staleness report item 42 closed earlier the same day)**~~ **CLOSED 2026-11-13 (SUPERB v16 M5):** (a) the general helpers (`appendTestEvent`/`waitFor`/`testEventSeq`) consolidated into `testhelpers_test.go` — suite `-race` green, lint 0; (b) `startNoOpProjection` stays staleness-scoped BY DECISION (the readiness/metrics sites assert phase transitions an all-in-one helper would hide; recorded in the cqrs CHANGELOG); (c) the root-CHANGELOG split brain RESOLVED — the `cqrs` deployment bullet moved to the cqrs module CHANGELOG [Unreleased] per the module-CHANGELOGs-only convention, root [Unreleased] now states the rule; (d) the 2 gopls `infertypeargs` infos on the production passthroughs remain a DELIBERATE KEEP (explicit instantiation self-documents the typed wrapper; the dropped form trips golangci v2.15 wrapcheck).
- [~] **Machine ops (from the 2026-11-02 12-25 release-train report) — quiet-run gates SHIPPED 2026-11-07:** the /tmp-space gate (`--tmp-min-mb`, default 2048 MB) + GOCACHE/GOMODCACHE writability probes landed in `scripts/quiet-run.sh` (gate order: resources → load → pin → run; all exit-2 paths test-proven incl. evidence logging; improvement e-1 made mechanical); `~/.cache/go-mod` probe-verified writable by the user (2026-11-07 — the a15 root-owned class is fixed machine-side). REMAINING: /tmp `go-build*` cleanup policy (mixed ownership incl. live BuildFlow scratch; a nightly sweeper needs the TMPDIR guard); plus the BuildFlow-binary rebuild (74a9212 → 2d6bbee, full-run results lag current code), the cache-DB VACUUM + legacy state-DB deletion + storage-layout migration fallback, and the `interrogate` install + unavailable-tool inspection.
- [ ] **Mechanize the session-close ritual — `scripts/check-tip-ci.sh` (docs-health audit 2026-11-21: 4 skipped rituals in 6 days left master CI red unattended 11-15→11-20):** push-state + last push-run verdict + red-job list in one command, wired into the post-commit head-watch or cron; PLUS the README module-table parity guard (compute the released-module list from the go.mods vs the README table — httpx/config/preset sat unlisted for 8 days) wired into all three venues.
- [ ] **Docs-gates hygiene pair (docs-health audit 2026-11-21):** (a) `docs-gates --margins` on a cadence — the proactive near-bar token report; the freshness model flips historical items to DRIFT when truthful doc-improvement lines genericize tokens (2 flipped mid-audit, recovered by harvest + fresh:skip); (b) an annotate.go subcommand (or a docs-gates-repo notes ask) for placing `<!-- fresh:skip -->` markers mechanically — hand-placed once this pass (precedent, but against the no-hand-rolling rule); (c) the archive wave for the five 2026-11-07 status reports (cadence at 15/15 after this audit's report landed).
- [ ] **go-error-family utilization engagement (46/100 audit verdict: registry/Classify/WithContext/errorfamilytest) — demand-gated beyond the SHIPPED halves (errorfamilytest assert helpers engage on the next error-family-touching train):** RegisterClassifications fleet registry + the WrapOnce hook-classification batch landed 2026-11-06; the remaining engagement surface (Classify/WithContext call-site adoption, errorfamilytest in more suites) waits on a consumer/train demand signal — audit verdict at docs/review/libs/go-error-family.md F2/F3.
- [x] ~~**Floor-train gvac prevention — OWNER GATE (docs-health audit 2026-11-21; second bite of the class after gvac v0.1.4):** choose the prevention for go-version-auto-configure downgrading go directives whenever the repo floor exceeds the machine default toolchain (v0.1.4 era + `b04fc20` 2026-11-13): (a) skip gvac on floor-train windows, (b) pin BuildFlow's go toolchain ≥ the repo floor in `.buildflow.yml`, (c) the machine-cron directives watchdog — or accept check-go-directives (pre-commit + CI) as the standing net and document the post-train re-run ritual.~~ **DECIDED 2026-11-21 (owner, asked directly): ACCEPT the guard net — no new machinery (no gvac skip, no toolchain pin, no cron); the post-train re-run ritual is documented in `.buildflow.yml`. SUPERSEDED 2026-11-22: the owner asked for plain `go 1.27` outright — the published floor now lives in the root go.mod (`go 1.27`), and the patched go1.27.4 toolchain rides the GOTOOLCHAIN belts (CVE clearance moved from the directive to the build layer). CORRECTED 2026-11-23 (measured): `go mod tidy` forces 11 go.mods to dependency minimums (1.27.2–1.27.4; published family tags declare patches) and Go forces go.work to the max member directive (1.27.4) — literal uniformity needs the family re-tag wave (not authorized).**
- [ ] **Consumer snippets as repo fixtures (routed 2026-12-06 from `docs/status/archived/2026-11-07_11-00_superb-v14-continued-mandate-c1-httpx-and-three-more-tags.md` §f item 32):** check the fresh-consumer snippets in under `scripts/consumer-snippets/{core,otel,config,httpx}.go` so a `verify-consumer` run is one command per module; 20m. Done when the files exist and the recipe names them.
- [ ] **Library-policy warnings: a verdict per line (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 32):** 17 warnings (charm.land/log/v2 migration, the samber/do companions, the cqrs-htmx companion for the docs module); record each as a ROADMAP row or a declined note. Done when a rerun prints 0 unowned lines.
- [ ] **Two stale local branches: `chore/otel-go-floor` and `chore/otel-go-floor-2` (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 29):** remotes gone, tips `c115b7dd3` and `881c37c09` (2026-11-28) are NOT merged into master, and `git-town-branch.chore/otel-go-floor.parent` is still set; decide keep (merge or re-push) or discard, then remove the config entry. Done when the branches are gone or have a remote again.
- [ ] **`encoding/json/v2` in `config/file.go` and `httpx/bind.go`: hand evaluation (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 33):** the auto-upgrade skipped both files because it could not resolve the target type; evaluate by hand, migrate where the v2 semantics are safe, or record why not. Done when both files are migrated or carry a written reason.
- [ ] **`scripts/new-module.sh`: one command for the module registries (routed 2026-12-06 from `docs/status/archived/2026-11-07_11-00_superb-v14-continued-mandate-c1-httpx-and-three-more-tags.md` §f item 31):** patches every registry a new satellite must appear in (pin-drift, features-claims, gosum-canonical, dependabot, `ci.yml`, `go.work`, LICENSE stub, module inventory); 90m. Done when a throwaway module passes every guard after one run.
- [ ] **cqrs-lint follow-ups, eight legs (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f items 10, 11, 14, 22, 23, 33, 34 and 42):** (a) BuildFlow runs the step from the repo root, so the root `.cqrs-lint.json` mirrors `cqrs/.cqrs-lint.json` by hand; the root-cause fix (per-module invocation or nearest-config discovery) lives in the BuildFlow repo; (b) file the six-heuristic upstream feedback batch, each verified at source first (owner-gated: draft under `docs/feedback/outgoing/`); (c) decide whether `--fail-on-stale-suppressions` becomes the default; (d) ship `scripts/check-cqrs-lint.sh` (both scopes, fails on results, tolerates stale warnings) and add the linter to the guard venue matrix; (e) probe the accepted-findings store the tool offers in `explain` as an alternative to rule disables; (f) add "re-run both scan scopes after every upgrade" to the upgrade checklist in `ci.yml`; (g) plant a canary that fires when the C013/D014 block anchor drifts. Done when each leg is shipped, filed or decided with a line here.
- [ ] **cqrs: evaluate a metaengine-native DLQ and checkpoint store (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f item 17):** the aux SQLite store remains and E023 stays suppressed (see the cqrs CHANGELOG); the evaluation answers whether the engine can own the dead-letter and checkpoint tables. Done when a decision note exists under `docs/planning/` and the E023 directive stays or goes with a reason.
- [ ] **cqrs: replace `inFlightTracker.Drain`'s 2ms poll (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f item 16):** `cqrs/commands.go` polls a 2ms ticker while in-flight commands drain (the F009 directive and the CHANGELOG rationale document the poll as deliberate); replace it with a condition variable or a channel close. Done when the directive is gone, `cqrs/` tests and lint are green, and the CHANGELOG says why.
- [ ] **cqrs: say the in-memory-only `FoldedEvent` contract in the struct godoc (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f item 21):** today the note lives only in the suppression directive's reason text at `cqrs/folded.go:26`; move or repeat it in the struct documentation at `cqrs/folded.go:12`. Done when the godoc carries the contract and `cqrs/` lint stays at 0 issues.
- [ ] **dependabot: consider one shared group for the go-cqrs-lite modules (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f item 31):** `.github/dependabot.yml` groups per module (minor and patch); a cross-module group for the go-cqrs-lite family would damp the V006 drift class; decide and record. Done when the group exists or the consideration is declined with a reason.
- [ ] **erraudit: triage the 48 warnings (routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 31):** most are by design (`errors.Join` in `Shutdown`, public functions returning a bare `error`); the three example mains with `fmt.Errorf ... %w` can take the family constructors; record the verdict per class in the lint config or the code. Done when a second run prints only the accepted classes and the acceptance is written down.
- [ ] **go-structure-linter: file the comment-parsing defect upstream (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f item 12):** the package-naming rule reads a trailing comment on the package clause and flags uppercase rule IDs (re-proven 2026-11-13); the ask is to strip comments before validating. Filing is owner-gated; the draft goes under `docs/feedback/outgoing/`. Done when the draft exists and the owner has filed or declined it.
- [ ] **quiet-run ceiling: decide a time-boxed pinned run (owner question; routed 2026-12-06 from `docs/status/2026-12-04_01-15_foreign-tags-blocked-tag-push-cqrs-v0.11.0-published-release-claims-owed-status-and-next-50.md` §f item 34):** lint and perf verdicts wait on `scripts/quiet-run.sh --wait` for a gate that never opens under this box's load; decide a ceiling (wait at most N minutes, then run pinned anyway) and write it into the script and the perf-baseline rule in `AGENTS.md`. Done when the script has the ceiling and the rule names it.
- [ ] **CI: expected-red annotation for the designed-red jobs on the pull-request view (routed 2026-12-06 from `docs/status/archived/2026-11-21_02-10_docs-health-audit-floor-drift-and-master-ci-red.md` §f item 14):** `ci-preflight` and `structure-linter` read as noise in PR reds; only the master view carries the designed-red note. Done when the PR view names the two jobs as expected (a comment or the job summary) and a contributor can tell a designed red from a real one.
- [ ] **File the watermill sync-publish ask (owner gate; draft ready; routed 2026-12-06 from `docs/status/archived/2026-11-13_19-24_SUPERB-v16-closeout-tip-ci-green-and-honest-gaps.md` §f item 12):** the draft at `docs/feedback/outgoing/2026-11-13_upstream-ask-watermill-gochannel-publish-doc.md` is source-verified and waits for the owner's yes; file it to the go-cqrs-lite repository or decline it. Done when the issue number or the decline is recorded here.
- [ ] **Machine default Go toolchain: bump the per-user nix profile from go1.27.2 to 1.27.4 at the next nix pull (routed 2026-12-06 from `docs/status/archived/2026-11-13_19-24_SUPERB-v16-closeout-tip-ci-green-and-honest-gaps.md` §f item 14):** cosmetic under `GOTOOLCHAIN=auto`, but it removes the 1.27.2 download step for every fresh module; a machine-owned change, no repo file. Done when `go version` outside a module prints 1.27.4.
- [ ] **Session process commitments from the v16 close-out: decide their living home (routed 2026-12-06 from `docs/status/archived/2026-11-13_19-24_SUPERB-v16-closeout-tip-ci-green-and-honest-gaps.md` §f items 31, 33, 34 and 35):** symbol-level tools only for Go code moves (no line-range sed); plan steps carry their verification command inline; a CHANGELOG heading census before any section rename; the `--tests` habit on test-touching commits (the touched-modules guard treats test-only Go changes as doc-only). Record each as an AGENTS rule, a crush-config lesson, or declined. Done when each has a home or a no.
- [ ] **Native query-log plan: two open legs (routed 2026-12-07 from `docs/status/archived/2026-11-26_12-36_SUPERB-native-query-log-honest-status-self-review-and-50-next.md` §f items 29 to 34 and 36 and `docs/status/2026-11-26_23-42_SUPERB-native-query-log-full-status-and-self-review.md` §f items 22 and 32 to 34):** (a) two facts of the fact table in `docs/planning/2026-11-26_11-19_SUPERB-native-query-log-and-client-tracking.md` rest on a second-hand report: fact 21 (six earlier deep-dive reports say nothing about query persistence, the audit middleware or journal retention) and fact 17 (which audit panels `dashboardui` renders and what `setup` wires); search the six reports and the cqrs-htmx files the table names, then correct the two facts in place or mark them verified with the evidence. (b) The closing table of the same plan (section 9.4) lists seven pieces that were deliberately not built, each with the event that should start it (a larger journal, other storage backends, the next audit train in the query library's home repository, the first app that asks); this row owns them until one of those events fires, together with two owner questions that are askable now that retention shipped in system v4.20.0: is query audit default-on for v5, and do audit rows written before the change stay unswept for good or get a one-time SQLite backfill. Done when both facts carry first-hand citations or a dated correction, and each deferred piece is built, re-rowed as its own task when its event fires, or dropped by a recorded owner ruling.
- [ ] **Listener seam, three open test legs (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f items 34, 35 and 36):** (a) `listener_test.go` proves the post-shutdown close by dialing (`listenerClosed`, used at `listener_test.go:105`), which a reused ephemeral port can false-fail under parallel load; assert `net.ErrClosed` from `Accept` on the captured listener instead; (b) a second `Start` with a supplied listener shares the consumed listener without an error where the TCP path fails; return a classified Rejection and pin it with a double-`Start` test; (c) `integration/listener_e2e_test.go` drives the service by hand (`svc.Start` plus `testkit.WaitForRunning`, `integration/listener_e2e_test.go:48`); move it onto `testkit.Serve` and give testkit a helper that serves a pre-bound non-TCP listener with the same leak-checked teardown. Done when the three legs are merged and the root and integration suites are green under `-race`.
- [ ] **A benchmark of the handler seam for the performance baselines (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 37):** the handler seam of `ServiceConfig` (`LogHandler`) shipped in core v0.13.0 without a number; add a benchmark beside the logging bench (`logging_bench_test.go`) that measures the same request through the seam with `slog.TextHandler`, `slog.JSONHandler` and the built-in handler, each writing to `io.Discard`, and note the three numbers under Performance Baselines in the agent notes. Done when the benchmark is measured under `scripts/quiet-run.sh` and the baselines paragraph cites it.
- [ ] **Module inventory: an atomic write and a README pointer (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 41):** `scripts/module-inventory.sh` writes `docs/MODULE_INVENTORY.md` in place (`scripts/module-inventory.sh:27`), so an interrupted run can leave a half-written page; write through `mktemp` in the same directory and rename over the target. And the module overview of `README.md` does not point at the inventory page (only the build-and-verify block names the script); add the pointer. Done when the script writes via a temporary file and `README.md` links `docs/MODULE_INVENTORY.md` from its module overview.
- [ ] **README start-here recipes: a scratch-module compile check (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 44):** the agent notes say doc snippets are code and must compile in a scratch module before shipping, but no script compiles the Start here section (`README.md:114`), and `scripts/verify-consumer.sh` covers consumer snippets only; add a script that extracts the Go blocks of that section into a throwaway module which resolves PUBLISHED tags, builds and vets them, and run it in the gate before every tag. Done when one run is green and a planted broken recipe fails it.
- [ ] **CI: name the held pin when the integration jobs fail (routed 2026-12-07 from `docs/status/archived/2026-11-23_02-45_go-127-floor-reset-and-toolchain-belts.md` §f item 18):** the integration module is built in the test matrix, but when a family pin is held back by a release window (a tag that is local-only or not yet on the proxy) the job dies with `unknown revision` and nothing names the held module; add a final step to the integration jobs of `.github/workflows/ci.yml` that prints the pinned module and version together with the release-ritual step that unblocks it. Done when a simulated held pin produces a failure message that names it.
- [ ] **Toolchain belt, four legs (routed 2026-12-07 from `docs/status/archived/2026-11-23_02-45_go-127-floor-reset-and-toolchain-belts.md` §f items 26 and 29 and `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f items 13 and 14):** (a) `scripts/verify-all.sh` takes no `--toolchain` flag (the override is the `APPKIT_TOOLCHAIN_PATCH` environment variable, `scripts/verify-all.sh:79`); add the flag with the variable as fallback; (b) the sweep header prints only the root directive; print the module-to-directive matrix that `scripts/check-go-directives.sh` computes; (c) `scripts/lib/toolchain.sh` maps the floor to a patched toolchain, but no guard asserts that its constant equals the belt strings in the README and the workflows; add that parity check to the pre-commit hook; (d) `go.work` carries the integration non-membership comment but not the rule that Go forces its `go` line to the highest member directive and that it must not be lowered by hand; add that comment. Done when the legs are merged and the parity check fails on a planted mismatch.
- [ ] **Docs go-directive claims: a claims-style guard (routed 2026-12-07 from `docs/status/archived/2026-11-23_02-45_go-127-floor-reset-and-toolchain-belts.md` §f item 44):** `scripts/check-go-directives.sh` judges the `go.mod` files only; the `go 1.27` sentences in `README.md`, the agent notes and the module READMEs are checked by nobody, which is how the floor trains kept stale prefixes behind; add a leg that compares every documented directive and toolchain prefix with the values the guard computes, and run it in the pre-commit hook. Done when a planted stale sentence fails the hook and the living docs are level.
- [ ] **Cross-project lessons: commit the two 2026-11-23 toolchain lessons (repo: crush-config) (routed 2026-12-07 from `docs/status/archived/2026-11-23_02-45_go-127-floor-reset-and-toolchain-belts.md` §f item 46 and `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 7):** `references/lessons.md` in the crush-config repository carries neither "a partial toolchain name in `GOTOOLCHAIN` ships when no syntax gate exists" nor "`go mod tidy` raises a module's directive and the workspace `go` line moves up to the highest member" (searched 2026-12-07); the repository-side records are the pre-commit note and the floor-policy paragraph in the agent notes. Done when both entries are committed there and each names the incident it came from.
- [ ] **Born-red proof for the three 2026-11-23 pre-commit guards (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 9):** the tidy-stable check, the go-directive check and the `bash -n` gate shipped without a recorded planted-failure run; give each a `--self-test` that plants its bad shape (a module that `go mod tidy` would rewrite, a directive below the floor, a script with a syntax error) in a throwaway worktree and asserts that the guard fails, and run the self-tests in CI. Done when each self-test is green in CI and names its planted case.
- [ ] **health README: a consumer warning for a raised go-health pin (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 15):** a consumer on health v0.3.2 or older whose module graph raises go-health to v0.9 or later (MVS, through a newer go-health-dashboard) crashes at boot on the plain probe mount, because the default routes mount `GET /version`, which panics on a probe without a `WithVersion` stamp (fixed in health v0.4.0, its CHANGELOG); `health/README.md` names neither that hazard nor the escape hatch (`Mounted.Probe()` and `Mounted.Dashboard()` at `health/README.md:138`, or an explicit `WithProbeRoutes`); add a short warning with the pinning recipe and the escape hatch. Done when the README carries the warning and its wording is checked against the go-health and dashboard releases the module pins.
- [ ] **integration/doc.go: the pairing matrix beside the pin charter (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 16):** go-health, go-health-dashboard and templ work only as a pairing (a dashboard release is built against one go-health release and one templ release); that matrix lives only in the health train row of this list, not where the pins are declared; document the pairing in force in `integration/doc.go`, next to the pin charter, and re-check it at every health re-pin. Done when the doc comment names the three releases the module graph resolves and a later re-pin updates it.
- [ ] **Pin fixture versus go.mod: an offline pre-commit guard (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 20):** the pin fixture of `integration/pin_drift_test.go` proves the pins only when the whole integration module compiles, and `scripts/check-pin-drift.sh` needs the network, so it stays with CI and the gate before every tag; add a grep-level check that every family pin of `integration/go.mod` appears in the fixture list, and run it in the pre-commit hook. Done when a pin added to `integration/go.mod` without its fixture entry fails the hook.
- [ ] **check-go-tidy-stable.sh: the fix command in the footer and the reason it runs sequentially (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f items 38 and 39):** (a) on a failure the guard prints a generic fix footer (`scripts/check-go-tidy-stable.sh:49`); print the exact per-module fix command with the resolved `GOTOOLCHAIN` prefix instead; (b) say in the script header why the modules are checked one at a time (parallel go-meta work races on the shared build cache, the golangci-lint lesson of 2026-08-18); a parallel mode is declined. Done when both are merged and one forced failure prints the exact command.
- [ ] **README: the one-page go-directive policy summary (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 40):** the root README states the floor and the toolchain belt in pieces (`README.md:76`); a consumer deciding which `go` line and which toolchain to write has no single place that states the policy: the published floor, the per-module minimums and why they differ, the belt prefix, and what a consumer's own module inherits; write that summary once, link the policy record `docs/planning/2026-11-23_go-directive-floor-policy.md` from it, and turn the other mentions into pointers. Done when the README has one summary block and the scattered sentences point at it.
- [ ] **Fleet-default paragraphs: the `stack-selection` trigger and three CHANGELOG entries (repo: the stack-selection checkout, cqrs-htmx, go-cqrs-lite) (routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 45):** the 2026-11-21 fleet-default paragraphs landed in the bodies of the `stack-selection` files, but their frontmatter description still names only cmdguard, go-output, go-cqrs-lite, cqrs-htmx and go-aichat, so a session that asks for the appkit preset default may not trigger them; and none of the three repositories carries a CHANGELOG entry for the paragraphs. Done when the description names the preset default and each repository has a dated entry.

- [ ] **Dependabot's open updates against the pins of 2026-12-07 (routed 2026-12-07 from `docs/status/2026-12-07_11-34_appshell-release-second-session-owner-word-unexecuted-two-pauses-fix-held-in-a-clone-master-claims-untagged-v0-1-0-status-and-next-32.md`, its addendum):** #120 (a newer templ for `appshell`) must not be merged as it stands: the CI job `templ-fresh` names the generator and the formatter version explicitly while `scripts/check-templ-fresh.sh` reads the version from the module's go.mod, so after that bump one of the two is red until both are changed together, with a regeneration; close it, or change the named version with it. #126 (the E2E module's group bump) is red by design: the pin fixture test (`pin_drift_test.go`) wants the two new family versions in its map, so the bump needs that line pair in the same change or a close.
-
 
[
 
]
 
*
*
G
u
a
r
d
 
t
o
o
l
i
n
g
,
 
r
e
m
a
i
n
i
n
g
 
a
s
k
s
 
(
r
o
u
t
e
d
 
2
0
2
6
-
1
2
-
0
9
 
f
r
o
m
 
`
d
o
c
s
/
s
t
a
t
u
s
/
2
0
2
6
-
1
2
-
0
8
_
1
9
-
3
5
_
f
i
x
-
i
t
-
a
l
l
-
r
e
l
e
a
s
e
-
f
l
a
g
-
r
e
p
a
i
r
e
d
-
l
i
v
e
-
c
l
a
i
m
s
-
g
u
a
r
d
-
w
i
d
e
n
e
d
-
g
o
l
a
n
g
c
i
-
p
i
n
-
u
n
p
r
o
v
e
n
-
s
t
a
t
u
s
-
a
n
d
-
n
e
x
t
-
2
2
.
m
d
`
 
§
f
 
i
t
e
m
s
 
1
3
,
 
1
8
,
 
1
9
)
:
*
*
 
(
a
)
 
p
i
n
 
C
I
'
s
 
`
g
o
-
s
t
r
u
c
t
u
r
e
-
l
i
n
t
e
r
`
 
i
n
s
t
a
l
l
 
t
o
 
a
 
t
a
g
 
(
`
c
i
.
y
m
l
`
 
i
n
s
t
a
l
l
s
 
`
@
l
a
t
e
s
t
`
,
 
s
o
 
`
s
c
r
i
p
t
s
/
c
h
e
c
k
-
s
t
r
u
c
t
u
r
e
-
l
i
n
t
e
r
.
s
h
`
 
h
a
s
 
n
o
 
v
e
r
s
i
o
n
 
t
o
 
b
e
 
h
e
l
d
 
t
o
;
 
a
 
p
r
i
v
a
t
e
 
b
i
n
a
r
y
,
 
p
r
o
v
e
 
t
h
e
 
t
a
g
 
b
e
f
o
r
e
 
p
i
n
n
i
n
g
)
 
a
n
d
 
a
d
d
 
t
o
 
t
h
a
t
 
g
u
a
r
d
 
t
h
e
 
v
e
r
s
i
o
n
 
c
h
e
c
k
 
`
s
c
r
i
p
t
s
/
l
i
b
/
g
o
l
a
n
g
c
i
.
s
h
`
 
a
p
p
l
i
e
s
;
 
(
b
)
 
a
 
`
-
-
s
e
l
f
-
t
e
s
t
`
 
f
o
r
 
t
h
e
 
t
a
g
-
t
o
-
m
o
d
u
l
e
 
m
a
p
p
i
n
g
 
o
f
 
`
s
c
r
i
p
t
s
/
t
a
g
-
m
o
d
u
l
e
.
s
h
`
 
(
c
o
r
e
,
 
s
a
t
e
l
l
i
t
e
,
 
m
a
l
f
o
r
m
e
d
)
;
 
(
c
)
 
s
e
t
t
l
e
 
i
f
 
`
-
-
t
i
d
y
-
i
n
t
e
g
r
a
t
i
o
n
`
 
r
e
f
u
s
e
s
 
w
h
i
l
e
 
t
h
e
 
c
o
m
m
i
t
 
h
o
o
k
s
 
a
r
e
 
i
n
e
r
t
.
 
L
o
w
,
 
S
,
 
Q
u
a
l
i
t
y
.

## P3 — Demand-gated / watchlist

- [~] **Adoption-wave battery-swap recipes (routed 2026-11-06 from the audit's shipped-but-not-adopted exemplars; appkit ships recipes, consumer repos execute) — TEMPLATE DONE (landed with the SUPERB v12 A-train 2026-11-06: `docs/recipes/battery-swap-recipe.template.md`, the full five-phase checklist: inventory → battery map → risk-ranked swap order → LOC ledger (net MUST be negative) → suite green + count-adopters delta; indexed in docs/recipes/README.md):** REMAINING are the per-repo filled instances, each a bounded checklist run in the CONSUMER repo — dnsblockd — FIRST LEG EXECUTED 2026-11-21 (T13): CSP nonce → `security.GenerateNonce` (v0.3.0, the zero-appkit-dep module; byte-identical contract) + the review RE-FRESHED per its own flip-trigger protocol (the slog blocker FIRED: core v0.13.0 `LogHandler` is the pluggable slog backend their rejection demanded — `docs/review/libs/go-appkit.md` § 2026-11-21 re-fresh; recorded demand signal: `BuildCSP` lacks a ReportURI field; the framework-hosting question re-opens at the next greenfield moment per the fleet-default ruling); the bigger legs (otel/systemd module adoption) stay blocked on the root-require leaf-decoupling (T8 row below), ChastityAPI — RE-JUDGED + REFRESHED 2026-11-21 (T14): their ADR-0004 selective-adoption doctrine re-affirmed with the seam-wave facts in their audit's “Should anything change today?” (· the seams make future core-hosting VIABLE not desirable; security v0.3.0 = the fresh pin with the recorded BuildCSP gaps — style-src-attr + report-only/enforce duality are demand signals; realtime v0.2.0 folded contract now PUBLISHED for their trigger; the three swap legs re-judged: app-shaped halves dominate, mechanical rewrite = migration risk the ledger would reject), PapDashboard security swap — EXECUTED subset 2026-11-21 (T15): security v0.3.0 PINNED (the tag train existed for this) + the constant-time compare delegated to `security.APIKeyMatches` (their middleware+cmd suites green; pre-existing failures in their api/auditrun/federation packages are NOT this change); the honest split recorded in their `docs/planning/2026-11-21_security-swap-verdict.md` — RateLimit/BodyLimit swaps are ONE DEPLOYMENT RULING away (XFF-trust posture + 413-cutover) and publicPaths/OriginGuard stay app-shaped forever, pbx-lens cmdguard migration — **DECLINED BY THEIR FRESHER REVIEW** (2026-11-21 reconciliation: pbx-lens's own `docs/review/libs/cmdguard.md` (2026-11-11/12, fresher than the corpus view this row cited) REJECTS cmdguard — the no-cobra stack policy + unfired flip triggers, re-verified 2026-11-21: one binary, two shared validators, no lint demand. The leg routes to TRIGGER-WATCH in their review, not execution). Each recipe: copy the template → fill from commands → swap → suite green.
- [ ] **Auth-bridge DECISION — OWNER GATE (memo DRAFTED 2026-11-07: `docs/planning/2026-11-07_auth-bridge-owner-decision-memo.md` — options a/b/c, recommendation = staged: usermgmt-on-appkit recipe now, session battery demand-gated on ≥3 committed consumers):** usermgmt-recipe-for-non-cqrs-apps vs a security-module session battery; decide before the preset grows an auth leg (the preset ships WITHOUT auth either way). Demand: 10 of 41 audited apps hand-roll JWT/session (audit §demand; ChastityAPI's 1,068-LOC internal/auth is the session archetype).
- [ ] **Upstream watchlist (consolidated 2026-11-03, sources: the fleet audit + go-sse CHANGELOG):** go-sse next release — BREAKING `ssetest.WithLastEventID` signature change + exported `DefaultSubscriberBuffer` (absorb via the integration re-pin ritual; update `realtime/hub.go`'s doc reference); go-etag root-shim removal plan (v1.0.0) vs integration's exclude block; go-idempotency CHANGELOG hygiene (v0.3.1 shipped without its section) before any direct-promotion; httputil next train — server_timing pairing + apidiff frozen-API gate.
- [✓] **Post the consumer heads-ups when the accumulating core train TAGS — DONE 2026-11-06 late:** claims re-verified at source level before posting (header `Server-Timing: total;dur=<ms>` ms-units confirmed in servertiming v1.0.3, stack order + `ServerTiming *bool` knob + preset env grammar + dashboard endpoints all confirmed against tree); POSTED: cqrs-htmx [#43](https://github.com/LarsArtmann/cqrs-htmx/issues/43) and PapDashboard [#6](https://github.com/LarsArtmann/PapDashboard/issues/6); both consumers get one additive response header at their next core bump — no action needed on their side beyond test header-set assertions.

- [x] ~~**go-error-modernization sweep (`errors.As` → `errors.AsType[E]`) — fleet-wide, not started (dedup-to-zero §f#29)**~~ **RESOLVED 2026-11-13 as NO-OP (SUPERB v16 M10 survey):** repo-wide grep (production + tests, archived excluded) finds ZERO `errors.As(` call sites and NINE `errors.AsType[E]` already in use across 7 files (`httpx/errors.go`, `security/bodylimit.go` + example + test, `config/config_test.go`, `cqrs/eventservice_test.go`, root `hookclassification_test.go`) — the fleet already speaks AsType (the go-error-family WrapOnce/Rejection patterns never accumulated `As` sites). The sentinel-trap guard stays standing: `io.EOF`/`sql.ErrNoRows`/`context.Canceled`/errno constants remain `errors.Is`. erraudit exists on PATH (`/run/current-system/sw/bin/erraudit`) for any future reintroduction check.

- [~] **Ghost-API review: `security.APIKeyMatches` — DECIDED 2026-11-02: KEEP.** Caller census (M17/F74): zero in-repo runtime callers (own test only, `security/apikey_test.go:133`), zero consumer callers — PapDashboard hand-rolls its own `APIKeyAuth` (`internal/middleware/auth.go:75`), untouched by appkit. Deprecation DECLINED: the helper is the anti-drift device (constant-time compare shared with `APIKeyAuth`'s discipline) and the module-level demand signal went UP, not down — PapDashboard's hand-rolled middleware (`BodyLimit`/`APIKeyAuth`/`RateLimit`/CSP) overlaps security v0.2.0's battery set near-1:1 (`docs/planning/2026-09-04_papdashboard-integration.md` §7.3), i.e. real consumers build exactly the class this helper keeps safe to extend. ~10 tested lines, zero maintenance burden; removal would be an API break for negative value. RE-REVIEW TRIGGER: security's next auth-touching train with still-zero module adoption AND zero callers — re-open then, not before.
- [ ] **security: CSP `ReportURI`, report-only enforcement and `StyleSrcAttr` (demand signal: dnsblockd and ChastityAPI; routed 2026-12-07 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 38):** `security/` carries neither a report-uri directive with a report-only header nor a style-src-attr source (a case-insensitive search over `security/` finds none); add both as opt-in CSP policy options with tests and a `security/THREAT_MODEL.md` note when the first of the two consumers asks. Done when the options exist, are covered by tests, and the threat model names them.

- [ ] **Realtime handler subscribe-before-flush (17-49 f12; demand-gated):** the documented flush-before-subscribe race drops a broadcast that lands mid-connect; revisit ONLY on a no-drop-on-connect consumer demand (prepared fix: subscribe before flush, TTFB preserved — sketch in the 17-49 report §e6). The 2026-10-13 test-side sync pattern (SubscriberCount poll) is the interim protocol.
- [x] ~~**systemd module small backlog**~~ **CLOSED 2026-11-08 (shipped as systemd v0.2.0):** godoc Examples shipped v0.1.1; `Install` returning the `Hooks` value (failed-start watchdog stop — the identical, idempotent Shutdown hook) + the watchdog first-ping rationale README note shipped v0.2.0 (`TestInstall_ReturnsTheWiredHooks` pins it; signature change source-compatible in practice — statement-context call sites compile unchanged, migration note in CHANGELOG). `WithStatus(string)` remains demand-gated (re-entry trigger unchanged: a consumer asks). README quick-start stays scratch-compile-covered by the runnable Examples.
- [ ] **Upstream ask FILED 2026-10-13: [go-flightrecorder#2](https://github.com/LarsArtmann/go-flightrecorder/issues/2) cooldown trigger combinator** (premise re-verified absent at master 48dfd208): fr's trigger package has OnAll/OnAny but no rate limiting, so flapping dependencies burn the dir-sink retention budget; frh hand-rolled cooldown (adapter.go mutex+timestamp) and the flightrecorder middleware prescribes a DIY minInterval recipe in its doc.go cookbook — two independent implementations = upstream-layer feature. When fr ships it: delete frh's hand-rolled cooldown in favor of the upstream combinator on frh's next train.
- [ ] **go-health restart/rearm upstream ask — OWNER decision pending (2026-09-20 health-stack train §f13; the 2026-11-13-annotated addendum in docs/architecture-understanding/2026-09-20_10-58_samber-do-health-architecture.md still lists restart rearm among the unfixed upstream behaviors):** a recovered check must re-arm go-health's evaluation cache — the sibling recorder-cliff ask went upstream as #7 and closed completed; send restart/rearm the same way on Lars's go.

- [ ] **health module train — adopt go-health v0.10.0 + go-health-dashboard v0.13.x (unblock trigger FIRED 2026-11-23):** integration composes dashboard v0.13.3 (the templ v0.3.1100 line, forced by docs v0.3.4 + catalog v4.15.0 + templ-components v1.27.0) whose go-health v0.10.0 requirement MVS-raises past health v0.3.2's v0.8.1 pin; go-health v0.10.0's `DefaultRoutes()` mounts `GET /version` and panics unstamped, so integration mounts version-less probe routes via the documented escape hatch (`versionlessProbeRoutes` in integration_test.go; `pin_drift_test.go` fixture comment). The train: bump health's go-health + dashboard deps, stamp `WithVersion` from core's version stamp by default, drop the escape hatch + fixture note, cut health's tag, re-pin integration. Pairing matrix measured: dashboard v0.13.0 = go-health v0.9.0 + templ v0.3.1070 (still breaks under the 1100 graph); v0.13.1+ = go-health v0.10.0 + templ v0.3.1100.

- [ ] **Family re-tag wave at `go 1.27` — OWNER GATE (2026-11-23 floor-policy record):** literal `go 1.27` in every go.mod needs the appkit family re-tagged (core first, then dependents in reverse-dependency order) AND go-cqrs-lite's v4 modules dropping their `go 1.27.2`; until then satellites carry tidy-stable patch directives and `go get` demands 1.27.4 via health/integration-class chains. Decide whether the consumer-facing floor matters enough to spend the wave (policy record: `docs/planning/2026-11-23_go-directive-floor-policy.md`).

- [x] ~~**Re-evaluate the integration cqrs-htmx/go-sse hold (rationale went stale 2026-11-23):**~~ **DONE 2026-11-29 — HOLD LIFTED:** the recorded unblock trigger was met (catalog v4.15.1 requires templ v0.3.1100; zero `ResolveAttributeValue` uses in the graph); integration suite green on cqrs-htmx v4.19.1 + go-sse v0.7.0 + httputil v1.9.1, `held_pins` emptied, `documentedPins` + its comment rewritten in the same change. Original ask: the hold's reason ("go-sse v0.7.0 / cqrs-htmx v4.16.0 pull templ v0.3.1100") no longer discriminates — the graph carries templ v0.3.1100 anyway (docs v0.3.4 + catalog v4.15.0 + templ-components v1.27.0 all require it) and compiles green. Re-run the hold decision properly: scratch fresh-cache proof of cqrs-htmx v4.19.0 + go-sse v0.7.0 against the CURRENT pin set, then update `held_pins` in check-pin-drift.sh + the `documentedPins` fixture comment in ONE change — or re-affirm the hold with the true reason.

- [ ] **Straggler routing from the 2026-10-12 reports (14-16/14-17 §f):** pbx-lens testkit.NewService migration is THEIR repo (pointer row — when they adopt core v0.9.0+, ~5s → ~0s per test); push-lag FATAL escalation + HTML-report browser-render check are owner items folded into the pma dossier §6 walkthrough (see the P2 pma row). Everything else from those §f lists closed by evidence (integration GOWORK guard, pin-drift network-green, pipe-gotcha variants + bare-tool golines note, docs docserver surfaces).

- [ ] **SSE-hub fleet coherence + go-aichat reverse-adoption (research 2026-10-01):** appkit/realtime and go-aichat/ssehub both wrap go-sse with partially overlapping feature sets — do NOT merge blindly (realtime = replay-with-dedup + handler/Mount; ssehub = per-channel routing + `Drops()`/`WithOnDrop`/`Diag` drop visibility). Watch item: if both keep growing, an owner-level convergence decision is owed; realtime's W5-C1 drop-counter item can borrow ssehub's `Drops()` shape as a reference. Reverse adoption (go-aichat consumers / KeyHolderAI hosting on `appkit.Service`, `chatservice.Publisher` backed by appkit/realtime) is the recommended pattern — their repo, user-gated; the `integration/` E2E test is trigger-gated on an appkit-hosted release. Details: `docs/planning/2026-10-01_go-daemon-and-go-aichat-integration.md`. AS-OF 2026-11-02: convergence healthy — go-aichat's go.mod pins go-sse v0.6.2 + ssetest v0.5.0, exactly matching the appkit fleet pins (realtime/integration); no go-appkit or go-health direct dep on their side (no overlap pressure beyond the watched ssehub/realtime feature sets).
- [~] **Composition-gap E2E watchlist (integration audit 2026-09-23 §04 + 09-20 train §f24) — ALL SEVEN CLOSED, nothing remains; the table is the historical index.** New composition gaps enter via the batteries-demand ledger (W3-W5 row).

  | Composition gap                             | Pinned by                                  | Since                          | Key truths pinned                                                                                                                                                  |
  | ------------------------------------------- | ------------------------------------------ | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
  | otel×realtime                               | `integration/otel_composition_e2e_test.go` | 2026-10-18 (otel v0.3.0 train) | method-less mounts name spans by bare pattern; dashboard filter is name-based by design                                                                            |
  | otel×health-dashboard                       | same file                                  | 2026-10-18                     | (see above)                                                                                                                                                        |
  | errorpages×otel                             | same file                                  | 2026-10-18                     | errorpages.Wrap owns 404/405 only                                                                                                                                  |
  | otel full-stack panic→exception             | same file                                  | 2026-10-18                     | panic → exception event capture through the default stack                                                                                                          |
  | SSE + health combined lifecycle             | `integration/sse_health_drain_test.go`     | 2026-09-29 (T25c)              | hub.Shutdown closes the stream; Mounted.Drain flips readiness mid-window                                                                                           |
  | security×errorpages                         | `integration/security_errorpages_test.go`  | 2026-11-02 (M18)               | auth 401 stays plain JSON; pretty 404 carries default-stack security headers; Mount's catch-all SWALLOWS method mismatches into pretty 404s; Wrap owns pretty 405s |
  | flightrecorder middleware through a Service | `integration/flightrecorder_e2e_test.go`   | 2026-11-02 (M19)               | trigger-scoped async capture lands files; `?download=1` streams octet-stream; one runtime trace per process; file EXISTENCE races the trace flush                  |
  | i18n Language() through the default stack   | `integration/i18n_language_test.go`        | 2026-11-02 (M25)               | subtag fallback, q-weighting, Vary/Content-Language on every negotiated response                                                                                   |
- [~] **Battery program waves W3-W5 — W3 COMPLETE through httpx v0.2.0 (2026-11-08: B3 WrapWriter+httpxtest, B4 Conditional, B5 go-codec negotiation, B7 WriteDeadline shipped; B1/B2/B9 shipped v0.1.0; B6/B8 remain owner-gated, with their seam now present in core since 2026-11-27 (`Service.Routes`, unreleased); the W5-C2 20.2 folded contract shipped as cqrs v0.9.0 + realtime v0.2.0 with the integration discriminator E2E). W4/W5 remainders open.** (**OWNER RULING 2026-11-03: the composition mission — "make it easy for my apps to smartly use all my libs together" — puts family-lib batteries IN-SCOPE; demand-gating them contradicts the repo's reason to exist. First fruits shipped same day: server_timing wired into core's default stack outermost (+ `ServerTiming *bool` knob, default on) and `appkitotel.Recovery` delegated to httputil's `RecoveryWithConfig`/`OnPanic`; `appkit.RegisterClassifications()` fleet-default registry shipped (stdlib defaults + MaxBytesError→Rejection); B5 ships inside the FULL httpx module program (B1-B9) — QUESTIONNAIRE: ALL W3-W5 batteries blanket-promoted to planned work; per-lib deep-dive home = docs/review/libs/ (canonical)**; triaged 2026-09-04; demand re-checked 2026-09-29: still zero cqrs+realtime composition consumers, PapDashboard pre-adoption — long-term). W3 handler DX: new `httpx` module (B1 ResultHandler family — error mapping MUST share errorpages' taxonomy, pinned by a classification-parity test; B2 bind+validation; B9 no-leak error responses; then B3 ResponseWriter contract, B4 conditional GET — promotes the unused go-etag indirect dep, B5 content negotiation, B7 per-route write deadlines; then B6 route introspection + golden test, B8 route metadata → docs feed — both need a core `svc.Routes()` seam core has not agreed to; NEW INPUT 2026-11-06: the seam now EXISTS in-family — `httputil/endpoints` v0.1.0 (stdlib-only Registry: mount+record in one declaration, RFC 9110 JSON/HTML listing at `GET /endpoints`, `Routes()` golden-test table, `Summary` = B8's metadata carrier; type-compatible with `svc.Mux *http.ServeMux` today) — H8 owner ask PACKAGED 2026-11-07: `docs/planning/2026-11-07_h8-route-seam-owner-ask.md` (options core-exposes / preset-leg / decline; recommendation = core exposes the Registry; pre-verified for a same-train ship); do NOT build a second registry in httpx if adopted). W4 ops & data: `worker` supervisor+pool, `sqlite` ops kit (lease/backup/ledger), `polite` outbound client, `do` bridge, D7 idempotency store (audit 2026-10-11: go-idempotency v0.3.x — Store + atomic CheckAndRecord + contract suite + Command/HTTP middleware — covers this in-family; decide adopt-wire vs the 165-LOC CV port), D4 atomic file write (floor: go-atomic-write ≥ v0.5.1, Windows syscall trap), D6 webhook, F1/F4 config modules. W5 realtime completions: C1 drop/backpressure counters (covers the 08-53 `WithOnDrop` audit item — dedupe, do not double-track), C3 per-subscriber auth+filter, C2 projection→broadcast folded contract (the must-have — without it every cqrs+realtime consumer re-runs the pre-fold-state race). Full API sketches, effort sizing, and acceptance tests: `docs/feedback/processed/2026-09-04_batteries-included-sdk-gap-analysis.md` — the canonical spec; do not duplicate its content here.
- [ ] **httpx fuzzing: port CV's `result_handler_fuzz_test.go` oracle for the response path (routed 2026-12-06 from `docs/status/archived/2026-11-07_11-00_superb-v14-continued-mandate-c1-httpx-and-three-more-tags.md` §f item 9):** 45m; a Go fuzz test in `httpx/` seeded from that oracle, running with the module's normal suite; done when `cd httpx && GOWORK=off GOTOOLCHAIN=go1.27.4 go test -run Fuzz ./...` is green, a short `-fuzz` run reports no failing input, and lint from `httpx/` stays at 0 issues.
- [ ] **cqrs `doc.go`: consider a linter note (routed 2026-12-06 from `docs/status/2026-11-13_15-40_cqrs-lint-hygiene-pass-zero-findings.md` §f item 47):** `cqrs/` has no package doc naming the supported linters (the CQRS linter, the golangci config link); decide whether consumer discoverability needs it. Done when the note ships or the consideration is declined with a reason.
- [ ] **systemd `WithStatus(string)`: demand-gated (routed 2026-12-06 from `docs/status/archived/2026-11-07_11-00_superb-v14-continued-mandate-c1-httpx-and-three-more-tags.md` §f item 39):** the systemd backlog row closed 2026-11-08 with `WithStatus` explicitly left for a consumer ask (20m in the next systemd train). Done when a consumer asks and the option ships, or the deferral is re-confirmed at the next review.
- [ ] **cmdguard follow-ups after the taskctl `--output` wiring (consumer repo; routed 2026-12-06 from `docs/status/archived/2026-11-21_08-54_superb-v17-execution-honest-status-self-review-and-50-next.md` §f item 5):** run their full suite, lint and website (mdx) build; add the CHANGELOG `[Unreleased]` entry for the wiring; decide whether the root `taskctl-audit.html` stays gitignored there (it is today). Done when their CHANGELOG carries the entry and the three checks are recorded in their repo.
- [~] **Post-httputil i18n residue (RULED 2026-10-10: the `i18n` module does NOT fire; TRIGGER FIRED 2026-10-25 — httputil v1.6.0 PUBLISHED carrying Language()/LoggingFromContext, proven by the pin-drift guard's first live red):** the cheap half is DONE in the 10-25 wave: pin-drift green on the v1.6.0 re-pin, and the LoggingFromContext completion-line recipe shipped (otel README/doc.go, compile-verified vs published tags; otel rides v1.6.0 in-tree). REMAINING (demand-gated): ~~a composition E2E leg for `Language()` through the appkit default middleware stack~~ DONE 2026-11-02 (M25): `integration/i18n_language_test.go` pins negotiation through the default stack vs PUBLISHED tags — primary-subtag fallback (da-DK→da), q-weight ordering, unsupported-fr→default-en, missing-header→default, Content-Language + Vary riding every negotiated response; nothing else pins it now. VERDICT TRAIL: fleet sweep (03:00) found N=4 repos wanting HTTP-edge negotiation (sperrmuell-direct, go-website-template, artmann-technologies-website, webphone) → negotiation lives ONCE in httputil `Language()`; appkit content lane (Translator/guards/Alternates/errorpages seam) PARKED pending real demand — appkit consumers N=1 (sperrmuell only); the parked `MissingIn` guard-helper + `Alternates` ideas live in `docs/planning/2026-10-09_i18n-module-research.md` (RESOLVED appendix) if demand ever fires; decision memo `docs/planning/2026-10-10_i18n-fleet-decision-memo.md` fully resolved. RESOLVED CAVEAT: the v1.6.0 filesystem-replace concern is GONE — upstream v1.7.0 (2026-10-25) is replace-free and the fleet pins it.
- [ ] **cqrs: EventConfig opt-ins for event encryption/signing when a consumer demands it** (encryption/v4, signing/v4; candidates: idempotency/sqlstore, scheduling; audit 2026-10-11: go-cqrs-lite/middleware already ships CommandIdempotency/EventIdempotency/QueryIdempotency over go-idempotency — a README recipe via EventConfig.CommandMiddleware is the cheap demand-gated path). Deliberately NOT added now — wrapper surface stays demand-driven. Routed from `docs/research/2026-09-04_go-cqrs-lite-deep-dive.html` finding 5.
- [~] **samber/do items (both owner-gated, ruled 2026-11-02):** (1) `samber-do-auditlog` hooks (review F8) — demand-gated; the dep was consciously skipped in the health doadapter (plan T26, `bcfa396`); revisit when a consumer asks for DI audit trails. (2) the lazy-healthcheck docs ask (`docs/feedback/outgoing/2026-09-20_upstream-ask-samberdo-lazy-healthcheck-docs.md`) — ruled FILE-WORTHY 2026-11-02 (M20): premise re-verified at samber/do master (`healthcheck()` still returns nil unbuilt; README still silent; `isHealthchecker()` false-until-built adds an exclusion-vs-nil-pass nuance to fold in), filing awaits Lars's explicit approval.
- [ ] **project-dependency-graph tool polish (09-28/29 §f, their repo):** who-uses header relabel (`latestVersionOf(consumers)` reads like the target's release), `(unpinned)` vs `(replace …)` rendering, `doctor` subcommand for one-pass corruption listing, `/v4`-suffix matching regression test, sub-module edge attribution, extend the severed-member-key fix to `Graph.Consumers`/serve/renderer paths. Full lists: `docs/status/archived/2026-09-28_22-47_whouses-decode-and-consumer-pin-drift-status.md` §f + `docs/status/archived/2026-09-29_00-05_whouses-member-key-via-fix-status.md` §f — do not duplicate here.
- [~] **cordis bridge — WATCHLIST (trigger 1 of 3 MET: `go/v0.1.0` tagged; re-verified on the local fork 2026-09-29).** Remaining triggers: a real consumer states the reactive-composition requirement AND core v1.0.0 exit criteria shipped. Bridge sketch (~300-500 LOC, zero third-party deps): `docs/planning/2026-09-04_cordis-and-go-plugin-mvp-integration.md` §4 Option B. go-plugin-mvp: rejected as appkit dependency; reverse adoption remains the recommendation (user-gated proposal to their TODO_LIST).
- [~] **Go toolchain watch — re-checked 2026-11-07: nixpkgs-unstable still go 1.26.10, BELOW the floor (now `go 1.27`; nixpkgs-side drift persists with NO nixpkgs upgrade path; floor trains stay toolchain-autoload-based).** MACHINE DEFAULT RESOLVED: the per-user nix profile carries go 1.27.2 with `GOTOOLCHAIN=auto` (verified 2026-11-07: `which go` → /etc/profiles/per-user/lars/bin/go, `go env GOTOOLCHAIN` → auto) — go.mod-driven toolchain selection works; the explicit `GOTOOLCHAIN=go1.27.4` prefixes stay as determinism belts and ride each floor train. Floor is `go 1.27` since the 2026-11-22 directive reset (the go1.27.4 belt still clears GO-2026-6859/6809). Re-check nixpkgs on pulls; GO-2026-6090 class resolved by the 1.27.2 floor train.
- [ ] **Watchlist refresh (standing; swept 2026-10-13, v7 T24 re-sweep same day):** cordis consumers count (go/v0.1.0 tagged as-of the 2026-09-29 fork verification — the 2026-11-02 re-probe found the local fork clone tagless, so no fresh evidence either way; still zero appkit-relevant consumers known); **PapDashboard v0.3.0: consumer #2 — usage reviewed + guard leg live (2026-10-13); their next tag fires the claims guard**; nixpkgs-unstable go = 1.26.10 (re-checked 2026-11-07 — still BELOW the floor, now `go 1.27`; nixpkgs-side drift with NO upgrade path via nixpkgs; floor trains stay toolchain-autoload-based; machine default RESOLVED go1.27.2+auto, see Open questions); dprint exit-14 upstream — RESOLVED on the refreshed binary (2026-10-18; no issue needed); **pkg.go.dev: flightrecorder NOW RENDERS (2026-11-07 — the 10-18 404 was crawler lag); every released module page renders as of 2026-11-07**; cqrs-htmx (setup/v4.16.0 published — claims refreshed 2026-11-02 when the guard flagged the new tag, SAME core v0.9.0 pin verified in their go.mod; setup suite FULL GREEN hermetic last proven 2026-10-13 on the v4.14/v4.15 era, consumer-#1 assurance extended from 3/3 smoke to suite-green); **go-sse v0.7.0 PUBLISHED 2026-11-04 (DefaultSubscriberBuffer export rides it) — HELD at v0.6.2 by the recorded 2026-11-06 pin-drift hold (v0.7.0 + cqrs-htmx v4.16.0 pull a-h/templ v0.3.1100, whose removed templ.ResolveAttributeValue breaks templ-components ≤ v1.26.0 AND catalog ≤ v4.12.0; unblock trigger: catalog ships migrated tag AND cqrs-htmx requires templ-components ≥ v1.27.0 — then bump cqrs-htmx + go-sse + templ-components together, swap realtime/hub.go's doc-const note, delete the hold entries); the breaking ssetest.WithLastEventID change is ALREADY absorbed (fleet pins ssetest v0.5.0, which carries it)**; **httputil v1.7.0 TAGGED 2026-10-25 (replace-free, closes #43; v1.6.0 had shipped Language()/LoggingFromContext — i18n-residue trigger FIRED, see that row; #41 `NewServerListener` shipped in the same tag)**; external consumers (verify-on-touch + quarterly per Decision 14); **core v1 exit criteria GRADUATED to actionable 2026-10-13 (5/7 met; blockers: one additions-empty tag pair + consumer version overlap)**; battery demand re-check — still zero cqrs+realtime composition consumers (re-stamped 2026-11-02: the consumer-claims guard ran the same day, caught setup/v4.16.0's release, and went green again after the claims refresh; setup v4.16.0 + PapDashboard v0.3.0 remain the only two known consumers); **BuildFlow #46-49 CLOSED (v0.8.0): the go-work-sync→go_mod_ignore_dirs swap lives in `.buildflow.yml` and the refreshed binary (ef32fa0) was verified 2026-10-18 — `go-work-sync` green, go.work untouched, charter green**; upstream asks: go-cqrs-lite#67 CLOSED COMPLETED 2026-10-13 (cqrs already on bare `GracefulClose` — watch row closed), **go-health#7 CLOSED COMPLETED upstream — shipped in go-health v0.8.x (`ErrRecorderNotApplicable` at boot), adopted + pinned by appkit health v0.3.0 (2026-10-27; re-pinned through v0.3.1 2026-11-06); FORWARD-COMPAT SCRATCH GREEN 2026-11-06: health v0.3.1 compiles AND `NewProbe` returns a `*gohealth.Probe` under MVS-forced go-health v0.10.0 + dashboard v0.13.2 (isolated-cache scratch via scripts/verify-consumer.sh mechanism) — the next health train bump is a decision, not a discovery**, go-flightrecorder#2 still OPEN; httputil#41 CLOSED COMPLETED 2026-10-25 (`NewServerListener` shipped in v1.7.0 — composition row UNBLOCKED). templ-components v1.28.0 and later (routed 2026-12-07 from `docs/status/archived/2026-11-23_17-32_go-127-floor-follow-through-integration-unblock.md` §f item 29): at every re-pin check if its templ version moved again; the templ line of the integration pin fixture is the canary, and errorpages and appshell pin the component library too.

### SUPERB v8 harvest (2026-10-18) — gated + watch rows

- [ ] **otel: OTLP logs signal build — GATED, gate CLOSED-not-met (2026-10-18):** the design sketch (`docs/planning/2026-10-18_otel-otlp-logs-design.md`: `WithOTLPLogs()` shape, dependency cost, shutdown order) is the standing artifact. Re-open trigger: a consumer ADOPTS `appkitotel` AND asks for log export — T16 audit 2026-10-18 found zero appkitotel usage in setup v4.15.0 AND PapDashboard; re-run the audit on consumer-claims refreshes. AS-OF 2026-11-02: claims guard re-ran green (both consumers unchanged) — audit stands, gate still closed-not-met.
- [ ] **SigNoz live validation — ACCEPTED-RISK (Q2 resolved by absence, 2026-10-18):** no live SigNoz instance is known/planned; the dashboard JSON and the v2alpha1 alert example stay spec-proven/OpenAPI-verified but NOT instance-proven (dashboards/README honest notes). Reclassify when an instance appears: import dashboard, run the example against it, confirm both exception flavors index in the Exceptions view.
- [x] ~~**Watch: SigNoz semconv-families flag default flip**~~ **CLOSED 2026-11-07 (the unblocked action EXECUTED same day, otel [Unreleased]):** semconv re-pinned **v1.26.0 → v1.43.0** (the latest published convention set; rides the pinned `go.opentelemetry.io/otel v1.47.0` module, no separate require since upstream folded semconv versioned packages into the main module) AND the `deployment.environment` → `deployment.environment.name` rename shipped TOGETHER — `WithEnvironment` emits the new key (setup.go `DeploymentEnvironmentNameKey.String`), doc.go/deploy.md/README `OTEL_RESOURCE_ATTRIBUTES` examples updated, `otlp_test.go` wire pins assert the new attribute, README semconv bullet rewritten (was the hold rationale, now the rename record + old-SigNoz-filter migration note). Suite `-race` green, lint 0. The STANDING watch remains only for FUTURE key renames (re-pin + rename together stays the rule).
- [ ] **Watch: `PeriodicReader` timeout env (YAGNI)** — an `OTEL_METRIC_EXPORT_INTERVAL`-style env-native reader-timeout knob (`PeriodicReader.WithTimeout`) is build-only-on-demand; do not preempt.
- [ ] **Watch: upstream otel v1.48.0 train readiness** — v1.48 (re-checked 2026-11-07 via proxy: v1.47.0 STILL latest stable, otel + sdk) removes `OTEL_GO_X_CARDINALITY_LIMIT` (documented in our README as active — refresh when it flips) and deprecates bridges (unused here); the retry-bound-by-`WithTimeout` change FAVORS our `WithOTLPTimeout` semantics. Ride the next natural otel train; zero expected API impact.
- [~] **pma daemon working-file class (owner-gated, 2026-10-18; FINAL ASK TEXT READY 2026-11-02):** the daemon commits mid-edit working files (the committed `docs/research/.otel-deep-dive-body.html` ghost class). The copy-paste ask now lives in the memo's owner checklist (`docs/planning/2026-10-13_pma-owner-decision-memo.md` §Owner execution checklist step 5): append `.*-body.html` (basename glob) or `docs/**/.*-body.html` (doublestar) to `/etc/projects-management-automation/service.yaml` `ignore_patterns` (existing list: .git, node_modules, vendor, .cache, dist, build, .direnv, result, result-*), pick per pma's matcher dialect, restart the unit, verify the next session stays uncommitted. The same checklist carries all four dossier §6 decisions as concrete steps (hook bypass: no action; cooldown + staged-respect: implement; go.work mutator: closed, accept cadence). Owner-only file; needs Lars's edit.

---

**Open questions awaiting USER decisions** (they gate P2/P3 items above): (1) ~~**machine go default**~~ **RESOLVED 2026-11-07 by execution:** the machine's nix-managed per-user profile carries go 1.27.2 with `GOTOOLCHAIN=auto` (the 2026-11-02 authorization landed) — go.mod-driven toolchain selection works; the explicit `GOTOOLCHAIN=go1.27.x` prefixes remain as documented determinism belts, bumped by each floor train. (2) **cross-repo tracking posture** — actively nudge cqrs-htmx items or stay report-only. RESOLVED items retired 2026-11-02 (evidence in the archived status reports + AGENTS): consumer-claim posture (decided by execution — pins kept, `scripts/check-consumer-claims.sh` guards them), release-state home (AGENTS-as-source, guard-enforced), go-cqrs-lite upstream ask (filed as #67, CLOSED COMPLETED), `/mnt/buildcache` topology (local ext4), pma daemon location (dossier), integration pin philosophy (LATEST-only, guard-enforced), go.work tracked status (tracked + charter-guarded), prompt-crusher-exec merge (resolved in THEIR repo: conflict resolved, repo renamed `prompt-crusher`, module path reconciled — verified in their go.mod 2026-11-02).

_For completed work, see each module's `CHANGELOG.md` and `git log`._
