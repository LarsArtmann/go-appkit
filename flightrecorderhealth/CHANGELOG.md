# Changelog

## [0.1.8] - 2026-12-06
### Changed

- Dependency sweep: `go-health` v0.8.1 → v0.10.0 — aligned with the health
  module and integration again (frh = health = integration at v0.10.0).
- Go directive lowered to the tidy-stable minimum `go 1.27` (was
  `go 1.27.4`): the 2026-11-22 owner floor reset made `go 1.27` the
  published floor (root go.mod) and `go mod tidy` is the authority for each
  module's exact value — this module's graph forces nothing above the floor
  (measured with `go mod tidy -diff`; policy record:
  docs/planning/2026-11-23_go-directive-floor-policy.md). Consumers on any
  go 1.27.x toolchain can now resolve this module without the 1.27.4 demand
  this tag's predecessor carried.

## [0.1.7] - 2026-10-12

### Changed

- Bumped go-health v0.5.0 → v0.5.1 (contract re-verified: the compile-time
  `HealthRecorder`/`HealthcheckerWithContext` assertions and the real
  `health.New` integration test pass unchanged — the NewChecks per-check
  duration surface does not alter the interception path). Dependency-only;
  fr stays at v0.2.1 (atomic-latch fix, adopted 2026-10-06).

## [0.1.6] - 2026-10-06

### Changed

- Bumped go-health v0.4.1 → v0.5.0. Dependency-only.

## [0.1.5] - 2026-09-29

### Fixed

- Go directive restored to 1.27.1: the v0.1.4 artifact shipped with
  `go 1.27` — a formatter normalize (major.minor-only policy) downgraded
  the directive after the unification train. The repo floor is 1.27.1
  (go.work + every sibling go.mod; pinned by
  `scripts/check-go-directives.sh` and integration's
  `documentedGoDirective` fixture). Zero code delta.

## [0.1.4] - 2026-09-29

### Changed

- `Register` now registers via `do.ProvideNamedValue` (eager by
  construction) instead of `do.ProvideNamed` + eager `InvokeNamed` — same
  observable eager semantics, simpler primitive, and the duplicate-name
  panic contract is now documented and pinned by
  `TestRegister_DuplicateNamePanics`.
- `failingServiceNames` (trigger log field `failed_services`) is now sorted
  alphabetically — map iteration order was randomized; `firstError`'s
  godoc states the any-order contract explicitly.
- `sort.Strings` → `slices.Sort` in `failingServiceNames` (Go 1.21+ idiom;
  behavior-neutral).
- Bumped `go-error-family` v0.10.1 → v0.11.0 (BuildFlow dependency
  sweep; classification surface used by the adapter is unchanged).
- Go directive 1.26.5 → 1.27 (the intended 1.27.1 floor was downgraded by
  a formatter normalize after tagging; corrected in v0.1.5; godoc diff vs
  v0.1.3 is additions-only).

### Documented

- "Unbuilt lazy services report healthy" gotcha (doc.go + README) with the
  eager-invoke-is-load-bearing rationale; README gains a recorder-chaining
  pattern (auditlog fanout) with the dependency consciously demand-gated.

## [0.1.3] - 2026-09-20

### Changed

- Bumped `go-health` v0.1.3 → v0.2.0. Hygiene bump aligning the family with
  the health module: the compile-time contract assertion still holds
  (`health.HealthRecorder`'s interface is unchanged between v0.1.3 and
  v0.2.0); the runtime path never calls go-health, and v0.2.0 renames
  nothing the adapter touches.
- Chore: `.golangci.yml` gains a depguard rule denying `cqrs-htmx/setup`
  imports (dependency-direction guard; lint config only, no code change).

## [0.1.2] - 2026-09-16

### Changed

- Bumped `go-health` v0.1.1 → v0.1.3 and `go-error-family` v0.10.0 →
  v0.10.1. Hygiene bumps: the compile-time contract assertions still hold
  (`health.HealthRecorder`'s interface is unchanged between v0.1.1 and
  v0.1.3); the runtime path never calls go-health.

## [0.1.1] - 2026-09-04

### Changed

- Bumped `go-health` from v0.0.2 to v0.1.1. The compile-time contract
  assertions still hold (`health.HealthRecorder`'s
  `RecordHealthCheckWithContext(ctx, do.Injector) map[string]error`
  signature is unchanged); the runtime code path never calls go-health, so
  this is a hygiene bump picking up jsonv2 serialization, the method-set
  handler guard, the `aggregate` package, and the 2026-09-04 probe
  lifecycle race fix.
- **Build requirement change:** the module now requires
  `GOEXPERIMENT=jsonv2` (go-health v0.1.1 imports `encoding/json/v2`).
  Previously advertised as jsonv2-free.
- Go directive bumped 1.26.5 → 1.26.7.

## [0.1.0] - 2026-08-16

First release of the flightrecorderhealth module. Bridges
`go-flightrecorder` with `go-health`, exposing flight-recorder state and
health-check failures through the health dashboard.

### Added

- `Checkable` — a health-checkable wrapper around a flight recorder that
  reports the recorder's operational state (enabled/disabled) in the health
  dashboard. Implements `do.HealthcheckerWithContext`.
- `NewCheckable(rec, opts...)` — constructs a `Checkable` with options.
- `WithCheckableName(name)` — sets the display name for the dashboard.
- `Trigger` — a `health.HealthRecorder` that intercepts every health-check
  batch and triggers a flight recorder snapshot when the configured trigger
  function fires. Uses `SnapshotIfAsync` for non-blocking capture.
- `NewTrigger(rec, opts...)` — constructs a `Trigger` with options.
- `WithTriggerFunc(trigger)` — sets the flight recorder trigger function
  (default: `fr.OnError()`).
- `WithTriggerLogger(logger)` — routes capture events to a slog logger.
- `WithCooldown(d)` — sets a minimum duration between captures to prevent
  trace flooding on flapping services.
- `WithServiceName(name)` — sets an identifier included in trigger log
  messages (useful when multiple triggers run in the same process).
- `Register(injector, rec, name, opts...)` — convenience function that
  creates a `Checkable` and registers it in the samber/do injector.
- Compile-time interface assertions: `*Trigger` satisfies
  `health.HealthRecorder` and `*Checkable` satisfies
  `do.HealthcheckerWithContext` (`contract_test.go`). Interface changes in
  either dependency become compile errors instead of silent breaks. The full
  chain (Probe batch → Trigger → snapshot on disk) is verified against a real
  `health.New` Probe in `TestIntegration_RealProbeEndToEnd`.
- Runnable godoc examples for `Register`, `NewCheckable`, and `NewTrigger`
  with verified output.
- `BenchmarkTrigger_RecordHealthCheckWithContext_AllPass` for the no-capture
  hot path (~4.7µs per batch with two passing services).
- Errors classified via [go-error-family](https://github.com/LarsArtmann/go-error-family):
  `flightrecorder.recorder_missing` (Rejection) for nil recorder, and
  `flightrecorder.recorder_disabled` (Infrastructure) for not-started recorder.

### Concurrency

- `Trigger.lastCapture` is guarded by `sync.Mutex`, allowing concurrent
  health-check batches to safely read and update the cooldown state.
- `Trigger.RecordHealthCheckWithContext` is safe for concurrent use; the
  underlying `SnapshotIfAsync` is also race-safe.

### Notes

- Requires `GOEXPERIMENT=jsonv2` since the go-health v0.1.1 bump (see
  Unreleased).
- Process-global singleton constraint applies: Go's `runtime/trace` allows
  only ONE active `flightrecorder.Recorder` per process. See the package
  doc and `go-flightrecorder` README for details.
