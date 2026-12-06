## [0.4.0] - 2026-12-07

### Added

- `WithStrictReadiness(path)` mounts a second readiness surface beside the
  graded one: it answers 503 when ANY check is not passing, non-critical
  checks included, while the graded `/readyz` and the dashboard keep their
  lenient view (a non-critical failure stays a warn there). One probe, two
  gradings, for load balancers that must not route to a partially degraded
  instance. The body is go-health's own; only the status line is regraded.
  Pinned by `TestWithStrictReadiness_RegradesNonCriticalFailures` and
  `TestWithStrictReadiness_PassesWhenEveryCheckPasses`.

### Fixed

- The dashboard-less mount no longer asks go-health for a build-version
  endpoint. `New`/`Mount` defaulted to `health.DefaultRoutes()`, which since
  go-health v0.9 also mounts `GET /version` and panics at registration on a
  probe without a `WithVersion` stamp — so any consumer whose graph picked up
  go-health >= v0.9 (MVS, via a newer go-health-dashboard) crashed at boot on
  the plain probe mount (`health: Routes.Version mounts the build-version
  endpoint, but the probe has no build stamp`). The default is now the
  conventional probe paths with `Version` cleared; an explicit
  `WithProbeRoutes` carrying a `Version` route keeps go-health's
  honest-or-nothing contract (served on a stamped probe, boot-time panic on
  an unstamped one). No API change. Pinned by
  `TestMount_ProbeOnlyRegistersKubeletRoutes` and
  `TestMount_ExplicitVersionRouteKeepsGoHealthContract`.

### Changed

- Dependency sweep: `go-health` v0.8.1 → v0.10.0, `go-health-dashboard`
  v0.12.2 → v0.13.3 (templ-components v1.27.2, a-h/templ v0.3.1100).
- The sweep brings go-health v0.10.0's breaking `DefaultRoutes()` with it:
  probe routes are method-qualified now (`GET /healthz`, `GET /readyz`,
  `GET /startupz`) — HEAD still matches, other methods answer 405.

## [0.3.2] - 2026-11-07

### Added

- `LICENSE`: the module root was the only released one without the
  proprietary license file every sibling module carries, so license
  scanners read it as unknown. File-only change (no code, no go.mod);
  it ships with the next health tag — v0.3.1 was already published when
  the gap was found.

### Changed

- Toolchain: floor train go 1.27.2 → 1.27.3 (go.mod directive; repo-wide
  stdlib-vuln clearance train).

### Fixed

- Nothing yet.

## [0.3.1] - 2026-11-06

The dependency-alignment release, cut so consumers can pin a real tag
instead of a pseudo-version (go-appkit#54): no library API change —
`NewProbe`, `New`, `Mount`, and `Mounted` keep byte-identical signatures.
What moves is the stack underneath the mounted dashboard and the error
classifications reaching your handlers.

### Changed

- Dependency sweep to the fleet's current pins: `go-health-dashboard`
  v0.10.2 → v0.12.2 (rendered dashboard markup gains templ-components
  v1.24.0's accessibility `role="region"` scroll wrappers; the CSV/export
  wire surfaces stay byte-identical), `go-error-family` v0.11.0 → v0.12.0,
  `templ-components` v1.21.0 → v1.26.0, `httputil` v1.5.0 → v1.8.0.
- Runtime: adopted `samber/lo` (v1.53.0, direct require) for `NewProbe`'s
  map-to-map conversion (`lo.MapEntries`) — owner-authorized runtime-lo
  gate exercised 2026-11-02; behavior identical (the linter's original
  SliceToMap suggestion misread the site: it converts a MAP, not a slice).
- `Mounted.setStarted` godoc now cross-links the drain-latch note on
  `Shutdown`: a `false` write unwedges a failed `Start` (the surface stays
  restartable) but does NOT clear the probe's 503 drain latch — only a fresh
  probe and `Mounted` heal it.

### Fixed

- Nothing yet.

## [0.3.0] - 2026-10-27

### Changed

- go-health v0.8.1 (v0.8.0's CI run was red on an unrelated tooling
  breakage; v0.8.1 is the same library content with the gate fixed). Two
  upstream behavior changes reach this bridge, both now pinned here:
  - **A recovered panic fails closed.** A non-critical check that panics
    rolls the probe up to `fail` (readiness 503) instead of `warn` (200).
    Panic isolation itself is unchanged: the panicking check reports its own
    `fail` and sibling checks still report. `TestNewProbe_PanicIsolatedPerCheck`
    and `ExampleNewProbe_panickingCheck` asserted the old warn verdict and
    stayed green only because v0.5.1 graded it that way; both are updated.
  - **`WithHealthRecorder` on the function path now fails at boot** with
    `health.ErrRecorderNotApplicable` instead of being silently dropped.
    A `flightrecorderhealth.Trigger` passed to `NewProbe` used to capture
    zero traces with no error; it now refuses to start. The `NewProbe`
    godoc and the package doc's trace-capture section say which constructor
    to use instead, and `TestNewProbe_RecorderOptionFailsAtBoot` pins it.

### Verified

- Post-v0.2.0 evidence pass (2026-10-12): `FuzzNewProbe_PanicIsolation`
  ran a 20s session — 2.65M execs, zero panics escaped, no corpus written.
  `BenchmarkNewProbe_Batch_{N1,N5,N20}` pre/post NewChecks (v0.1.5 tag vs
  working tree, benchstat n=6): N1/N5 statistically flat; N20 +9ns/op
  (+34% relative, p=0.002) — the per-check duration bookkeeping,
  noise-level in absolute terms on the no-op batch harness.

## [0.2.0] - 2026-10-12

### Changed

- `NewProbe` now forwards to go-health v0.5.1's `NewChecks` instead of a
  hand-rolled batch through `NewWithHealthCheck`, closing the per-check
  metadata gap (#25): every served response now carries per-check
  `duration_ns` (previously always omitted on this path — dashboards
  rendering durations light up without wiring changes), and a check that
  ignores its context is abandoned at the batch deadline with a fail-closed
  error naming it (previously such a check hung the whole batch — one wedged
  dependency could stall every readiness answer past the timeout).
  Status grading is unchanged (critical failure → fail, non-critical →
  warn). Behavior deltas from the upstream runner: a recovered panic now
  reports `health: check panicked: ...` (errors.Is-matchable via go-health's
  `ErrCheckPanicked`) instead of this wrapper's errorfamily-coded message,
  and a nil `CheckFunc` in the map fails closed as `health: check is nil`
  instead of as a recovered panic. Callers needing self-managed timings can
  use go-health's `NewWithDetailedCheck` directly — it composes with this
  package unchanged.

### Changed

- Go directive 1.27.1 → 1.27.2 (repo-wide floor train; clears stdlib
  GO-2026-6617); go-health v0.5.0 → v0.5.1 (carries `NewChecks`) and
  go-health-dashboard v0.10.1 → v0.10.2 swept on the same train.

## [0.1.5] - 2026-10-06

### Changed

- Bumped go-health v0.4.1 → v0.5.0 and the templ-components family v1.19.4 → v1.20.1 (root/datastar/htmx/icons/utils). Dependency-only.

# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [0.1.4] - 2026-09-29

### Added

- `example -hardened`: the demo now composes the hardened-posture dashboard
  (DashboardHardenedPreset) behind a strict `security.BuildCSP` middleware
  with a per-request nonce — the exact composition the integration module's
  hardened-dashboard test pins, runnable with
  `go run ./example -hardened`. Example-only: pulls the security module in
  as an example dependency (the library surface stays security-free).

### Changed

- Dependency sweep (2026-09-29): go-health v0.2.0 → v0.4.1,
  go-health-dashboard v0.9.0 → v0.10.1. The go-health v0.3.0 evaluation
  backlog item is overtaken by this bump: the module suite (incl. the
  probe/recorder paths and the F1 injector example) passes unchanged on
  v0.4.1. Behavior change absorbed: none observed in the wrapped surface
  (NewProbe, Mounted lifecycle, DashboardHardenedPreset all green).

## [0.1.3] - 2026-09-29

### Fixed

- The `DashboardHardenedPreset` usage example in the godoc passed
  `security.NonceFromContext` (context-based) directly as the request-based
  extractor; the signatures do not match. The example now shows the
  one-line request→context bridge lambda (caught by composing the preset in
  the integration module's hardened-dashboard test).

### Changed

- Internal refactor: the three identical mutex-guarded `started = false`
  flips (failed probe Start / failed dashboard Start / Shutdown) share one
  `setStarted` helper; the "started is only mutated under the mutex"
  invariant now lives in exactly one place. Behavior-neutral.
- Go directive 1.26.7 → 1.27.1 (repo-wide toolchain unification; the
  `go doc -all` diff vs v0.1.2 is godoc-only).

## [0.1.2] - 2026-09-20

### Added

- `DashboardHardenedPreset(basePath, nonceFn)` — bundles the
  hardened-posture dashboard options (everything under basePath, the
  dashboard's per-request CSP nonce extracted with `nonceFn`). Pair it
  with a nonce-carrying Content-Security-Policy built by the security
  module's `BuildCSP`; the CSP middleware lives OUTSIDE this module (rate
  limiting and security headers belong in the chain in front of the mux —
  the health module stays core-free by decision).
- Docs: the `NewProbe` godoc now leads with an explicit warning that
  `WithHealthRecorder` is silently dropped on the injector-free path
  (go-health's `NewWithHealthCheck` nils the recorder — the flagship
  trace-capture wiring vanishes with zero feedback) and points to the
  working injector path. The runnable
  `ExampleNewProbe_recorderViaInjector` output-pins the guarantee:
  through `health.New` over a samber/do injector, the recorder sees every
  batch. The package doc gains a "Trace capture on health batches"
  section with the `frhealth.Register` + `NewTrigger` + `health.New`
  composition (snippet compile-checked in a scratch module against
  published tags).

### Changed

- Bumped `go-health` v0.1.3 → v0.2.0 (per-check observability metadata
  the dashboard renders; `HealthRecorder`'s interface is unchanged —
  verified in both module sources) and `go-health-dashboard` v0.8.1 →
  v0.9.0 (display-only per-check observability release; JSON and webhook
  wire contracts untouched). Example dependency `go-appkit` core
  v0.4.0 → v0.5.1. `samber/do/v2` moves to a direct require —
  example/test-only import; the module API stays injector-free.
- API delta vs v0.1.1 is additions-only (one new function, docs, dep
  bumps; zero removals, zero signature changes — verified by a
  `go doc -all` diff against the archived tag).

## [0.1.1] - 2026-09-16

### Changed

- `Mounted.Drain` now uses go-health's two-phase API
  (`Probe.MarkShuttingDown`): readiness surfaces flip to 503 immediately,
  while the background refresh loop KEEPS RUNNING, so the cached response
  and dashboard stay fresh during a long drain window. Previously `Drain`
  called `Probe.Shutdown`, stopping the loop and freezing the last cached
  snapshot for the rest of the drain. `Mounted.Shutdown` now explicitly
  calls `Probe.Shutdown` to stop the loop (it previously relied on `Drain`
  doing so). Pinned by `TestMount_DrainKeepsRefreshLoopRunning`.
- Bumped `go-health-dashboard` v0.7.0 → v0.8.1 (operator-trust release:
  failure-evidence truth strip, WCAG AA status colors, consolidated
  nonce-carried bootstrap, templ-components v1.17.0). Every
  `Mounted`/`WithDashboard` symbol is signature-identical between the two
  versions (verified by tag diff), so the bump is drop-in.
- Bumped `go-error-family` v0.10.0 → v0.10.1 (docs/CI-only release, zero
  public API change).

## [0.1.0] - 2026-09-04

### Added

- `NewProbe(checks, opts...)` — an injector-free go-health probe from a map
  of named `CheckFunc`s. Checks run concurrently per batch, are
  panic-isolated per check (a panicking check fails as that check's error,
  classified by criticality), and receive the batch's timeout-bounded
  context. All go-health `Option`s pass through, including
  `WithCriticalServices` and `WithTimeout`.
- `New(probe, opts...)` — creates the health surface lifecycle handle
  (`*Mounted`) without routes; the primary appkit flow lets `ServiceConfig`
  reference the handle before the service's mux exists.
- `Mounted.RegisterRoutes(mux)` — registers the kubelet probe routes
  (`/healthz`, `/readyz`, `/startupz` by default, overridable via
  `WithProbeRoutes`), plus all dashboard routes when the dashboard is
  enabled.
- `Mount(mux, probe, opts...)` — `New` + `RegisterRoutes` convenience for
  muxes that already exist.
- `WithDashboard(opts...)` — opt-in real-time HTML dashboard
  (go-health-dashboard v0.5.0): SSE updates, trend history, Prometheus
  exposition, webhooks, content negotiation on `/health`. The dashboard
  then also registers the probe endpoints, so `WithBasePath` applies
  uniformly.
- `Mounted.Start(ctx)` — initial synchronous health batch (fresh data for
  the dashboard's first patch), background cache refresh, dashboard SSE
  pusher. Rejected when already started; legal again after `Shutdown`.
- `Mounted.Drain()` — marks the probe shutting down: every readiness
  surface reports 503 immediately, liveness stays 200. Wire into
  `ServiceConfig.DrainHooks` for lockstep drain with the framework's own
  ready probe.
- `Mounted.Shutdown(ctx)` — drains the probe and stops the pusher and
  refresh loop. Wire into `ServiceConfig.ShutdownHooks`. Idempotent.
- `Mounted.Ready()`, `Mounted.Probe()`, `Mounted.Dashboard()` — cached
  readiness verdict for `ServiceConfig.ReadyCheck`, plus escape hatches for
  advanced wiring.
- `example/` — runnable demo service (critical + flapping non-critical
  check, dashboard with trend + metrics, full appkit lifecycle wiring),
  verified live end to end.
- 14 tests: probe classification, panic isolation, concurrency, bounded
  contexts; mount routes (probe-only, custom, dashboard), drain behavior,
  lifecycle guards, validation propagation. Race-clean.

### Dependencies

- `github.com/larsartmann/go-health v0.1.1`
- `github.com/larsartmann/go-health-dashboard v0.5.0`
- `github.com/larsartmann/go-error-family v0.10.0`
- Requires `GOEXPERIMENT=jsonv2` (go-health's `encoding/json/v2`
  serialization; dashboard's go-sse).
- The example carries a local `replace github.com/larsartmann/go-appkit =>
  ../` until the core version with `DrainHooks` is published — REMOVE AT
  RELEASE TIME (same procedure as the otel module).
