# Changelog

## [Unreleased]

### Fixed

- **`Service.Shutdown` no longer races `Service.Start`'s tail (2026-12-16).**
  `Start` read `s.serve` back without the mutex after the start hooks ran
  while `Shutdown` reaps the field under the mutex at the start of its
  drain — an explicit concurrent `Shutdown` (documented as callable from
  the moment the listener is bound) tripped the race detector and could
  nil-deref the read. The `*activeServe` is now captured in a local inside
  `Start`'s first critical section and the tail reads the local, so the
  graceful channel stays exactly the one `Shutdown` closes while the
  access is race-free. Pinned born-red by
  `TestService_Shutdown_DuringStartTail` (shutdown goroutine spawned
  before `Start` and firing after the tail read, so no happens-before
  edge covers the pair); observed as the `-race` failure in
  company-master-data's drain E2E.

### Changed

- **The README leads with `preset`, and the root module has a name (2026-12-23).**
  The Quick start is a complete `preset.New` program now (dashboard,
  sd_notify, error pages, `/version`, route registry); the bare
  `appkit.NewService` tour that used to be the front door follows as the
  second way. The root module is the **lifecycle module** in prose (package
  `appkit`, import path `github.com/larsartmann/go-appkit`, bare `vX.Y.Z`
  tags); "core" is retired as its name everywhere but in history.

## [0.14.0] - 2026-12-07

Module changes live in their module CHANGELOGs (the 2026-11-13 split-brain
resolution: the `cqrs` deployment bullet moved to `cqrs/CHANGELOG.md`).

### Added

- **Metrics aggregates-only mode (2026-11-29, closes #60).**
  `MetricsConfig.AggregatesOnly: true` keeps the stable series names and
  drops the `method`/`route` labels, folding the status into
  `status_class="2xx"` — one series per class, so a privacy-sensitive or
  tenant-facing deployment can expose `/metrics` without publishing route
  topology or traffic shape. Default exposition is byte-identical. Pinned by
  `TestMetrics_AggregatesOnly`.
- **Route registry seam + opt-in endpoint listing (H8 answered, 2026-11-27).**
  The core service now owns a `httputil/endpoints` registry:
  `Service.Handle` / `Service.HandleFunc` mount a route on the mux AND record
  it in one declaration, the framework's own routes (health family, metrics,
  version) go through the same seam, and `ServiceConfig.Endpoints` mounts
  `GET /endpoints`: the live route table, JSON for API clients or an HTML
  table for browsers, so it can never drift from what the service serves.
  The listing is opt-in and authentication is mandatory by default (Basic
  Auth, the service's own `Guard`, or an explicit `AllowUnauthenticated`)
  because it IS the route topology. `Service.Routes` exposes the registry
  (`Routes()` returns the recorded rows, listing enabled or not). New
  dependency: `github.com/larsartmann/httputil/endpoints v0.1.0`
  (stdlib-only). New codes: `appkit.route_rejected` on the Rejection
  `Handle`/`HandleFunc` return for a pattern the mux refused, and
  `appkit.endpoints_config_invalid`. Pinned by `endpoints_test.go` (5 tests:
  listing content including the framework routes, negotiation, the raw-mux
  caveat) and `endpoints_wiring_test.go` (8 tests: Basic Auth, `Guard`, custom path,
  construction rejections, and a static guard that no core route bypasses the seam).

### Changed

- Dependency sweep: `httputil` v1.8.0 → v1.9.0 (`go-etag/entitytag` +
  `go-etag/server` v0.6.2 indirect).
- **A rejected framework route is a construction error, not a panic.**
  `NewService` used to let `http.ServeMux` panic on a malformed
  `Metrics.Path`; the registry translates the mux's panic into an error, so
  `NewService` now returns a Rejection (`appkit.route_rejected`) naming the
  pattern. No behavior change for valid configurations (pinned by
  `TestMetrics_MalformedPathRejectedAtConstruction`).
- The metrics Basic Auth guard moved behind a shared `basicAuth` helper that
  the endpoint listing reuses (realm `metrics` unchanged; the listing answers
  `Basic realm="endpoints"`).

## [0.13.1] - 2026-11-24

Patch re-tag with zero API delta: the core module differs from v0.13.0 by
exactly one line, its `go` directive (verified 2026-11-27 with
`git diff v0.13.0 v0.13.1 -- go.mod '*.go' ':!*/**'`: no Go source moved).
The lint-stack entry below had been in the tree since 2026-11-14 and is
therefore already part of v0.13.0; it was recorded after that tag.

### Changed

- Go directive lowered to the published floor `go 1.27` (was `go 1.27.4`):
  the 2026-11-22 owner reset makes the core module carry the repo's
  published floor; `go mod tidy` is the authority for each module's exact
  value (satellites settle at their dependency-forced minimums, 1.27.2–1.27.4,
  until the family re-tags — policy record:
  docs/planning/2026-11-23_go-directive-floor-policy.md). The patched
  go1.27.4 toolchain keeps riding the GOTOOLCHAIN build belts (GO-2026-6859/
  6809/6617 clearance now lives there, not in the directive). This is the
  reason for the re-tag: v0.13.0 carried `go 1.27.4` and forced every
  consumer's directive up on tidy.

- Repo-level CI lint stack raised to v2.15.0 (`golangci-lint@v2.15.0`), with the errorfamily `wrapcheck` exemption added to the root `.golangci.yml` (`- go-error-family.` import-path sig — the fleet convention; v2.15's signature-based wrapcheck otherwise flags errorfamily constructors as unwrapped externals). Verified green locally with the v2.15.0 binary on the root module and 13 sub-modules; the `integration` module's lint invocation fails on its go.work pattern shape independent of this change (pre-existing).

## [0.13.0] - 2026-11-21

### Added

- **Listener-injection seam: `ServiceConfig.Listener net.Listener`.** Supply a
  pre-bound listener and the service serves it instead of binding `Addr` —
  unix-socket IPC daemons, systemd socket activation, any listener from
  another source. Ownership transfers at `Start` (every synchronous failure
  path and graceful shutdown close it, exactly like a self-bound listener);
  one serve per listener (single-serve ownership carried over — a restart
  needs a FRESH listener); `Addr()` reports the listener's own address; the
  `server.listen_failed` / `server.config_invalid` classifications and the
  six shutdown phase lines are unchanged. Demand: the SAME missing seam
  named by two independent adoption reviews (go-compliance, nsfw-classifier).
  Design note: `docs/planning/2026-11-21_listener-injection-seam-design-note.md`;
  pinned by `listener_test.go` + the integration unix-socket E2E through this
  published tag.
- **Log-handler seam: `ServiceConfig.LogHandler slog.Handler`.** Supply any
  `slog.Handler` and the service (and the default-stack Logging middleware)
  emits every line through it; `LogLevel`/`LogFormat` are ignored in that
  mode; the grep-able shutdown-line contract holds for ANY handler (pinned:
  `loghandler_test.go`). The fleet log-lane decision this seam serves is
  option 3 (flex) pending the owner census trigger:
  `docs/planning/2026-11-21_fleet-log-lane-owner-memo.md`.
- Adoption surfaces (README): the "Start here" preset-first section, the
  one-line-wins table, the runnable verify-recipes block, and the fleet
  default claim — the SUPERB v17 default-onramp leg.

### Changed

- Docs: `docs/CAPABILITIES.md` (per-capability map: module → replaces your
  hand-rolled X → dep surface → since-version) and `docs/MODULE_INVENTORY.md`
  (generated origin-truth tag index, `scripts/module-inventory.sh`, wired
  into pre-tag-checks as `check-module-inventory.sh` — SUPERB v17 T11/T21).
- The drift-tax ritual joined the Release Ritual as step 7 (lockstep-tag
  notice, `[Unreleased]` loudness, post-push inventory regen — SUPERB v17
  T20).

## [0.12.0] - 2026-11-07

### Changed

- Architecture: `Service` now composes on `httputil.Server` (the
  composition-spike plan-of-record, `NewServerListener` seam). The public
  API, bind-error contract (`server.listen_failed`, synchronous),
  `Addr()`/`Running()` lifecycle views, and the six
  `shutdown phase complete` lines are unchanged; appkit keeps the bind and
  delegates only the server loop. Fresh `httputil.Server` per `Start`
  (upstream single-serve ownership): a full shutdown no longer poisons a
  restart — serving again works (pinned). Behavior notes: (a) configs the
  delegated server rejects (e.g. `ReadHeaderTimeout > ReadTimeout > 0`,
  previously applied independently by the stdlib) now fail `Start` with a
  `server.config_invalid` Rejection; (b) a deadline-less shutdown context
  (`Close()`) now inherits `ShutdownTimeout` as its bound — the SAME config
  field `Run` already used for its deadline, one source of truth.

### Added

- Tests: `delegatedserver_test.go` pins the delegated semantics —
  construction-rejection surfaces before any lifecycle state,
  restart-after-full-shutdown serves again, and `serverConfig` maps every
  timeout with the `NoTimeout` sentinel and the single-source
  `ShutdownTimeout`.

## [0.11.0] - 2026-11-07

### Changed

- Toolchain: floor train go 1.27.2 → 1.27.3 across all 14 go.mods +
  go.work (clears stdlib GO-2026-6809 `crypto/x509`; zero called
  dependency findings on the post-bump govulncheck spot-checks). The 13
  satellite `.golangci.yml` pins moved to 1.27.3, the integration
  `documentedGoDirective` fixture + workspace-guard message were
  re-pointed, and every living-doc `GOTOOLCHAIN=go1.27.2` prefix +
  script pin (`example-smoke.sh`, `check-workspace-charter.sh`)
  followed. Machine default verified at go1.27.2 with `GOTOOLCHAIN=auto`.
- Runtime: `runHooks` now classifies hook failures with
  `errorfamily.WrapOnce` — a hook that already returns an errorfamily error
  keeps its own family and code (no re-wrap nesting under the phase code);
  foreign errors still gain the phase code, and every failure carries its
  `hook_index` in the error context (error-family adoption batch, audit F3).

### Added

- Tests: `hookclassification_test.go` pins the WrapOnce contract via
  `errorfamilytest` asserts (root's first) — classified hook errors keep
  their code, foreign ones get the phase code, both carry `hook_index`.
- Docs: README gains the `RegisterClassifications()` fleet-default recipe
  (Error handling section) and the Server-Timing handler-phase recipe
  (sub-metrics beyond `total`; snippet scratch-compiled — the package name
  is `servertiming`); `example/main.go` calls `RegisterClassifications()`
  at boot.

## [0.10.0] - 2026-11-06

### Added

- Fleet-default error classifications: `appkit.RegisterClassifications()` installs the stdlib
  defaults (context deadline→Transient, cancellation→Rejection, sql/os per go-error-family's
  rationale table) plus `*http.MaxBytesError`→Rejection into the default registry, so oversize
  bodies (security.BodyLimit / httputil.MaxBodySize contract) map to the 400 family at
  `Classify`/`HTTPStatus` boundaries instead of the fail-open Transient default. Idempotent;
  deliberately NOT auto-called on import or NewService — registries are process-global state,
  and a library must not mutate global state as a side effect. Call once at boot.
- Server-Timing on the default stack (family composition, owner ruling
  2026-11-03): `servertiming.ServerTimingMiddleware()` from the family's
  `httputil/server_timing` v1.0.3 now sits OUTERMOST in the default chain
  (`ServerTiming → Recovery → RequestID → Logging → [Timeout] →
  SecurityHeaders`), so its auto-recorded `total` covers the full downstream
  chain, recovery included. The header is stamped when the response commits,
  so SSE services (`WriteTimeout: NoTimeout`) are unaffected; handlers record
  sub-phases via the request-context collector BEFORE their first write
  (`servertiming.MeasureServerTiming(r.Context(), "db")` — post-commit metrics
  miss the header, which is why the framework records no phase of its own).
  Replacing `Config.Middlewares` removes it exactly like every other default
  middleware; zero new config surface. Direct require added to `go.mod`
  (the module already rode every go.sum via httputil's test chain).
- testkit: `HTTPGetURL`/`HTTPGetContext` (noctx-compliant GET helpers that
  fatal with the URL in the message), `WaitForRunning`/`WaitForRunningWithin`
  (listener-up poll), and `FreeAddr` (the rebind-verified ephemeral-port
  reserve: issued-registry + second-moment rebind probe, migrated from the
  integration module where it closed the 2026-10-24 runner EADDRINUSE
  class). Folded the five near-identical per-module context-GET helpers the
  2026-11-02 inventory found. Root `appkit_test` tests migrated this train;
  the in-package (`package appkit`) whitebox helpers stay local — an
  in-package test file cannot import testkit (import cycle), and satellite
  + integration migrations ride their next core trains (hermetic proxy
  resolution cannot see unreleased API; the integration pin charter forbids
  unreleased pins by design).
- CI: `art-dupl-gate` job — the standing clone-regression gate
  (`scripts/check-art-dupl.sh` + committed baseline) now also runs on
  every push. art-dupl is a public module, so the job needs no SSH key
  and does not ride ci-preflight. The install is pinned to the
  baseline-verified commit
  (`v0.9.1-0.20261017225421-93432fd910fb`): the `v0.9.0` tag build lags
  two commits and false-flags all nine baseline groups as new
  (clean-runner-verified before wiring). Re-baselining must keep that
  pin in lockstep with the local binary.

### Fixed

- `scripts/check-gosum-canonical.sh` no longer leaks its throwaway
  module-cache scratch dirs into /tmp on green runs: the EXIT trap now
  removes them (with `chmod -R u+w` first — go extracts cache entries
  0444/0555, so plain `rm -rf` fails) and only KEEPS them, with a
  pointer, when a run failed so the disagreeing hash stays inspectable.
- `README.md` Development section: the toolchain paragraph said go.mod
  pins `go 1.27.1` — stale since the 2026-10-12 floor train; now states
  the real 1.27.2 floor, and documents `scripts/verify-all.sh` with its
  `--quiet[=LOADMAX]` gate for shared machines.
- `AGENTS.md` claimed go-structure-linter is "public + tagged" — the
  repo is PRIVATE (gh visibility + proxy 404, calibrated against a
  public family module). The private repo is exactly why the CI
  structure-linter leg rides ci-preflight; the text now says so.
- `scripts/check-art-dupl.sh` header still pointed re-baselining at the
  `.gitignore`-eaten `docs/reports/dupl/` path; now points at `scripts/`
  (the move itself landed 2026-10-19 — this closes the leftover).

## [0.9.0] - 2026-10-12

### Added

- `testkit.NewService(tb, cfg)` — the config-taking service constructor
  with test-safe defaults, fixing the 5s-per-test teardown trap (#26):
  `Serve`'s cleanup runs the service's full `Shutdown`, which waits out
  the service's `DrainDelay` — the production default is 5s, and because
  `Serve` takes an already-built service, a test could only escape it by
  knowing to set `NoDrainDelay` before construction. `NewService`
  neutralizes the two production-safe-but-test-hostile defaults: `Addr`
  left unset or at the production default becomes `127.0.0.1:0` (ephemeral
  loopback port — the production `:8080` collides across parallel test
  binaries), and `DrainDelay` left unset or at the production default
  becomes `NoDrainDelay`. Explicitly-set values always win (drain-window
  tests keep their custom delay), and invalid config fails `tb` instead of
  returning an error every test hand-rolled. `Serve`'s doc comment now
  names the teardown cost and both escape hatches.

### Changed

- Go directive 1.27.1 → 1.27.2 (repo-wide floor train: cqrs-htmx
  v4.14.0 requires ≥1.27.2; the bump also clears stdlib GO-2026-6617).

## [0.8.0] - 2026-10-07

### Added

- `ServiceConfig.StartHooks` (`[]Hook`) — the post-listen startup seam the
  2026-10-01 go-daemon/go-aichat research identified as the prerequisite for
  systemd integration. Hooks run once, in order, inside `Start` AFTER the
  listener binds but BEFORE serving begins: `Addr()`/`Running()` already
  observe the listener inside them (the startup mirror of the drain-window
  contract, where `Addr()` is nil inside `DrainHooks`). Hooks receive
  `context.Background` — `Start` is context-free by API design. Every hook
  runs even when an earlier one fails (identical to `DrainHooks`/
  `ShutdownHooks` semantics); errors are joined, wrapped under the
  `server.start_hook_failed` code, and FAIL the start: the listener is
  closed again and the service never serves. Success emits a
  `startup phase complete` log line (`phase=start_hooks` + duration),
  mirroring the shutdown phase-log contract. Additions-only API diff.
  Unlocked the opt-in `systemd` module (sd_notify READY/STOPPING +
  watchdog) as a sibling module.

## [0.7.0] - 2026-09-29

### Added

- `appkit.Hook` — a type ALIAS for `func(context.Context) error` naming the
  element type of `DrainHooks`/`ShutdownHooks` (`[]Hook` in the config).
  Deliberately an alias, not a definition: existing
  `[]func(context.Context) error` literals and variables keep compiling
  unchanged; a hard definition would break every consumer's slice literal
  for zero behavioral gain (revisit at the v1 API review).
- `testkit.DrainWindowProbe` — a drain hook that observes the drain window
  from inside it (GETs a readiness path and records the observed status),
  replacing the hand-rolled "ready is 503 while /ping still answers"
  assertion. Covered by `testkit`'s own test.

### Changed

- 2026-10-06 dependency sweep (manual `go get` + sequential per-module
  `GOWORK=off go mod tidy`; `buildflow update` is frozen for workspaces —
  BuildFlow#32). Fleet pins moved to the 2026-10-05/06 published waves:
  go-cqrs-lite (cqrs module: 24 requires incl. command/event v4.13.1,
  id v4.7.1, metaengine v4.16.1), templ-components family v1.20.1
  (docs/errorpages/health — heals the v1.20.0 zero-pseudo poison),
  catalog v4.7.1 (docs; v4.6.1's generated templ does not compile against
  templ-components v1.20.1), go-health v0.5.0 (health +
  flightrecorderhealth + integration legs), go-sse/sseparse v0.2.1
  (realtime, integration), cqrs-htmx v4.13.1 + httputil v1.4.1 +
  go-sse v0.6.2 (integration charter pins; documentedPins re-aligned).
  Released as cqrs 0.6.1, docs 0.3.2, errorpages 0.1.1,
  flightrecorderhealth 0.1.6, health 0.1.5, realtime 0.1.3; core, otel
  and systemd ride their pending content trains (v0.8.0 / v0.2.0 /
  v0.1.0 — systemd still carries the dev replace). All 13 modules:
  build + test + race green, check-pin-drift OK, integration suite OK
  on the new pins.

- `metricsCollector` series keys are a typed `seriesKey` struct
  (method/route/status) instead of a `|`-joined string that every scrape
  re-parsed with `SplitN`. Exposition order and the exported metric names
  are unchanged.
- `example` honors `PORT` (dev machines often have 8080 occupied; same
  convention as the otel example). Default stays `:8080`.
- Tests: `errors.Join` message shape for multi-hook failures is pinned
  (newline-separated, one line per hook; each sentinel reachable via
  `errors.Is` through the Infrastructure wrapper).

## [0.6.0] - 2026-09-29

### Added

- `testkit.TestServer.Shutdown`: stop the harness service at call time —
  the stop sequence (server-error drain + goroutine-baseline assertion)
  runs once through a `sync.Once` shared with the `t.Cleanup`, so tests
  that assert post-shutdown behavior no longer pay a second shutdown wait
  in cleanup. Idempotent; later calls return nil.
- Tests pinning the hook error-code contract:
  `server.drain_hook_failed` / `server.shutdown_hook_failed` are now
  asserted via `errorfamily.Code` (renaming either is a breaking change,
  and a test now says so), plus a test pinning that a failing hook never
  stops the remaining hooks (all run, errors joined). The codes were
  previously documented but untested — a refactor could have renamed them
  silently.

### Changed

- Bumped `httputil` v1.2.0 → v1.4.0 (family alignment with the
  integration module's published pin; also resolves the workspace-mode
  ambiguous-import between `go-etag` root ≤v0.5.0 — which still shipped
  the `server` package — and the split `go-etag/server` module that
  httputil v1.4.0 imports).
- Go directive 1.26.7 → 1.27.1 (repo-wide toolchain unification;
  language floor only — zero API delta, `go doc -all` diff vs v0.5.1 is
  the testkit addition above and nothing else).
- Internal refactor: the drain-hook and shutdown-hook runners (identical
  except hooks slice + error code) share one `runHooks` helper; error
  codes pass through byte-identical. Behavior-neutral.
- Internal refactor: `sortedRoutes` collects sorted map keys via
  `slices.Sorted(maps.Keys(...))` instead of a hand-rolled collect + sort;
  returns nil (not an empty non-nil slice) for empty maps — safe for all
  callers (range-only). Behavior-neutral otherwise.

## [0.5.1] - 2026-09-17

### Fixed

- `Service.Addr` and `Service.Running` godoc now state the full lifecycle
  contract: the listener is reaped at the START of `Shutdown` (before the
  drain hooks run), so both accessors flip to nil/false for the whole
  drain window — capture the base URL before calling `Shutdown`. The
  behavior itself is unchanged (it was always this; the composition-
  contract suite pins it) — only the documentation lied. Doc-only
  release: `go doc -all` diff vs v0.5.0 is the two comment blocks, zero
  API delta.

## [0.5.0] - 2026-09-17

### Added

- Opt-in Prometheus metrics surface (`ServiceConfig.Metrics`): a
  dependency-free text exposition at `GET /metrics` (default) with the
  stable-contract metric names `appkit_http_request_duration_seconds`
  (histogram by method/route/status), `appkit_http_responses_total`,
  `appkit_http_requests_in_flight`, and `appkit_build_info` (version label).
  Route labels use the ServeMux pattern (cardinality-bounded; unmatched
  paths collapse to `unmatched`), and Basic Auth is mandatory by default —
  an unauthenticated configuration is a construction Rejection unless
  `AllowUnauthenticated` is set explicitly. See README "Metrics" for the
  OTEL `_ratio` exporter trap.
- `ServiceConfig.Version` + `GET /version` (JSON): the F5 build-info
  battery. Also labels `appkit_build_info`.
- `testkit` sub-package (`github.com/larsartmann/go-appkit/testkit`):
  `testkit.Serve(t, svc)` starts the REAL service (full middleware chain —
  the raw-mux `httptest.NewServer(svc.Mux)` trap is encoded as API) and
  registers teardown with a goroutine-baseline leak assert.

- Shutdown phase logging: every phase of `Service.Shutdown` emits one INFO
  line ("shutdown phase complete" carrying the phase name and its duration) —
  `ready_flip`, `drain_hooks`, `drain_wait` (or a `shutdown phase skipped`
  line when `NoDrainDelay` is set), `listener_close`, `shutdown_hooks` —
  followed by a "graceful shutdown complete" line with the total duration and
  the joined `result` (`ok`/`error`), so deploys are diagnosable from logs
  alone. A service that never started still logs nothing and runs no hooks.
- README: the JSON v2 build note now warns that gopls running without
  `GOEXPERIMENT=jsonv2` (older-toolchain setups) reports FALSE `string
  literal not terminated` diagnostics on files importing `encoding/json/v2`,
  and the graceful drain sequence documents the hook phases plus the
  per-phase log lines.

### Changed

- Bumped `go-error-family` v0.10.0 → v0.10.1 (docs/CI-only release
  upstream: zero code changes; readme/licensing/CI work). Hygiene pin — no
  consumer-visible behavior change.

## [0.4.0] - 2026-09-04

### Added

- `ServiceConfig.OuterMiddlewares`: middlewares that wrap the entire chain —
  including the default stack or a configured `Middlewares` replacement — and
  run outermost, before Recovery. The hook point instrumentation (OpenTelemetry
  tracing, see the new `otel` module) needs to observe the full request
  lifetime and seed context for everything downstream.
- `ServiceConfig.ShutdownHooks`: run once, in order, after the server shut
  down and released its connections; errors are joined and classified as
  infrastructure failures. The canonical use is flushing telemetry providers
  so their spans cover the final in-flight requests. A service that never
  started does not run its hooks.
- `ServiceConfig.DrainHooks`: run once, in order, at the start of the
  shutdown drain — after the ready probe flips to false but before the drain
  wait and listener close. The hook point the `health` module needs to flip
  mounted go-health readiness surfaces in lockstep with the framework's own
  probe, so every readiness endpoint reports 503 for the whole drain window;
  errors are joined with the shutdown result. A service that never started
  does not run its hooks.
- `NoDrainDelay` sentinel: skips the drain wait in `Shutdown`. Zero is not
  "no delay" — it applies the 5s default — so tests previously paid 5s per
  shutdown; `NoDrainDelay` is the explicit opt-out (the ready probe still
  flips immediately). The core test suite now uses it throughout.
- `otel` module (package `otel`, import alias `appkitotel`): opt-in
  OpenTelemetry support — provider `Setup`, an `otelhttp` middleware bridge
  (spans + semantic-convention metrics + W3C propagation, health endpoints
  filtered by default), HTTP histogram views, and slog trace correlation
  (`TraceHandler`). No core dependency: works on any `http.Handler`.
- `health` module (package `health`, import alias `appkithealth`): bridges
  go-health (three-probe checks with critical/non-critical classification,
  background caching, startup latch, shutdown awareness) and the
  go-health-dashboard real-time UI (SSE, trend, Prometheus, webhooks) into
  appkit services. `NewProbe` for injector-free checks, `New`/`Mount` for
  mux wiring, `Drain`/`Shutdown` wired via `DrainHooks`/`ShutdownHooks`. No
  core dependency; requires `GOEXPERIMENT=jsonv2`.

### Fixed

- Resolved all golangci-lint findings (exhaustruct, gochecknoinits, noctx, noinlineerr, wrapcheck, varnamelen): context-aware `net.ListenConfig`/`NewRequestWithContext` in code and tests, removed the httpspec `init()` workaround, justified nolint directives on deliberate zero-value structs, depguard allowlist now covers the module family.

## [0.3.0] - 2026-08-16

> Minor bump: two new opt-in APIs (`NoTimeout`, `ServiceConfig.ReadyCheck`); no
> breaking changes. This is the release the cqrs-htmx `setup` adoption (ADR-001)
> waits on.

### Added

- `NoTimeout` sentinel and opt-out for `ReadTimeout`/`WriteTimeout`: assign
  `appkit.NoTimeout` to disable the deadline (server field and the default
  stack's Timeout middleware) for long-lived responses such as SSE streams.
  `ReadHeaderTimeout`/`IdleTimeout` reaping stays enabled.
- `ServiceConfig.ReadyCheck`: optional gate consulted by `/health/ready` in addition to
  the drain probe — e.g. `cqrs.EventService.ReadyCheck` keeps readiness 503 until
  projections are live.

### Changed

- `Shutdown` derives its timeout context from the caller's context via
  `context.WithoutCancel`, so context values (tracing, logger) survive into the
  shutdown sequence. Behavior is otherwise unchanged.
- Tests build requests with `NewRequestWithContext` throughout (noctx hygiene).

## [0.2.0] - 2026-07-26

> Reconstructed after the fact: the tag was cut without a changelog section.
> The former "Unreleased" items below 0.1.0 (ctx on `OpenSQLite`, `Server.Shutdown`
> wrapping, etc.) were superseded by this rewrite — every `Server`-era API was removed.

### Changed — complete rewrite as a service framework

- `Server` → `Service`: owns `http.Server` + `net.Listener` (`Addr() net.Addr`), the
  service mux (`svc.Mux`), and the logger (`svc.Logger`).
- Middleware via [httputil](https://github.com/LarsArtmann/httputil): Recovery →
  RequestID → Logging → Timeout → SecurityHeaders, replaceable (`Middlewares`) or
  extendable (`ExtraMiddlewares`).
- Logging via [charmbracelet/log](https://github.com/charmbracelet/log) (`InitLogger`,
  `LogLevel`, `LogFormat`); the logger doubles as an `slog.Handler`.
- Health endpoints `/health`, `/health/live`, `/health/ready` with a drain-aware
  readiness probe (`RegisterHealth: *bool` to opt out).
- Graceful drain sequence: ready probe flips 503 → `DrainDelay` → `server.Shutdown`;
  `Shutdown` is idempotent.
- Errors classified via [go-error-family](https://github.com/LarsArtmann/go-error-family);
  `HTTPStatus` and `LogError` re-exported.
- Repository split into independently versioned modules: `cqrs` (go-cqrs-lite
  integration) and `docs` (catalog/docserver auto-documentation).

## [0.1.0] - 2026-06-12

### Added

- `Server` with configurable timeouts and a `/health` endpoint.
- `DefaultHealthHandler` and `NewHealthHandler` helpers.
- `WaitForSignal` for graceful shutdown on SIGINT/SIGTERM.
- `InitLogger` for structured JSON/text logging.
- `OpenSQLite` for SQLite connections with WAL-mode pragmas.
