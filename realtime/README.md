# realtime — SSE for go-appkit services

Thin lifecycle and integration layer for [Server-Sent Events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events),
built on [go-sse](https://github.com/LarsArtmann/go-sse). Pairs go-sse's
`Broadcaster` (fan-out) and `EventStore` (reconnection replay) in a `Hub`, and
provides `Handler`/`Mount` — the canonical SSE endpoint go-sse deliberately
does not include.

**SSE only.** No WebSocket support is provided or planned.

## Install

```bash
go get github.com/larsartmann/go-appkit/realtime
```

> Requires `GOEXPERIMENT=jsonv2` only on older 1.26.x toolchains (go-sse's
> dependency chain uses `encoding/json/v2`; Go 1.26.7 enables it by default).

## Quick start

```go
hub := realtime.NewHub()
realtime.Mount(svc.Mux, "GET /events", hub)

// Push events from anywhere:
hub.Broadcast(sse.Event{Event: "update", Data: `{"count": 42}`})
```

`Mount` works on any `*http.ServeMux` — no dependency on the go-appkit lifecycle module.

## Reconnection replay

When a browser reconnects it sends `Last-Event-ID`. Give the Hub an
`sse.EventStore` and the handler replays exactly the missed suffix before live
delivery, deduplicated against live events (the handler subscribes BEFORE
reading the store, so no event slips between replay and live):

```go
hub := realtime.NewHub(realtime.WithStore(myStore))
```

Journal-backed replay for CQRS event stores: wire
`transport.NewJournalSSEStore(journal, mapper)` from
`github.com/larsartmann/cqrs-htmx/v4/transport` — proven end-to-end by the
`integration` module in the go-appkit repo.

## DataStar integration

`Hub.BroadcastPatch` accepts any type with an `Event() sse.Event` method
(`PatchLike`), so DataStar patches flow through without importing go-datastar:

```go
hub.BroadcastPatch(datastar.NewElementsPatch("<div>Hi</div>",
    datastar.WithSelector("#feed")))
```

## Options

| Option                               | Default | Effect                              |
| ------------------------------------ | ------- | ----------------------------------- |
| `NewHub(WithStore(store))`           | nil     | Enable `Last-Event-ID` replay       |
| `NewHub(WithBufferSize(n))`          | 64      | Per-subscriber event buffer         |
| `Mount(..., WithHeartbeat(d))`       | 15s     | Comment-ping interval; `0` disables |
| `Mount(..., WithCORSOrigin(origin))` | `*`     | Tighten for production              |
| `Mount(..., WithFilter(pred))`       | nil     | Per-endpoint event predicate        |

The handler flushes headers immediately after `NewStream`, so clients and
reverse proxies get the 200 OK without waiting for the first event.

## Shutdown ordering

Drain SSE clients BEFORE the HTTP server shuts down, so browsers reconnect to
another instance while connections are still alive:

```go
_ = hub.Shutdown(ctx) // stop fan-out, close streams gracefully
_ = svc.Shutdown(ctx) // then the server
```

Wire `hub.Shutdown` into `ServiceConfig.DrainHooks` or call it ahead of
`svc.Shutdown` in your composition root.

## The folded-contract source (projection → broadcast)

When a read model is fed from an event journal AND announced over SSE, the
naive wiring — notify the hub when the journal appends — races the
projection's own fold: subscribers receive PRE-fold state and the event is
never re-announced, so clients show stale data until the next unrelated
event. The fix is an ordering contract, and realtime ships the broadcast
half of it as code ([FoldedSource]):

```go
folded := make(chan cqrs.FoldedEvent, 64)
proj := cqrs.NotifyFolded(myProjection, folded) // register proj, not myProjection
realtime.FoldedSource(ctx, folded, func() any { return readModel.Snapshot() }, hub)
```

The pump calls `snapshot()` only AFTER receiving the folded signal (the
signal is the happens-after edge) and broadcasts a full-state event named
after the trigger (`cqrs.FoldedEvent` satisfies `realtime.FoldedSignal`
structurally — neither module imports the other). Per-projection order is
preserved: one goroutine per channel; with several projections on one hub,
give each its own channel and FoldedSource.

**Full-state payloads are the invariant that makes drops safe:** a folded
signal dropped by the notifier's bounded buffer, or a broadcast dropped on
a slow subscriber, only delays re-sync — the next delivered broadcast
carries the whole state, not a delta. That is also why realtime keeps no
drop counter of its own: the notifier's `DroppedNotifications()` is the
single observability seam for the folded side (the W5-C1 drop-counter
battery dedupes there rather than growing a second counter here). The
contract and its acceptance discriminator (a mid-fold marker that a
pre-fold broadcast would miss) are specified in the W5-C2 design note and
pinned end-to-end by the integration module's
`TestProjectionIntegration_SubscribeFoldedReflectsEvent`.

## Known limitations

- Burst losses larger than the subscriber buffer (default 64) during a slow
  replay read are dropped; clients heal via `Last-Event-ID` reconnect.
- The handler flushes headers BEFORE subscribing to the hub (clients get an
  immediate 200), so a `Broadcast` racing the first subscription can miss
  that event — the connection is live but the subscriber was not attached
  yet. Production code that must not lose an event should broadcast from a
  `StartHook` (post-listen) or sequence sends after connection
  establishment; TESTS should sync on `hub.SubscriberCount()` before
  broadcasting (the integration suite's SSE E2Es do exactly this — two
  flake instances before the sync point, zero after). Enforced across the
  repo by `scripts/check-sse-protocol.sh` (CI `sse-protocol` job).
- Single-process broadcaster only — no cross-instance fan-out (put a real bus
  in front if you scale horizontally).
- Store-failure replay aborts now send a named `event: error` with a
  `retry: 30000` backoff hint before dropping the connection (fixed
  2026-09-16 — previously the abort was silent, causing immediate reconnects
  against the same dead store). The hint is advisory: non-browser clients
  choose their own backoff.
- The handler sets `X-Accel-Buffering: no` so nginx does not buffer the
  stream (fixed 2026-09-16); other proxies may need their own
  buffering-off configuration.

## Composing with the security module

A rate limiter in front of the SSE handler works as expected: the first
subscriber streams normally, and a client over the limit is rejected with
`429` + `Retry-After` before the stream opens (the chain aborts, the SSE
handler never runs). This composition is pinned end-to-end by
`integration/security_realtime_test.go`.

## License

PROPRIETARY — see [LICENSE](LICENSE).

## Build & verify

```bash
cd realtime
GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1
GOWORK=off GOTOOLCHAIN=go1.27.5 go vet ./... && GOWORK=off GOTOOLCHAIN=go1.27.5 go build ./...
golangci-lint run ./...        # from this directory
```

`GOTOOLCHAIN=go1.27.5` is pinned below as the tested toolchain
(the repo floor is `go 1.27`; module go.mods carry their dependency-forced tidy minimums). `GOWORK=off` makes the run
hermetic: the module resolves exactly what its own go.mod pins,
via the module proxy — how consumers resolve it.
