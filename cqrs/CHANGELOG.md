# Changelog

## [0.11.0] - 2026-12-03
### Added

- Default-on command and query audit trail (`EventConfig.Audit` opts out with
  `&false`). Every dispatched command and query is persisted, with its tracing
  metadata, into the audit stores that go-cqrs-lite builds by default
  (`system.Standard`'s engine-owned `commands` and `queries` collections): the
  record's own metadata (user, actor, request, correlation, custom keys) is
  carried, the correlation ID is taken from the OTel context or minted when
  absent, and the request ID is minted when absent. A persistence failure is
  logged and never fails the operation. This is the read-side record a usage
  analysis or a recommendation builds on ("every query mapped to its user").
  The query side is go-cqrs-lite's native `query.AuditMiddleware` (published
  v4.10.1) rather than a second writer; the command side is a local recorder,
  because no native command audit middleware exists. go-cqrs-lite leaves both
  stores unwritten in a bare `system.New`, so without this recorder the
  cqrs-htmx `/cqrs/commands` and `/cqrs/queries` panels stay empty. Read the
  trail through the new `CommandStore()` and `QueryStore()` accessors (or
  `System()`); the cqrs-htmx dashboard renders the same records. Pinned by the
  eight `TestEventService_Audit*` tests in `audit_test.go` and the runnable
  `ExampleNewEventService_queryAudit`.
- The query side of that trail is go-cqrs-lite's native writer: `cqrs` feeds
  `system.DomainConfig.QueryAudit` (system v4.20.0) from `EventConfig.Audit`
  and `AuditPayload`, and `system.New` installs `query.AuditMiddleware` as
  the outermost query middleware. There is one writer of the query log in
  every go-cqrs-lite consumer; a query is recorded even when consumer
  middleware rejects it; with `Audit` off, a consumer-set
  `Domain.QueryAudit` passes through unchanged. The local correlation guard
  stays as the first consumer middleware, so every record correlates with
  its request. Re-pinned onto metaengine v4.27.0,
  metaengine/sqliteengine v4.10.0, query v4.11.0 and system v4.20.0. The
  cqrs-lint scorecard after the re-pin: 10/32 relevant modules, Modernity
  Modern.
- `EventService.QueriesForUser(ctx, userID)` and
  `QueriesForActor(ctx, actorID)`: the audit records of one user or actor,
  oldest first; a zero ID matches the anonymous reads. A deployment without
  a query store answers `query.ErrJournalRequired`. Pinned by
  `TestEventService_QueriesFor*` and `TestMergeDomain_QueryAudit` in
  `queries_test.go`.
- The audit log can be aged out at the published pins: the SQLite engine's
  typed-WAL fix lets `metaengine.JournalSweeper` remove command and query
  audit rows, and `EventService.TrimQueryLogBefore` /
  `TrimCommandLogBefore` expose it (any other engine answers
  `system.ErrTrimUnavailable`). The earlier "known
  limit" (an audit row carries no typed timestamp, so the sweeper keeps it)
  no longer holds.
- `EventConfig.AuditPayload *bool`: `&true` records each audited query's
  payload beside its type, request ID and time (go-cqrs-lite's
  `query.AuditFull` level). Off by default, so a read-side record never holds
  what a user typed. A query exposes its payload by implementing
  `query.PayloadCarrier`; every other query is recorded without it.

### Changed

- Dependency sweep: the go-cqrs-lite patch wave — `command/v4` v4.14.2,
  `event/v4` v4.15.3, `id/v4` v4.7.6, `metaengine/v4` v4.26.1,
  `metaengine/sqliteengine/v4` v4.9.2, `otel/v4` v4.5.4,
  `projectionhost/v4` v4.7.2, `system/v4` v4.19.1,
  `systemscenario/v4` v4.3.1 — plus `go-idempotency` v0.6.0 and `go-codec`
  v0.3.4 (indirect).
- Go directive lowered to the tidy-stable minimum `go 1.27.2` (was
  `go 1.27.4`): the 2026-11-22 owner floor reset made `go 1.27` the
  published floor (root go.mod) and `go mod tidy` is the authority for each
  module's exact value — the go-cqrs-lite v4 modules declare `go 1.27.2`,
  which is this module's graph floor (measured with `go mod tidy -diff`;
  policy record: docs/planning/2026-11-23_go-directive-floor-policy.md).
  Consumers on go 1.27.2+ can now resolve this module without the 1.27.4
  demand this tag's predecessor carried.
- cqrs-lint F032 is disabled in this module's own `.cqrs-lint.json`, not
  only in the repo-root config. The rule anchors on the package's first
  go-cqrs-lite import, which moved from `commands.go` to `audit.go` when
  the audit trail landed, so the inline directive stopped matching and
  the `cqrs-lint` CI job was red on master from 2026-11-24. CI lints this
  module from its own directory and reads the module config; both configs
  now carry the disable with the recorded reason (a framework wrapper with
  no domain of its own). A config disable cannot drift with the next file
  that sorts first.

## [0.10.0] - 2026-11-22

### Changed

- Dependency sweep onto the 2026-11-22 go-cqrs-lite trains: `metaengine/v4`
  v4.23.0 -> v4.26.0, `system/v4` v4.18.0 -> v4.19.0, `systemscenario/v4`
  v4.2.1 -> v4.3.0, `metaengine/sqliteengine/v4` v4.7.1 -> v4.9.1 — the
  sqliteengine bump carries the `EnforceCap` deadlock fix (concurrent cap
  enforcement could deadlock the journal writer; the fix rides v4.8.0+), and
  the metaengine train carries the SSE reconnect-cursor hardening (malformed
  Last-Event-ID answers 400 instead of silently replaying the whole journal).
  Module tests + integration (published-tag resolution) green at the new pins.

- Deployment: the default deployment fills the canonical three-tier topology via
  `system.Standard` (ADR-0165, 2026-11-08). `defaultDeployment` (the
  Driver/DSN/Pragmas default path of `EventConfig`) now returns
  `system.Standard(engines)` instead of a hand-written two-instance shape:
  source-of-truth + a DEDICATED queries instance (the query audit log — a
  named concern that can later move to its own engine by changing one name) +
  projections pooled over every declared engine (one here, so the pool is that
  engine). Same engine, same DSN, same pragmas — the change is additive
  topology metadata; `system.New` routing over a single engine is unchanged.
  Pinned by `TestDefaultDeployment_StandardTopology` (3-instance shape,
  operator values pass through verbatim). The `system` pin rose to v4.18.0
  (`system.Standard`'s first tag). Moved here from the root CHANGELOG's
  [Unreleased] (2026-11-13 split-brain resolution: module changes live in
  module CHANGELOGs).
- Tests: the five staleness tests' duplicated projection bootstrap
  (register a no-op projection over one event type, append one event,
  start the workers, wait until caught up) extracted into
  `startNoOpProjection` in `staleness_test.go` — the one harmful clone of
  the 2026-11-13 art-dupl sweep (5×45-token copy-paste; the detector's
  shared-test-utility suggestion). Test-only: zero API or behavior delta.
  Follow-up same day: the general helpers (`appendTestEvent`, `waitFor`,
  `testEventSeq`) consolidated into `testhelpers_test.go` so the test
  helpers live in one file; `startNoOpProjection` stays staleness-scoped BY
  DECISION — the readiness/metrics sites assert phase transitions
  (register → assert idle → start → assert ready) that an all-in-one
  bootstrap helper would hide.
- cqrs-lint hygiene pass (2026-11-13, 16 findings → 0 in both scan scopes;
  comments/config/pins only — zero API or behavior delta):
  - Suppressions moved to their TRUE anchors: F009 inline above the
    `inFlightTracker.Drain` ticker (a shutdown drain poll of an in-process
    counter, not a domain timer), A016 inline above the query-middleware
    wiring (idempotency stays consumer-owned per the
    DefaultCommandMiddleware policy; the flagged line wires the QUERY
    dispatcher), E023 inline above the `database/sql` import (the aux DB
    backs the default DLQ/checkpoint store — projectionhost plumbing, not
    a CQRS table). The FoldedEvent struct carries a block suppression for
    C013 + 4×D014: it is an in-memory notification (Go channel →
    realtime.FoldedSignal getters), never CBOR/JSON-encoded, so
    `event.Instant` and json tags would be inert ceremony.
  - E009/E014/F007/A024 moved to rule-level disables: cqrs-lint accepts
    only the package clause as anchor for the first three, and a directive
    there trips go-structure-linter's package-naming rule (it parses the
    whole package line including comments and flags the uppercase rule
    IDs — proven 2026-10-13, re-proven 2026-11-13), so the old
    preamble/clause directive dance is retired; A024 ("decorative event
    sourcing") can never be the right verdict for a framework wrapper
    whose consumers own event creation (same class as A018/F032). BOTH
    `.cqrs-lint.json` files now carry the disables with reasons: the new
    repo-root config exists because BuildFlow's cqrs-lint step runs
    `cqrs-lint .` from the repo ROOT and never loaded
    `cqrs/.cqrs-lint.json` (the module-scoped ritual keeps its own file;
    keep them in lockstep). The inert preamble E014 directive on
    commands.go is removed — it had silently suppressed nothing since the
    daemon relocated it off the package clause (aa9dd60, 2026-11-06).
  - V006 pins ALIGNED, not just silenced: integration bumped onto cqrs's
    unreleased go-cqrs-lite set (system v4.18.0, metaengine v4.23.0,
    sqliteengine v4.7.1, id v4.7.5) — the E2E composition is -race green
    against the published cqrs v0.9.0 under that set, so the next cqrs
    train inherits a proven composition; docs id/v4 → v4.7.5. The V006
    disable's rationale is refreshed: workspace pin consistency is a
    release-train ritual (integration re-pins in the wave that bumps
    cqrs); between trains, dependabot bumps the modules independently, so
    mid-train drift is contractual.
- golangci-lint v2.15.0 wrapcheck drift (second wave): the generic
  signatures `system/v4.RegisterCommand` / `system/v4.RegisterQuery` are
  now flagged on the typed facade's delegation returns — absorbed via
  `wrapcheck.ignore-sigs` in this module's config (fleet rule: never fix
  these sites in code; RegisterDecider/Dispatch carry the same intent
  inline).
- Known scan-scope artifacts, documented not fixable: each scope reports
  the other scope's suppressions as "stale suppression" warnings — F032
  (import-level rule) cannot fire in the root-scope run because its
  package loading is partial, while F009/A016 directives cannot fire in
  the module-scoped run because the library-framework preset already
  silences those rules there. Warnings only; zero findings either way.

## [0.9.0] - 2026-11-08

### Added

- Folded notifications (W5-C2, the folded-contract train; design note:
  `docs/planning/2026-11-07_w5-c2-folded-contract-design-note.md`):
  `NotifyFolded(p, folded)` wraps any `projection.Projection` so every
  successful fold emits a `FoldedEvent` to the channel immediately after
  the inner `Handle` returns — the broadcast-strictly-after-fold
  contract, made impossible to get wrong at the call site. The send is
  non-blocking: a full channel drops the notification and counts it in
  `FoldedNotifier.DroppedNotifications()` (the single drop counter by
  the design note's C1-dedupe ruling — realtime's pump grows none); a
  nil channel is the documented off-switch (guarded explicitly, never
  counted as a drop); a failed fold does not notify. `FoldedEvent`
  carries `ProjectionName()`, `EventName()`, `EventID()`, `OccurredAt()`
  and is consumed structurally by realtime's `FoldedSignal` with zero
  cross-imports between the modules.

### Changed

- cqrs-lint F032 (catalog-mandate, upstream owner policy 2026-11-03; rule
  shipped in cqrs-lint v4.20.0 and retro-red on this module's CI): suppressed
  inline at the `command/v4` import with the recorded reason — this module is
  a framework wrapper over `system`, not a domain app; the domain vocabulary
  belongs to consumers, who derive catalogs from their own DomainConfig via
  `systemcatalog`. The stale E014 suppression moved from the file preamble to
  the package clause (its anchor drifted to `commands.go:5` in the same
  upstream wave; the linter now warns on misplaced suppressions).
- Adopted `samber/lo` (v1.53.0, promoted from indirect to direct
  require) at the plan-query-name and example-name collects per fleet
  policy's required functional stack. Runtime: the owner exercised the
  USER gate on the test-only boundary (2026-10-12 standing decision) —
  `concatCommandMiddleware` now uses `lo.Flatten` (2026-10-13); the
  remaining runtime sites stay hand-rolled by default.

## [0.8.0] - 2026-10-12

### Added

- Behavioral pins (test-only, no API change): Domain read models persist
  across restart on a file DSN (replay does not double-count);
  `Domain.Timers` schedulers start with `StartProjections` and — since the
  upstream system `Close` gap was fixed (ADR-0142 lifecycle) — ARE stopped
  by `Shutdown` (tripwire flipped 2026-10-09; see the Timers caveat in the
  README); `ShutdownDependencies` validation edges; the coeffect
  unconsumed-event advisory; SSE replay reconnection via
  `watcher.WithReplay` (reconnect receives exactly the missed suffix).
- Executable godoc Examples `ExampleNewEventService_domainCommandLifecycle`
  and `ExampleEventService_System`, plus README defect fixes they exposed:
  the nonexistent `WithReplay` SSE option corrected to
  `watcher.WithReplay(n)` (capped by `WithSSEReplayLimit`) and the recipe's
  lazy-store field renamed off the predeclared `real`.
- `readme_sync_test.go`: fails when a README recipe references an API the
  module does not carry (`cqrs.*` must be exported; exercised dependency
  prefixes must appear in module code) or when an Example and its README
  reference drift apart in either direction.

### Changed

- go-cqrs-lite pin sweep onto the 2026-10-08..12 waves (dependency-only for
  this wrapper's API): system v4.12.0 → v4.13.0 (RawQuery coeffect-gate fix,
  schema declarations, Clock seam), event v4.13.1 → v4.14.0
  (`ErrReentrantPublish` fails loud instead of deadlocking), projectionhost
  v4.5.3 → v4.6.0 (drain ring + checkpoint-flush ctx fixes), decider v4.7.2 →
  v4.8.0 (`WithSnapshotStateVersion`), metaengine v4.17.0 → v4.19.0 +
  sqliteengine v4.5.2 → v4.5.3 (same-day `time.Time` range-filter corruption
  fix, upstream #62), systemscenario v4.0.0 → v4.1.0. `storage/v4` left the
  require graph entirely (system wires it internally). Suite + lint green;
  cqrs-lint 4.16.x clean (E014 suppression moved to its firing site, new
  C023 error-path-close suppression added); scorecard: Modernity Modern,
  zero deprecated surfaces.
- README cookbook re-verified against scenario/v4 v4.4.3 + testutil/v4
  v4.3.4 in a scratch module (compile + run; the fold signature now returns
  `(State, error)` — noted inline).

## [0.7.0] - 2026-10-06

### Added

- `EventConfig.Domain`: a `*system.DomainConfig` passthrough that unseals the
  metaengine read-model surface — `Lookup`/`QuerySet`/`Count` declarations
  with typed `system.Find`/`Get` reads, `Evolve` folds (with explicit
  `OnEvolution` mutations), the `Events` coeffect typo gate
  (`ErrDanglingEventSubscription`), `Timers`, command-domain middleware, and
  shutdown ordering. Merge contract (drain tracker outermost, bootstrap
  appended only when Domain declares no projections, derived host options
  and `EventConfig.CheckpointStore` win) is pinned by tests; a nil Domain is
  byte-identical to v0.6.x. Runnable godoc example included.
- `HealthCheck(ctx)`, `EngineHealth(ctx)`, and `ScreamReport()` accessors on
  `EventService`, delegating to the system's engine health and
  config-safety report.
- Construction-time SCREAM surfacing: `NewEventService` logs the system's
  safety findings (WARN+OVERRIDE at WARN, ADVISORY at INFO, SCREAM at ERROR)
  so a volatile-source-of-truth or durability-downgrade deployment is
  visible at boot, not only via `ScreamReport()`.
- README: "Domain declarations" section (quickstart, Evolve/Lookup
  inheritance, coeffect gate), the `WithCommandLifecycle` audit-trail recipe
  (lazily-bound event store), "Streaming read models" (`NewWatcher` +
  `ServeSSE`), "Deployment shapes" (buses, priority, materialized views,
  durability, pools, cache, manifest pinning), and the go-health bridge
  snippet with per-projection lag.

### Changed

- `Shutdown` now drains in-flight commands through the system drainer seam
  (`RegisterDrainer`) and ALWAYS closes the system afterwards — engines and
  registered closers no longer leak when the drain context expires on a
  stuck command handler. Drain and close errors are joined instead of the
  drain short-circuiting the close; the `cqrs.drain_inflight_failed`
  Infrastructure error is gone (the drainer's own `cqrs.drain_cancelled`
  Transient error surfaces through `sys.Drain`). Idempotence is unchanged.
- Default projection checkpoints moved from the aux SQL table `checkpoints`
  to system's engine-backed checkpoint store (ADR-0142, the
  `system_checkpoints` collection on the projection engine). Consequences
  for sqlite-file deployments: the aux sqlite connection no longer opens
  unless the default DLQ wants it (`DB()` now rejects without a DLQ);
  upgrading replays every projection exactly once (the old table is
  orphaned — read models are derived, so the replay is safe). Escape
  hatch: keep the legacy SQL store via `EventConfig.CheckpointStore`
  (README, "Upgrading from v0.6.x").
- cqrs-lint scorecard after the adoption-closure train: unchanged at 5/28
  relevant modules (Grade Minimal) — the `Domain` seam is a passthrough, so
  adoption lives in consumers' module graphs, not the wrapper's. All four
  findings of the 2026-10-06 deep dive
  (`docs/research/2026-10-06_go-cqrs-lite-system-metaengine-deep-dive.html`,
  audit score 52/100) are closed: the sealed DomainConfig (F1), the aux-DB
  checkpoint duplication (F2), the hand-rolled drain that leaked engines on
  timeout (F3), and the invisible health/SCREAM surface (F4).

## [0.6.1] - 2026-10-06

### Changed

- Bumped the go-cqrs-lite fleet to the 2026-10-05/06 waves (command/event v4.13.1, id v4.7.1, query v4.10.1, system v4.10.2, metaengine v4.16.1 + sqliteengine v4.5.1 + projectionadapter v4.5.2, decider/middleware v4.7.2, otel v4.5.2, projection v4.4.2, projectionhost v4.5.3, storage v4.10.4, claiming v4.0.2, commandlifecycle(+projections) v4.2.2, dedup v4.2.4, dispatcher v4.5.2, kv v4.3.3, metadata v4.7.3, record v4.6.2, snapshot v4.6.1, watermill v4.6.4). Dependency-only; test-suite polish since v0.6.0 rides along.

## [0.6.0] - 2026-09-29

### Breaking

- Removed the deprecated `EventConfig.SQLitePath` alias (announced at
  v0.5.0 for removal at v0.6.0). Migration: rename the field to `DSN` —
  same value, no other change.

### Changed

- Dependency sweep (2026-09-29): go-cqrs-lite system v4.7.0 → v4.10.0,
  command v4.10.0 → v4.12.0, query v4.8.0 → v4.9.0, decider v4.6.0 →
  v4.7.0, middleware v4.6.0 → v4.7.0, otel/v4 v4.4.0 → v4.5.0,
  sqliteengine v4.3.0 → v4.4.0, projectionhost v4.4.0 → v4.5.1, event
  v4.11.0 → v4.12.0, id v4.6.0 → v4.6.1, projection v4.3.0 → v4.4.0,
  storage v4.9.0 → v4.10.1, go-error-family v0.10.0 → v0.11.0 (via the
  unreleased v0.10.1 hygiene pin — a docs/CI-only upstream release with
  zero code changes). Behavior
  change absorbed: projectionhost v4.5+ quarantines ONLY
  Rejection/Corruption-family errors to the DLQ (retryable errors restart
  the worker instead) — the DLQ test's poison fixture is now a Rejection
  that fails only the poison event (the old fixture relied on a backoff
  timing window that v4.5 closed). Go directive 1.26.7 → 1.27.1.
- Internal refactor: `sortedEngineNames` collects sorted map keys via
  `slices.Sorted(maps.Keys(...))` instead of a hand-rolled collect + sort;
  returns nil (not an empty non-nil slice) for empty maps — safe for all
  callers (range-only). Behavior-neutral otherwise.

## [0.5.0] - 2026-09-07

### Changed

- **Breaking (v5-survival migration):** the engine room moved from the
  deprecated `stack/sqlite` preset (removed at go-cqrs-lite v5, ADR-0123) to
  `system.New` with the `DomainConfig`/`DeploymentConfig` split. `EventService`
  now holds a `*system.System`; `Bundle()` is replaced by `System()` with
  direct accessors for the common surface (`Host()`, `DB()`,
  `DeadLetterStore()`, staleness guards, `ReadyCheck`).
- `EventConfig.SQLitePath` → `DSN` + `Driver` + `Pragmas`. `SQLitePath` still
  works as a deprecated alias (removed at v0.6.0). An empty DSN is a
  construction Rejection unless `Driver: "memory"`. SQLite defaults to WAL +
  busy_timeout pragmas (same defaults the old preset shipped); `StackOptions`
  are gone — use `Pragmas`.
- `ReadyCheck` now reports NOT-ready before `StartProjections` (the system
  auto-projection worker is idle until started). Previously an idle,
  never-started service reported ready — the new semantics are safer for
  /health/ready.
- Dead letters + checkpoints for the SQLite default now live on an auxiliary
  `*sql.DB` opened on the same database file (registered as a System closer),
  not inside a bundle. `DLQConfig.Store` is REQUIRED for non-sqlite drivers.

### Added

- **Command/query facade:** `RegisterDecider`, `RegisterCommand`,
  `RegisterQuery` (typed passthroughs), `Dispatch`, `DispatchQuery`,
  `DispatchQueryChecked` (staleness-gated query answering), and
  `CommandDispatcher()`/`QueryDispatcher()` accessors.
- `DefaultCommandMiddleware(logger, tracer)` — recovery + optional OTel
  tracing + logging; retry/idempotency/circuit-breaking stay consumer
  opt-ins via `EventConfig.CommandMiddleware`/`QueryMiddleware`.
- Operator config surfaces: `EventConfig.ConfigPath` (koanf YAML +
  `CQRS_` env overrides via `system.LoadConfig`) and
  `EventConfig.Deployment` (fully pre-loaded `*system.DeploymentConfig`).
  Storage resolution precedence: Deployment > ConfigPath > Driver/DSN/Pragmas.
- `EventConfig.CheckpointStore` override; default is a persistent
  SQLite checkpoint store (v0.4.0 parity — checkpoints survive restarts).
- In-flight command drain: `Shutdown` waits for commands executing through
  the middleware chain before closing engines (bounded by the context).
- Default engine pool: one `primary` engine with RoleSourceOfTruth +
  RoleProjections instances (mirrors the reference consumer). Drivers
  beyond `sqlite`/`memory` must be blank-imported by the consumer
  (engine self-registration contract).

## [0.4.0] - 2026-09-04

### Changed

- **Breaking (dependency alignment):** `EventConfig.FlightRecorder` is now
  `*github.com/larsartmann/go-flightrecorder.Recorder` — go-cqrs-lite
  `projectionhost/v4.4.0` switched `WithFlightRecorder` from its internal
  `flightrecorder/v4` type to go-flightrecorder, so the module did not
  compile against the pinned version until this migration. The
  `flightrecorder/v4` dependency is dropped; `go-flightrecorder v0.2.0`
  becomes a direct dependency. Consumers gain the ability to share ONE
  recorder instance between the appkit `flightrecorder` HTTP middleware and
  the projection host (Go still allows only one active recorder per
  process).

### Added

- `EventConfig.FlightRecorderTrigger fr.TriggerFunc` — optional gate for
  terminal-failure captures; receives an `fr.TriggerContext` (Kind
  `"projection"`, Type = projection name, Err = terminal error). Nil keeps
  the upstream default (capture every terminal failure, OnAlways).
- `NewOTelProjectionMetrics(meter)`: `projectionhost.MetricsRecorder`
  implementation on OTel instruments (`cqrs.projection.event.count`,
  `.event.duration`, `.worker.count`, `.checkpoint.lag`) with go-cqrs-lite
  `cqrs.*` attribute conventions. Closes the metrics path for
  `EventConfig.Metrics` (planning M10): pair with the new appkit `otel`
  module's `Setup` for one-provider HTTP + projection telemetry. Adds only
  the interface-only OTel API (`go.opentelemetry.io/otel/{attribute,metric}`)
  to the direct dependency set — no SDK, no exporter.

### Fixed

- Resolved all golangci-lint findings: Go 1.26 blank-assignment fix (`_, _ = fmt.Fprint`), noinlineerr conversions in tests, `init()` replaced by a constructor for the recorder mutex, package doc reordered so the cqrs-lint directive folds into the godoc block, justified nolint directives on interface-mirroring returns and pure delegation.

## [0.3.0] - 2026-08-16

> Minor bump: new opt-in read-your-writes APIs; no breaking changes.

### Added

- `EventService.CheckStaleness(budget)` and `CheckProjectionStaleness(name, budget)`
  — read-time staleness guards for read-your-writes: Transient error when
  projection lag exceeds the budget (cqrs-lint E014's supported v4 answer;
  projectionhost v4.3.0 has no post-command drain API).
- README: "Read-your-writes" section and cqrs-lint workspace/wrapper gotchas.
- Staleness test suite: fresh, disabled, stale (Transient), unknown projection
  (Rejection), and per-projection variants. `closeOnConstructionFailure`
  error-join path tested via injected failing closer.

### Fixed

- Constructor-abort paths no longer discard `bundle.GracefulClose` errors
  (cqrs-lint C023): a close failure during `NewEventService` teardown is
  appended to the primary error via `errors.Join`.
- Bumped `storage/v4` v4.7.0 → v4.7.1: v4.7.0 had a build bug (`err =` instead
  of `err :=` in `sql/keyset.go`).

### Changed

- `.cqrs-lint.json` preset: `library` → `library-framework` (disables ALL
  F-series adoption-coaching rules — this module is a framework wrapper, not
  a go-cqrs-lite app). Added pinned feature profile to prevent auto-detection drift.

## [0.2.0] - 2026-08-15

First tagged release of the cqrs module. It supersedes the untagged v3-based
snapshots that shipped inside root `v0.2.0`; the module now targets
go-cqrs-lite **v4** and requires `GOEXPERIMENT=jsonv2` (Go 1.25+).

### Changed — go-cqrs-lite v3 → v4

- Migrated to `stack/v4`, `stack/sqlite/v4`, `projectionhost/v4` (v4.3.0), with
  `storage/v4` v4.6.0, `event/v4` v4.6.0, `id/v4` v4.4.0. The v4 SQLite stack
  removes the SQLITE_BUSY risk of the v3 shared-pool design.
- `DB()` misconfiguration errors are classified via go-error-family
  (`cqrs.db_not_sql` rejection) instead of `fmt.Errorf`.
- `Shutdown` surfaces projection-host stop failures via `errors.Join` instead of
  swallowing them.

### Added — projection host wiring (all optional `EventConfig` fields)

- `EventConfig.Logger` — projection worker lifecycle logs (crashes, restarts,
  dead-letter captures) flow into the service logger.
- `EventConfig.DLQ` — poison-event dead-lettering: after `DLQ.Threshold` handler
  failures the event moves to a SQLite dead-letter store and the checkpoint
  advances. Accessors: `DeadLetterStore()`, `ReplayDeadLetters()`,
  `ResetProjection(ctx, name, WithPurgeDeadLetters())`.
- `EventConfig.FlightRecorder` — captures a runtime/trace snapshot when a
  projection worker terminally fails (pairs with the appkit `flightrecorder`
  module).
- `EventConfig.Metrics` — backend-agnostic `projectionhost.MetricsRecorder`
  hook: processed, errored, dead-lettered, worker restarts/failures, checkpoint
  advances. No Prometheus/OpenTelemetry dependency imposed.
- `ReadyCheck()` and `LagPerProjection()` — projection-aware readiness for
  appkit's `/health/ready` (503 until the host is live) and per-projection lag
  introspection.

## [0.1.0] - 2026-07-26

Untagged baseline that shipped inside root `v0.2.0`: `EventService` over
go-cqrs-lite v3 (`stack/sqlite` + `projectionhost`) with lifecycle-managed
start/stop and a SQLite event store.
