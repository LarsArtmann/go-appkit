# Domain Language

A **Unified Language** for go-appkit — shared across Customer, Product Owner, Developer, and AI.
Inspired by Domain-Driven Design (DDD) Ubiquitous Language.

Every term below should mean the **same thing** to everyone who reads it.
If a word means something different to a developer than to a customer, define it here.

## Glossary

| Term                        | Definition                                                                                                                                                                                                       | Context                                               |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| **appkit**                  | This framework: a production-ready HTTP service lifecycle composing httputil, charmbracelet/log, and go-error-family                                                                                             | The product                                           |
| **Lifecycle module** | The root module: import path `github.com/larsartmann/go-appkit`, package `appkit`, bare `vX.Y.Z` tags; service lifecycle, default middleware stack, health endpoints, logging, metrics, route registry. Prose says "the lifecycle module"; records dated before 2026-12-23 say "core" | `appkit.NewService(cfg)`, bare `vX.Y.Z` tags |
| **Service**                 | The type owning the HTTP server, listener, mux, and logger; the consumer's single entry point                                                                                                               | `appkit.NewService(cfg)`                              |
| **Drain**                   | The graceful-shutdown window after the readiness probe flips to 503 but before connections close                                                                                                                 | Load balancers stop sending traffic during drain      |
| **Drain hook**              | Consumer callback run at drain start, while traffic is still served (e.g. health-surface 503 flips)                                                                                                              | `ServiceConfig.DrainHooks`                            |
| **Shutdown hook**           | Consumer callback run after connections are released (e.g. telemetry flush)                                                                                                                                      | `ServiceConfig.ShutdownHooks`                         |
| **Outer middleware**        | Middleware wrapping the ENTIRE chain (default stack included), outermost — where tracing belongs                                                                                                                 | `ServiceConfig.OuterMiddlewares`                      |
| **Sentinel**                | A magic duration value that opts out of a default instead of configuring it; registry: `NoTimeout` = -1, `NoDrainDelay` = -2                                                                                     | Duration fields; the next sentinel takes -3           |
| **Ready probe**             | The internal readiness state behind `/health/ready`; flips 503 for the whole drain window                                                                                                                        | `service.go`                                          |
| **Ready check**             | A consumer-supplied gate ANDed with the ready probe (e.g. projection catch-up)                                                                                                                                   | `ServiceConfig.ReadyCheck`                            |
| **Listener seam**           | `ServiceConfig.Listener`: a pre-bound listener (unix socket, socket activation) served instead of the TCP bind; ownership transfers at `Start`                                                                   | `service.go`, listener design note                    |
| **Log handler seam**        | `ServiceConfig.LogHandler`: any `slog.Handler` replaces the built-in logger; the shutdown-line contract holds for every handler                                                                                  | `logger.go`, fleet log-lane memo                      |
| **Module**                  | An independently versioned Go module in this repo (the lifecycle module + satellites); never a subpackage of it                                                                                                                | Repository layout                                     |
| **Battery**                 | A consumer-demanded capability shipped as an opt-in module, ported from a proven in-family implementation                                                                                                        | Battery program, `docs/feedback/processed/`           |
| **Module bay**              | The established slot pattern a new battery fills (go.mod, LICENSE, .golangci.yml, doc.go, README, CHANGELOG)                                                                                                     | Adding a satellite module                             |
| **Default stack**           | ServerTiming → Recovery → RequestID → Logging → Timeout → SecurityHeaders, replaceable via `Middlewares`                                                                                                         | Middleware                                            |
| **Error family**            | One of the go-error-family classifications mapped to HTTP status (Rejection 400, Conflict 409, Transient 503, …)                                                                                                 | Error handling, errorpages                            |
| **CQRS/ES**                 | Command Query Responsibility Segregation / Event Sourcing, provided by the cqrs module over go-cqrs-lite                                                                                                         | cqrs module                                           |
| **EventService**            | The cqrs module's lifecycle-managed handle over go-cqrs-lite's `system` engine                                                                                                                                   | `cqrs.NewEventService(cfg)`                           |
| **Engine**                  | The storage/composition backend behind EventService (`system.New`; drivers: sqlite, memory, …)                                                                                                                   | cqrs v0.5.0+                                          |
| **Projection**              | An asynchronous read model built from events; readiness and staleness are first-class                                                                                                                            | `Host()`, `ReadyCheck()`, staleness guards            |
| **DLQ (dead-letter queue)** | Quarantine for poison events so one failure cannot stall a projection; supports replay and purge                                                                                                                 | `EventConfig.DLQ`                                     |
| **Poison event**            | An event whose handling fails terminally; quarantined instead of stalling its projection                                                                                                                         | projectionhost v4.5+ DLQ semantics                    |
| **Quarantine vs restart**   | The DLQ contract: Rejection/Corruption failures are QUARANTINED (event skipped, replayable via `ReplayDeadLetters`); Transient/Infrastructure failures are RETRYABLE (worker restarts, never quarantined)        | `EventConfig.DLQ`, projectionhost v4.5.1              |
| **Staleness guard**         | Read-time check that returns a Transient error when projection lag exceeds a budget (read-your-writes)                                                                                                           | `CheckStaleness(budget)`                              |
| **Hub**                     | The realtime module's broadcaster + optional event-store pair                                                                                                                                                    | `realtime.NewHub()`                                   |
| **Replay**                  | Resending missed events to a reconnecting SSE client via `Last-Event-ID`, deduplicated against live delivery                                                                                                     | `realtime.Handler`, `WithStore`                       |
| **Flight recorder**         | go-flightrecorder's ring buffer of recent runtime/trace data; ONE active recorder per process                                                                                                                    | flightrecorder + flightrecorderhealth modules         |
| **Snapshot**                | A captured trace window written for `go tool trace` analysis                                                                                                                                                     | `SnapshotHandler`, trigger middleware                 |
| **Trigger**                 | The predicate deciding when a snapshot fires (error, latency, always, health failure)                                                                                                                            | `fr.TriggerFunc`                                      |
| **Probe**                   | A go-health check set with critical/non-critical classification and background caching                                                                                                                           | health module, `NewProbe`                             |
| **Health dashboard**        | The opt-in go-health-dashboard UI (HTML/JSON/SSE/metrics) mounted by the health module                                                                                                                           | `WithDashboard`                                       |
| **Integration module**      | The never-released `integration/` module pinning PUBLISHED tags to E2E-test exactly what consumers resolve                                                                                                       | Cross-module/cross-repo contracts                     |
| **documentedPins**          | The integration pin contract: every family dependency pinned to its newest PUBLISHED tag, asserted by the `documentedPins` fixture + `scripts/check-pin-drift.sh`                                                | `integration/doc.go`, pin charter                     |
| **Routed verdict**          | A docs-health marker (`→ routed — …`) pointing a resolved item at its LIVE destination; a dead destination fails `scripts/check-routed-destinations.sh`                                                          | Status reports; 9th pre-tag guard                     |
| **Builder**                 | The mutable boot stage: sections, gates, pages, links and slot contributions are recorded on it until `Build` freezes the records; record methods never validate and never return an error                       | appshell `appshell.New(cfg)`                          |
| **Shell**                   | The frozen stage `Build` produces from the records: no mutators, safe for concurrent requests                                                                                                                    | appshell `appshell.Shell`                             |
| **Freeze**                  | The step `Build` performs, turning the records into freshly allocated read-only tables; navigation rows sort by section order (an ungrouped row sorts as order 0), then by nav order, and ties keep record order | appshell `freeze.go`                                  |
| **Page**                    | One destination the shell serves: a pattern, a title, an optional nav entry, a gate requirement and a `Render` that receives the response writer                                                                 | appshell `appshell.Page`                              |
| **Link**                    | A destination the shell does not serve (a login page, another shell's panel), merged into the same navigation and never registered on the router                                                                 | appshell `appshell.Link`                              |
| **Detail page**             | A page without a nav entry: served, never listed                                                                                                                                                                 | appshell `Page.Nav`                                   |
| **Gate**                    | A named function answering a per-request verdict over the pages and links that require it                                                                                                                        | appshell `appshell.Gate`                              |
| **Access verdict**          | The tri-state answer of a gate: Hide (404 without `Wrap` and `Render`, the row is omitted), Lock (the page's render is skipped, the lock view renders), Allow                                                    | appshell `appshell.Access`                            |
| **Section**                 | A navigation group with a label and an order; an ungrouped row sorts as a section with order 0                                                                                                                   | appshell `appshell.Section`                           |
| **Slot**                    | A shell-scoped contribution point: header status, header action, sidebar footer or tail                                                                                                                          | appshell `appshell.Slot`                              |
| **Contributor**             | A value that records its pages and slots on the builder under its own name, so `Build` attributes its problems to that name                                                                                      | appshell `appshell.Contributor`, `Builder.Contribute` |
| **One error gate**          | The rule that only `Build` returns an error: one Rejection listing every problem at once, one line of the form `owner: kind: subject: message`                                                                   | appshell `Builder.Build`, code `appshell.invalid`     |
| **Frame**                   | The full document for one page: head, sidebar, mobile navigation, header bar, banner, content region and tail, as the app's hooks shape them                                                                     | appshell `Shell.Frame`                                |
| **Region**                  | The partial answer for a page: the content alone, wrapped in the content region element for a Datastar request or under `NavBoost`, with the sidebar out of band under `NavBoost`                                | appshell `Shell.Region`                               |
| **Partial**                 | An answer that carries the content alone and never the shell, the slots or a script; it is decided per request                                                                                                   | appshell `Shell.IsPartial`                            |
| **Partial detector**        | The function deciding per request whether the answer is a partial; a nil `Config.Partial` means `ByRuntimeHeader`, and a history-restore request is always a document                                            | appshell `Config.Partial`, `ByRuntimeHeader`          |
| **Policy axis**             | One of the independent `Config` choices: runtimes loaded, navigation wiring, theme, CSP posture, mobile navigation, partial detector                                                                             | appshell `Config`                                     |
| **Navigation policy**       | A per-request hook that receives the gate-passing rows and the surfaces and selects which of them render; it cannot add a row                                                                                    | appshell `Config.NavigationPolicy`                    |
| **Lock view**               | What a locked page renders instead of its content: `Config.LockView`, or the built-in locked card when it is nil; `Config.LockBanner` adds a banner to a locked page's document                                  | appshell `Config.LockView`, `Config.LockBanner`       |
| **appshelltest**            | The test helper package that proves every partial of a shell is script-free by requesting its destinations as htmx partials                                                                                      | appshelltest `TestPartialsScriptFree`                 |

## Entities

Objects with identity and lifecycle.

| Term           | Definition                                                                                               | Context                             |
| -------------- | -------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| `Service`      | Created via config, started, drained, shut down; idempotent shutdown                                     | Lifecycle module                      |
| `Hub`          | Created with options, broadcasts, drains before the server stops                                         | realtime lifecycle                  |
| `Recorder`     | Started once per process, captures snapshots, reset between captures                                     | flightrecorder once-latch semantics |
| `EventService` | Constructed from `EventConfig`, projections started, drained on shutdown                                 | cqrs lifecycle                      |
| `Builder`      | Created from a `Config`, records sections, gates, pages, links and slots, is built into a Shell          | appshell boot stage                 |
| `Shell`        | Built once, then mounted on a Router or used per request by framed handlers through `Frame` and `Region` | appshell frozen stage               |
| `Contributor`  | Mounted through `Contribute` under its name, so `Build` attributes its problems to that name             | appshell composition                |

## Value Objects

Immutable values with meaning.

| Term                   | Definition                                                                                                                                                           | Context                      |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------- |
| `EventID`              | Phantom-typed SSE event identifier used for replay deduplication                                                                                                     | go-sse / go-branded-id       |
| `TriggerContext`       | Immutable snapshot of why a capture fired (Kind, Type, Duration, Err)                                                                                                | flightrecorder               |
| `LogLevel`/`LogFormat` | Typed strings; invalid values are construction errors, not panics                                                                                                    | logger                       |
| Error code             | Namespaced string (`server.drain_hook_failed`, `flightrecorder.recorder_missing`)                                                                                    | go-error-family constructors |
| `PageID`               | Branded string identifying a page or a link, shared by both                                                                                                          | appshell                     |
| `GateName`             | Branded string naming a gate the app declared at boot; empty means public                                                                                            | appshell                     |
| `SectionID`            | String identifying a navigation section; empty means ungrouped                                                                                                       | appshell                     |
| `Slot`                 | String naming a shell-scoped contribution point (header status, header action, sidebar footer, tail)                                                                 | appshell                     |
| `Asset`                | Something a slot needs the document to link: a URL, script or stylesheet, a defer flag and a nonce flag; deduplicated by URL                                         | appshell                     |
| `PageMeta`             | The frozen metadata of a page or link (ID, title, description, icon, href, section, order, active, locked) that the frame, the lock view and the error view are told | appshell                     |
| `NavSelection`         | The navigation policy's answer: which of the given rows render, and whether the sidebar and the mobile navigation render                                             | appshell                     |

## Events

Things that happen in the domain.

| Term                          | Definition                                                                                                | Context                       |
| ----------------------------- | --------------------------------------------------------------------------------------------------------- | ----------------------------- |
| Shutdown phase complete       | The grep-able per-phase log line contract (`ready_flip`, …)                                               | Lifecycle shutdown logging         |
| WorkerFailed                  | Terminal projection-worker failure; the DLQ/flight-recorder hook point                                    | cqrs / projectionhost         |
| Health-check batch            | One round of all probe checks; the flightrecorderhealth intercept point                                   | health / flightrecorderhealth |
| `server.drain_hook_failed`    | Error code on a failing `DrainHooks` error (via `errorfamily.Code`) — consumer-matchable contract         | Lifecycle drain                    |
| `server.shutdown_hook_failed` | Error code on a failing `ShutdownHooks` error (via `errorfamily.Code`) — consumer-matchable contract      | Lifecycle shutdown                 |
| `server.shutdown_failed`      | Error code when the listener/server close itself fails                                                    | Lifecycle shutdown                 |
| `server.listen_failed`        | Synchronous classified error from `Start` when the port cannot bind                                       | Lifecycle startup                  |
| `appshell.invalid`            | Error code of the Rejection `Build` returns when it found problems in the records or the `Config`         | appshell build                |
| `appshell.route_rejected`     | Error code when `Mount` or `MuxRouter` got a pattern the router refused; routes registered before it stay | appshell mounting             |
| `appshell.partial_script`     | Error code when a partial answer carrying a script element was refused and took the error path            | appshell partials             |
| `appshell.slot_render_failed` | Error code when a slot contribution failed to render with an error that was no family error               | appshell slots                |

## Commands

Actions the system performs.

| Term                | Definition                                                                    | Context          |
| ------------------- | ----------------------------------------------------------------------------- | ---------------- |
| `Dispatch`          | Run a command through the cqrs middleware chain                               | cqrs C/Q facade  |
| `ReplayDeadLetters` | Pure retry of quarantined events into their projections                       | DLQ admin        |
| `ResetProjection`   | Rewind a projection checkpoint (optionally purging DLQ)                       | DLQ admin        |
| `Build`             | Freeze the records into a Shell, or return one Rejection naming every problem | appshell boot    |
| `Mount`             | Register every served page on a Router, in registration order; never a Link   | appshell routing |
| `Contribute`        | Run a Contributor's `Mount` on the builder under the contributor's name       | appshell boot    |

## Bounded Contexts

| Context                   | Description                                                                                                                 |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| Lifecycle (HTTP service)     | Server, middleware, drain, health endpoints, logging                                                                        |
| CQRS                      | Events, commands, queries, projections, engines, checkpoints                                                                |
| Realtime                  | SSE transport: hubs, streams, replay, heartbeats                                                                            |
| Telemetry                 | otel providers/spans/metrics, flight recorder snapshots, trace-correlated logs                                              |
| Health                    | Probes, criticality, dashboards, drain lockstep                                                                             |
| UI composition (appshell) | Pages, links, sections, gates and slots frozen into a shell that projects the navigation and answers documents and partials |

---

> **How to use this file:**
>
> - Keep terms concise — one clear sentence per definition
> - Update when new domain concepts emerge
> - Use these terms consistently in code, docs, and conversations
> - When in doubt about a word's meaning, check here first
