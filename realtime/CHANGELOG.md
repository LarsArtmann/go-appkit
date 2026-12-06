# Changelog

## [0.2.1] - 2026-12-07
### Changed

- Dependency sweep: `go-sse` v0.6.2 → v0.7.0. The API surface this module uses
  is unchanged and the suite (SSE replay E2Es included) is green on it. v0.7.0
  pulls `a-h/templ` v0.3.1100 into the graph transitively, so a consumer still
  on templ-components <= v1.26.0 generated code must bump templ-components
  together with this module.
- Go directive lowered to the tidy-stable minimum `go 1.27` (was
  `go 1.27.4`): the 2026-11-22 owner floor reset made `go 1.27` the
  published floor (root go.mod) and `go mod tidy` is the authority for each
  module's exact value — this module's graph forces nothing above the floor
  (measured with `go mod tidy -diff`; policy record:
  docs/planning/2026-11-23_go-directive-floor-policy.md). Consumers on any
  go 1.27.x toolchain can now resolve this module without the 1.27.4 demand
  this tag's predecessor carried.

## [0.2.0] - 2026-11-08

### Added

- `FoldedSource[S FoldedSignal]` (W5-C2, the realtime half of the
  folded-contract train): owns the broadcast-strictly-after-fold
  ordering so consumers cannot get it wrong — for every signal received
  it calls `snapshot()` only after the signal, marshals, and broadcasts
  a full-state SSE event (`event` = the signal's `EventName()`, `id` =
  its `EventID()` when parseable). Full-state broadcasts are the
  drop-safety invariant of the design note: a reconnecting client
  always sees current state, never a stale delta. The generic
  `FoldedSignal` interface (`EventName() string; EventID() string`) is
  satisfied structurally by cqrs's `FoldedEvent` — zero cross-module
  imports, the decoupling the design note requires. The pump exits on
  ctx.Done or channel close; a marshal failure skips one broadcast and
  self-heals on the next signal; an unparseable EventID omits the SSE
  id but still broadcasts. The module grows no drop counter of its own:
  cqrs's `FoldedNotifier.DroppedNotifications()` is the single counter
  (C1-dedupe ruling).

### Changed

- Adopted `samber/lo` (v1.53.0, direct require) beyond the test-only
  boundary: `eventsAfter`'s in-memory post-filter is now `lo.Filter`
  wrapping the panic-recovering `safeFilter` — owner-authorized runtime-lo
  gate exercised 2026-11-02; behavior identical (order-preserving,
  capacity-preserving).

## [0.1.3] - 2026-10-06

### Changed

- Bumped indirect go-sse/sseparse v0.1.0 → v0.2.1 (2026-10-06 dependency sweep). Dependency-only.

## [0.1.2] - 2026-09-29

### Changed

- Bumped `go-sse` v0.6.0 → v0.6.1 (BuildFlow dependency sweep). Go
  directive 1.26.7 → 1.27.1 (repo-wide toolchain unification).

### Added

- README.md: module overview, quick start, options table, shutdown ordering,
  journal-backed replay via cqrs-htmx `transport.JournalSSEStore`, and known
  limitations (burst drops healed by Last-Event-ID reconnect, nginx
  `X-Accel-Buffering` caveat).

### Fixed

- Reverse-proxy buffering: the SSE handler now sets `X-Accel-Buffering: no`
  (before the first write) so nginx with default `proxy_buffering` forwards
  events immediately instead of queuing them — previously latency degraded
  from milliseconds to seconds behind a default nginx. Pinned by
  `TestHandler_AccelBufferingHeader`.
- Replay/store failure is no longer silent: before aborting the connection,
  the handler emits a named `event: error` carrying a `retry: 30000`
  reconnection-backoff hint. A silent abort is indistinguishable from a
  network blip, so browsers reconnected immediately into the same failing
  store — a reconnect storm. Pinned by
  `TestHandler_StoreFailure_SendsErrorEventBeforeAbort`.
- Resolved all golangci-lint findings: extracted `forwardLive` to bring `Handler` under the gocognit threshold, context-aware HTTP test helper (`httpGetURL`), array-based read buffers (makezero), justified nolint directives on store pass-throughs and the recover-dependent named return.

## [0.1.0] - 2026-08-16

First tagged release of the realtime module. Requires `GOEXPERIMENT=jsonv2`
(transitive: go-sse → go-branded-id). **SSE only** — no WebSocket support,
provided, or planned. Depends on `go-sse v0.5.0` only: no core, no go-cqrs-lite,
no go-datastar dependency.

### Added

- `Hub` — pairs a `sse.Broadcaster[sse.Event]` with an optional `sse.EventStore`
  (`WithStore`), plus `WithBufferSize`, `WithOnSubscribe`, `WithOnUnsubscribe`:
  `NewHub`, `Broadcast`, `BroadcastMany`, `BroadcastPatch` (duck-typed
  `PatchLike` — works with go-datastar patches without importing go-datastar),
  `Shutdown` (graceful drain), `Close` (instant), `Health` snapshot,
  `SubscriberCount`.
- `Handler` — the canonical SSE endpoint: CORS → subscribe → replay-with-dedup →
  heartbeat → forward, with `WithHeartbeat`, `WithCORSOrigin`, and `WithFilter`
  functional options. `Mount` registers it on a stdlib mux.
- SSE headers flush immediately after `NewStream`, so clients receive `200 OK`
  without waiting for the first event.
- Replay-to-live gap closed: subscribe-before-replay ordering with live-event
  dedup, so no event is lost or doubled across the reconnect boundary.
- Request context threaded through shutdown, replay, and stream lifecycles.
