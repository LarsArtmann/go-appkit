> **Live remainder:** archived 2026-12-23 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Issues #107, #108 and #109 fixed, closed and on origin: the preset stream exemption and option passthrough, the httpx Content-Type order; born-red 6 of 6; one broken intermediate commit reached origin; fleet-lint still running

**Scope.** This report covers ONE session (2026-12-22, about 15:40 to 17:12 CET): the
manager run over the three open issues of this repository, executed through
z.ai subagents with single commands run by the manager. It describes HEAD
`af3c2b25c` (`git rev-parse --short HEAD` at 17:12 CET), which is also `origin/master`.

**Verified here** (every line is a command run in this session; logs are under
`~/.cache/go-appkit-issues/`):

- `cd preset && GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1`:
  exit 0, `ok github.com/larsartmann/go-appkit/preset 34.694s` (`final-preset-suite.txt`).
- `cd httpx && GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1`:
  exit 0, `ok .../httpx 1.629s`, `ok .../httpx/httpxtest 1.013s` (`final-httpx-suite.txt`).
- `go vet ./...` in both modules: exit 0.
- golangci-lint v2.15.0, one module at a time, from the module directory:
  `0 issues.` in preset (`preset-lint-3.txt`) and in httpx (`httpx-lint-final.txt`).
- Born-red proof: six mutations, one per fix element, each turned its test
  red, both product files restored byte-identical (`cmp` against backups;
  `mutation-*.txt`).
- Offline guards, all exit 0: `check-sse-protocol.sh` (18 broadcast calls across
  202 test files), `check-go-directives.sh`, `check-workspace-charter.sh`,
  `check-go-tidy-stable.sh` (every module), `check-art-dupl.sh` (no new clone
  groups), `check-features-claims.sh` (11 claims green),
  `check-claims-before-push.sh HEAD` (green).
- CI run `51104635986` on `0156d07b0`, read at 17:12 CET: every job green
  except the designed `ci-preflight` red and `fleet-lint`, still running;
  `structure-linter` skipped by design.
- `gh issue list --state open` at 17:03 CET: empty.

**NOT verified here:**

- The `fleet-lint` job of run `51104635986` had not finished at report time.
  Local lint is 0 issues in both modules; the job covers all sixteen.
- No CI run exists on `af3c2b25c` (a formatting-only change to `FEATURES.md`,
  skipped by `paths-ignore`). The code-bearing tip is `0156d07b0`.
- The release path was not exercised: no tag, no proxy wait, no integration
  re-pin. Nothing of that was asked for.
- The other fourteen modules' suites were not run locally (untouched; CI ran them).
- No benchmark exists for the new always-on middleware (see f15).
- The go-service-template stamp and dogfood probe were not run (see b4).

## Self-review: what I forgot, what was done badly, what improves

**What I forgot.**

1. **The pinning tests came after the implementation.** My first stream design
   compared the dashboard's SSE path at wrap time, but the dashboard registers
   its routes inside `health.Mount`, before `New` learns the resolved path, so
   the dashboard stream was never exempt. The wrong code sat in three daemon
   commits (`94b88d42e`, `9129c1eda`) for about half an hour until the test
   agent's strengthened proof caught it (fixed in `4dbc8eee1`).
2. **My own test spec had a weak proof.** It asked for one more event after
   the deadline. `ssetest.ReadNEvents` reports a cut stream as the few events
   it delivered and no error, and the dashboard pusher sends up to three
   events before a 200 ms deadline, so that proof would have passed against
   the bug. The test agent replaced it with a count the cut stream cannot reach.
3. **I ran the mutation proofs in the live tree.** The auto-commit daemon
   captured one transient mutation as `11425b562` (16:45:30), restored in
   `f1212c54b` (16:47:36). The stream-test agent had done it right an hour
   earlier: its scratch copy lived under the cache directory.
4. **The harvest.** `TODO_LIST.md` carries no row for anything in this report
   (checked with `rg` at 17:10: no match for the three issue numbers or the
   two new fields). Section f is written, not harvested.
5. **The go-service-template ritual.** `AGENTS.md` "Adoption & Drift Rituals"
   makes the template stamp and the dogfood probe standing work on every
   preset or core touching train. Not started (it needs the tags).
6. **Small docs that belong to a new feature:** a runnable godoc Example for
   the two option slices, a `docs/DOMAIN_LANGUAGE.md` row for "stream
   exemption", a `docs/CAPABILITIES.md` row (tag-pinned, so it waits).
7. **Master's CI had been red for three hours before I started** (run
   `51079966615` on `f96322d80`: `fleet-lint` and `go-tidy-stable` failed).
   I fixed both causes without knowing the runs were red: the dead `make`
   from a 12:15 rewrite and a non-tidy `preset/go.mod`. I saw the red run
   only in this report's evidence pass.
8. **My close-out summary went stale within eight minutes.** At 16:58 I
   reported "nothing pushed, 23 local commits". The 17:06 and 17:08 entries of
   `~/.cache/go-appkit/who-pushed.log` show a git-town sync from an SSH
   session pushing master twice, so the broken intermediate commit is on
   origin now.

**What could have been done better.**

- Trace registration-time against request-time before designing anything that
  reads a value assigned later. `health.Mount` calls `dashboard.RegisterRoutes`,
  which wraps every route then and there; one look at that call would have
  shown the wrap-time check cannot work.
- Specify born-red by construction: tell the test agent to show the test
  failing against the unfixed code (a scratch copy) before trusting the green.
  This session got that only because one agent did it on its own initiative.
- Keep every mutation out of the daemon-watched tree.
- One mutation spec (M3) did not compile (`declared and not used`); the agent
  recovered with a compile-clean variant. A mutation must compile, or it
  proves nothing about the test.

**What worked and should stay.** The five-line report format with a
`DEVIATIONS` and a `CONCERNS` line: those two lines carried the two most
valuable findings of the session (the design bug and the weak proof). One
item per prompt, exact edit lists, verification redirected to files, and a
maximum of two concurrent agents produced no rework beyond lint.

## a) FULLY DONE

- **#107 httpx: success responses carry `Content-Type: application/json` again.**
  `httpx/result.go` sets the header before `WriteHeader` (`8473b4754`); the
  regression shipped in httpx v0.3.0. Pinned by
  `TestResultHandler_SuccessCarriesJSONContentType` (200, 201, 202 on the wire
  and through `rec.Result().Header`) and
  `TestResultHandler_NoContentCarriesNoContentType` (`httpx/result_test.go`,
  `43297ead0`); mutation-proven red (`text/plain; charset=utf-8`). Two old
  assertions that read the recorder's live map were repaired. Changelog entry
  `53867ecae`. Issue closed with a comment.
- **#108 preset: `Config.HealthOptions` and `Config.DashboardOptions`.**
  `preset/config.go` and the docs (`9129c1eda`), `preset/go.mod` through
  `go mod tidy` only (`d80afa169`: go-health-dashboard and samber/lo direct),
  wiring in `preset/preset.go` (final state `f1212c54b`): the consumer's probe
  options follow the version stamp; the dashboard options reach the mount, a
  consumer `WithMiddleware` is composed with the preset's guard; under
  `NoDashboard` the spine `ReadyCheck` ANDs the probe's `Ready()` into core's
  `/health/ready`. Pinned by four tests in `preset/healthoptions_test.go`
  (readiness on every surface, four rows; unknown critical name fails `Start`
  with `gohealth.ErrUnknownCriticalService`; title and embedded SDK reach the
  page; inert without the dashboard). Issue closed with a comment.
- **#109 preset: the mounted streams outlive `Timeouts.WriteTimeout`.**
  New `preset/stream.go` (final `4dbc8eee1`): `captureStreamExemption`
  outermost records the server's own writer and request context;
  `exemptStream` releases the write deadline through it and swaps the context
  deadline for the connection's lifetime; the dashboard's SSE route is
  compared per request; the realtime handler is wrapped directly. Every other
  route keeps the deadline. Pinned by `TestStreams_OutliveWriteTimeout`,
  `TestWriteTimeout_StillCutsPlainRoutes` and
  `TestDashboardStream_ConsumerMiddlewareIsComposed`
  (`preset/stream_test.go`, `99f0ff878`). Issue closed with a comment.
- **Two shutdown bugs fixed under #109.** Drain now calls `Dashboard.Shutdown`
  (an open dashboard stream no longer makes shutdown wait out
  `ShutdownTimeout` and fail) and the ShutdownHooks run `Mounted.Shutdown`
  (the probe's refresh loop no longer outlives the service). Pinned by
  `TestDashboardStream_EndsAtDrain` (about 3 ms against a 3 s budget) and
  `TestProbeLoop_StopsAtShutdown` (`preset/streamlifecycle_test.go`).
- **Lint and tidy brought back to zero on the tip.** Three findings on the new
  code fixed (`contextcheck`, `cyclop`, `exhaustruct_v5`), one formatting
  finding, one dead assignment from a 12:15 rewrite, and the non-tidy
  `preset/go.mod`. CI's `go-tidy-stable` is green again on run `51104635986`.
- **Docs updated:** `preset/CHANGELOG.md` (`[Unreleased]`: Added and Fixed,
  `817952111`), `httpx/CHANGELOG.md`, `preset/README.md`, `preset/doc.go`,
  four `FEATURES.md` rows plus the repaired preset intro (it still claimed
  v0.1.2 as the newest tag), two `AGENTS.md` bullets and the daemon-mutation
  gotcha (file stays at 180 lines).
- **Born-red proof, six of six:** dashboard exemption, realtime exemption,
  consumer middleware composition, drain ends streams, probe loop stops,
  readiness composition. Each red, each restored, final vet and test green.
- **Everything is on origin** (`af3c2b25c`), pushed by a git-town sync from
  an SSH session at 17:06 and 17:08, not by me.

## b) PARTIALLY DONE

1. **The release is prepared, not performed.** Both changelogs carry their
   `[Unreleased]` sections; no tag exists. httpx takes a patch (v0.3.1), preset
   a minor (two new config fields). Blocker: a tag is cut only on request.
   Effort S per tag, M for the whole train with the integration re-pin.
2. **#108 has no env switches.** The Go-level fields are the whole change; an
   env-driven service still writes code to grade a service critical or to
   embed the Datastar SDK. The issue itself scoped this as a later step.
   Blocker: a grammar decision (f9). Effort M.
3. **CI evidence is one job short.** `fleet-lint` was still running at 17:12
   on run `51104635986`. No blocker; re-read it (f1). Effort S.
4. **The go-service-template half of the ritual is open.** The three issues
   came from that template's utilization audit, so the template is the first
   consumer that should pin the new tags and use the two fields. Not started.
   Blocker: the tags (b1). Effort M.
5. **Section f is not harvested into `TODO_LIST.md`.** Effort M (the
   docs-health HARVEST with its pre-flight).

## c) NOT STARTED

- **A core-level seam for stream exemptions.** The mechanism is preset-local;
  a consumer that mounts an SSE handler on a bare core `Service` still has to
  choose between `NoTimeout` for every route and a cut stream. Whether this
  belongs in core is a design decision (f12), not an oversight.
- **An integration E2E for the stream exemption through published tags.**
  `integration/` pins published tags only, so it waits for the release (f5).
- **A benchmark of the capture middleware.** It runs on every request of every
  preset service (three small allocations per request); the cost is unmeasured (f15).
- **A runnable godoc Example and the glossary row** for the new surface (f17, f18).
- **`docs/agents/module-details.md` sections for preset and httpx.** The file
  has sections for nine modules and none for these two, which is why their
  `AGENTS.md` bullets keep growing (f23).

## d) TOTALLY FUCKED UP!

1. **A broken intermediate commit is on origin: `11425b562`.** Its
   `preset/preset.go` lacks the realtime stream exemption, so
   `TestStreams_OutliveWriteTimeout/realtime` fails at that commit. The next
   commit, `f1212c54b`, restores the file byte-identical. Severity: a bisect
   hazard only; the tip is correct and no CI ran on the broken commit (the
   push event covered the tip alone). Root cause: my mutation proofs ran in
   the daemon-watched tree. Mitigation: none applied. Rewriting history now
   needs a force-push, which I will not do unasked. Recommendation: leave it
   and skip it when bisecting (`git bisect skip 11425b562`).
2. **My first #109 design did not exempt the dashboard stream at all.** The
   wrap-time path check evaluated an empty path. Had the test agent followed
   my weak proof literally, master would carry a green test over a broken
   fix. Severity: high, caught before release. Root cause: no registration
   order trace. Mitigation: per-request comparison (`4dbc8eee1`), born-red proof.
3. **Master's CI was red for about three hours before this session** (run
   `51079966615`, pushed 15:17: `fleet-lint` and `go-tidy-stable` failed).
   Severity: medium (the daemon's commits are ungated by design). Root cause:
   a 12:15 rewrite of `preset/uicontributors_test.go` left a dead `make` and
   `preset/go.mod` non-tidy. Which tool applied that rewrite was not
   established; `.buildflow.yml` excludes the `lotidy` migrator, so the
   documented "BuildFlow never auto-applies lo" is either wrong or another
   tool did it (f25). Mitigation: both causes fixed today.
4. **The recorder trap is fleet-wide.** Any test in the family that asserts a
   header through `httptest.ResponseRecorder.Header()` after the handler
   wrote cannot see a header set too late. httpx had two such assertions; the
   other modules were not searched (f28).

## e) WHAT WE SHOULD IMPROVE!

| #  | What is suboptimal                                                                                       | Impact                                                                 | Suggested fix                                                                                                                    |
| -- | -------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| e1 | Mutation proofs run in the live tree, where the daemon commits them                                      | One broken commit on origin today                                      | A harness that copies the module to a scratch directory first (`scripts/mutation-proof.sh`); rule: never mutate the watched tree |
| e2 | Fix first, pin later                                                                                     | A design bug lived three commits; only an agent's initiative caught it | Dispatch the pin-test task before or beside the fix, with "show it red against the unfixed code" in the prompt                   |
| e3 | `releaseWriteDeadline` logs through the global `slog` default, not the service logger                    | A wiring bug would land in the wrong log stream                        | Build the outer chain after `NewService` so it can use `svc.Logger`, or pass the logger into the capture                         |
| e4 | Per-module depth accumulates in `AGENTS.md` bullets (the preset bullet is several kilobytes on one line) | Hard to read; the 220-line cap measures the wrong thing                | Add preset, httpx and security sections to `docs/agents/module-details.md` and move the detail there                             |
| e5 | The daemon's commits reach a red tip unnoticed for hours                                                 | Three hours of red `fleet-lint` today                                  | A red-tip notification (the `next-queue` daemon or a hook), or a lint gate inside the daemon's pre-commit                        |
| e6 | Reports pile up faster than the archive ritual drains them                                               | 50 live reports, the oldest from 2026-11-26                            | A dedicated archive session (f22)                                                                                                |
| e7 | Subagent prompts carried a mutation that could not compile                                               | One wasted run                                                         | Check that every mutation compiles before dispatching it                                                                         |
| e8 | The cost of the new always-on middleware is unmeasured                                                   | Unknown per-request overhead on every preset service                   | One benchmark row in the `AGENTS.md` performance baselines                                                                       |

## f) Next things (30, ranked by impact)

| #   | Task                                                                                                                                                                                                         | Impact   | Effort | Category      |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------- | ------ | ------------- |
| f1  | Re-read CI run `51104635986` to completion (`fleet-lint`) and rerun it on any timing ghost                                                                                                                   | Critical | S      | Quality       |
| f2  | Cut httpx v0.3.1: date `httpx/CHANGELOG.md`, `scripts/pre-tag-checks.sh`, push the tag, wait for the proxy, push master                                                                                      | High     | S      | Release       |
| f3  | Cut preset v0.3.0 after the `go doc -all` API diff against v0.2.0 (expected: exactly two added config fields)                                                                                                | High     | M      | Release       |
| f4  | Re-pin `integration/` to httpx v0.3.1 and preset v0.3.0: `documentedPins`, tidy, the gosum-canonical pass                                                                                                    | High     | S      | Release       |
| f5  | Integration E2E: a preset stream outlives `WriteTimeout` through the published tags                                                                                                                          | Medium   | M      | Quality       |
| f6  | Same-train claims: `AGENTS.md` Release State and "Latest per module", the `FEATURES.md` "Shipped" intros, `docs/MODULE_INVENTORY.md` regenerated                                                             | High     | S      | Documentation |
| f7  | go-service-template: pin the new tags, adopt `HealthOptions` for critical services and `DashboardOptions` for the embedded Datastar SDK, bump its stamp, run the full dogfood probe (boot and graceful stop) | High     | M      | Feature       |
| f8  | Harvest this section into `TODO_LIST.md` with the docs-health pre-flight                                                                                                                                     | High     | M      | Documentation |
| f9  | Decide and build env switches for critical services and dashboard options, or record why not                                                                                                                 | Medium   | M      | Feature       |
| f10 | Decide whether `APPKIT_SECURITY=strict` embeds the Datastar SDK by default (CSP-safe)                                                                                                                        | Medium   | S      | Feature       |
| f11 | Decide: `DashboardOptions` under `NoDashboard` stays inert or becomes a boot rejection                                                                                                                       | Low      | S      | Design        |
| f12 | Decide: stream exemption becomes a core seam (for consumers without the preset) or stays preset-local                                                                                                        | Medium   | L      | Design        |
| f13 | Evaluate the overlap with httpx B7 `WriteDeadline` (one mechanism for a route that outlives the write timeout)                                                                                               | Low      | M      | Design        |
| f14 | Route `releaseWriteDeadline` failures to the service logger                                                                                                                                                  | Low      | S      | Quality       |
| f15 | Benchmark the capture middleware per request; record the number in the `AGENTS.md` performance baselines                                                                                                     | Low      | S      | Quality       |
| f16 | Document or cap the `WithShutdownDrain` wait inside the drain hook                                                                                                                                           | Low      | S      | Documentation |
| f17 | Runnable godoc Example for `HealthOptions` and `DashboardOptions`, compile-checked                                                                                                                           | Medium   | S      | Documentation |
| f18 | `docs/DOMAIN_LANGUAGE.md`: rows for "stream exemption" and the health options                                                                                                                                | Low      | S      | Documentation |
| f19 | `docs/CAPABILITIES.md` rows for the passthrough and the stream exemption, with the release                                                                                                                   | Low      | S      | Documentation |
| f20 | Add `git bisect skip 11425b562` to the bisect notes in `AGENTS.md` (the commit is on origin to stay)                                                                                                         | Low      | S      | Documentation |
| f21 | Add a non-zero assertion to `TestProbeLoop_StopsAtShutdown` (it proves the count stops, not that it started)                                                                                                 | Low      | S      | Quality       |
| f22 | Archive sweep: 50 live status reports, the oldest from 2026-11-26 (thresholds: 15 reports, 21 days)                                                                                                          | Medium   | L      | Cleanup       |
| f23 | `docs/agents/module-details.md`: add preset, httpx and security sections; move the long-bullet detail out of `AGENTS.md`                                                                                     | Medium   | M      | Documentation |
| f24 | `scripts/mutation-proof.sh`: a born-red harness that works on a scratch copy                                                                                                                                 | Medium   | S      | Tooling       |
| f25 | Establish which tool rewrote `preset/uicontributors_test.go` at 12:15 with a dead `make` and a non-tidy go.mod; correct the "never auto-applies lo" claim or file upstream                                   | Low      | M      | Quality       |
| f26 | A red-tip alarm for master (three hours of red `fleet-lint` unnoticed today)                                                                                                                                 | Medium   | M      | Tooling       |
| f27 | The stale LSP warnings (about twenty phantom `unused` and `golines` findings on current files): find the stale config the language server reads                                                              | Low      | S      | Tooling       |
| f28 | Search the family's tests for header assertions through `ResponseRecorder.Header()` after a write; point them at `Result().Header`                                                                           | Medium   | M      | Quality       |
| f29 | `httpxtest`: a helper that asserts a header on the recorder's snapshot, so f28 cannot recur                                                                                                                  | Low      | S      | Feature       |
| f30 | Record in the manager playbook (crush-config lessons): "pin-test task before the fix; mutations outside the watched tree"                                                                                    | Low      | S      | Documentation |

## g) Questions I cannot answer myself

1. **Release timing.** The work is green and unreleased. Do you want one train
   now (httpx v0.3.1 and preset v0.3.0, the integration re-pin, the claims,
   then the go-service-template adoption: f2 to f7), or should it wait for a
   bigger train? I did not cut a tag because a tag is cut only on request.
2. **The broken intermediate commit.** `11425b562` is on origin. My
   recommendation is to leave it (rewriting needs a force-push). Do you agree,
   or do you want it rewritten before anything builds on it?
3. **Scope of the stream exemption.** Should it become a core seam so that a
   consumer on a bare core `Service` can exempt its own streams (new surface
   on `ServiceConfig`), or stay preset-local until a consumer asks? This is an
   API decision for the framework, not something the code can tell me.

## Appendix: CI re-read

Written at 17:12 CET, before the report file existed. Run `51104635986` on
`0156d07b0`: all jobs green except the designed `ci-preflight` red;
`fleet-lint` still in progress; `art-dupl-gate`, `test (./integration)` and
`test (./cqrs)` finished green in the minutes before this line.

**Re-read at 17:18 CET, before this file was committed.** Run `51104635986`
completed at 16:12:28 UTC with 50 jobs: 48 success, `fleet-lint` among them;
one failure, the designed `ci-preflight` red; one skip, `structure-linter`
by design. The code-bearing tip `0156d07b0` is therefore green on every job
that can be green. Item f1 is closed by this line; b3 is closed with it.
