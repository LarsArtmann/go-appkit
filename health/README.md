# go-appkit/health

Production-grade health checks and a real-time status dashboard for
[go-appkit] services, in one wiring call. Bridges [go-health] — the
three-probe Kubernetes health-check SDK (liveness, readiness, startup with
critical/non-critical classification, background caching, shutdown
awareness) — and [go-health-dashboard] — the real-time HTML dashboard with
SSE updates, trend history, Prometheus exposition, and webhooks — into
appkit's lifecycle.

> The dashboard serializes with `encoding/json/v2` (default-on since the
> Go 1.26 floor — no GOEXPERIMENT prefix needed) and depends on go-sse.
>
> Since health v0.3.1 (templ-components v1.26.0 alignment) the rendered
> dashboard markup wraps scroll regions in `role="region"` containers for
> screen-reader navigation; the CSV/export wire surfaces are byte-identical.

## Why

appkit's default `/health`, `/health/live`, `/health/ready` answer _is the
process up_ with a two-state JSON. This module upgrades the health surface
to answer _is the app actually usable_:

| Concern                             | Default endpoints | With this module                         |
| ----------------------------------- | ----------------- | ---------------------------------------- |
| Critical vs non-critical services   | —                 | fail (503) vs warn (200, degraded)       |
| Per-check results                   | —                 | named checks with errors in the response |
| Background caching (kubelet storms) | —                 | 1s refresh, lock-free reads              |
| Startup latch (slow boots)          | —                 | `/startupz`, one-way latch               |
| Real-time dashboard                 | —                 | `/health` HTML + SSE, trend, dark mode   |
| Prometheus exposition               | —                 | `/health/metrics` (opt-in)               |
| Webhooks on transitions             | —                 | change-only JSON pushes (opt-in)         |
| Drain coherence                     | appkit probe only | probe `/readyz` flips 503 in lockstep    |

## Quick start

```go
no := false

checks := map[string]appkithealth.CheckFunc{
	"database": func(ctx context.Context) error { return db.PingContext(ctx) },
	"cache":    func(ctx context.Context) error { return cache.PingContext(ctx) },
}

probe := appkithealth.NewProbe(checks, health.WithCriticalServices("database"))

mounted, err := appkithealth.New(probe, appkithealth.WithDashboard(
	dashboard.WithTrend(300),
	dashboard.WithMetrics(true),
))
if err != nil {
	return // handle construction failure
}

cfg := appkit.DefaultServiceConfig()
cfg.RegisterHealth = &no // this module serves the richer health surface
cfg.DrainHooks = append(cfg.DrainHooks, func(context.Context) error {
	mounted.Drain() // /readyz → 503 at the start of the drain window
	return nil
})
cfg.ShutdownHooks = append(cfg.ShutdownHooks, mounted.Shutdown)

svc, err := appkit.NewService(cfg)
if err != nil {
	return // handle construction failure
}

mounted.RegisterRoutes(svc.Mux)

ctx := context.Background()
_ = mounted.Start(ctx) // probe cache + dashboard pusher; initial batch runs synchronously
_ = svc.Run(ctx)       // blocks until SIGINT/SIGTERM
```

Routes served: `/healthz`, `/readyz`, `/startupz` (JSON probes), `/health`
(dashboard HTML; JSON with `Accept: application/json`), `/health/sse`,
`/health/metrics`, `/favicon.svg`. Without `WithDashboard`, only the probe
routes are registered and appkit's default endpoints can stay enabled.

No build-version endpoint is mounted on that dashboard-less path: go-health's
default route set includes `GET /version`, which would collide with appkit's
own `/version`. To serve one from the probe anyway, stamp it
(`NewProbe(checks, health.WithVersion(v))`) and ask for the route explicitly
with `WithProbeRoutes(health.Routes{Version: "GET /build-info"})` — on an
unstamped probe go-health refuses that registration at boot rather than
serving an empty version.

A runnable demo (critical check + flapping non-critical check) lives in
[`example/`](example/): `GOWORK=off GOEXPERIMENT=jsonv2 go run ./example`.

## Without the dashboard: compose readiness via ReadyCheck

Without `WithDashboard` the probe routes (`/healthz`, `/readyz`, `/startupz`)
coexist with appkit's default `/health` endpoints — no `RegisterHealth: &false`
needed. Wire `mounted.Ready` into `ServiceConfig.ReadyCheck` so a failing
critical check gates appkit's `/health/ready` too, not just the module's own
`/readyz`:

```go
cfg := appkit.DefaultServiceConfig() // RegisterHealth stays unset (or &true)
cfg.ReadyCheck = mounted.Ready
cfg.DrainHooks = append(cfg.DrainHooks, func(context.Context) error {
	mounted.Drain()

	return nil
})
cfg.ShutdownHooks = append(cfg.ShutdownHooks, mounted.Shutdown)

mounted.RegisterRoutes(svc.Mux)
```

With this wiring a failing critical dependency surfaces as 503 on BOTH
readiness surfaces (the probe's refresh loop updates `mounted.Ready`'s cache),
and the drain hook keeps both at 503 for the whole drain window. Pinned end to
end by `TestHealthStackThroughAppkitService` in the integration module.

## Binary readiness for load balancers: WithStrictReadiness

The graded readiness surface (`/readyz` by default) keeps 200 when a
non-critical check fails: it only downgrades the roll-up to a warn. Load
balancers and Kubernetes readiness probes usually cannot read grades; they
must pull traffic on ANY failing check. Since health v0.4.0,
`WithStrictReadiness(path string) MountOption` mounts a second readiness
surface at the given path beside the graded one: it answers 503 whenever any
check is not passing, non-critical failures included. The response body is
the probe's own; only the status tightens.

```go
checks := map[string]appkithealth.CheckFunc{
	"database": func(ctx context.Context) error { return db.PingContext(ctx) },
	"crm":      func(ctx context.Context) error { return crm.Token(ctx) },
}

probe := appkithealth.NewProbe(checks, health.WithCriticalServices("database"))

mounted, err := appkithealth.New(probe, appkithealth.WithStrictReadiness("GET /readyz-strict"))
if err != nil {
	return err
}

mounted.RegisterRoutes(svc.Mux)
```

Only `database` is critical here, so a `crm` outage keeps `/readyz` at 200
(warn) while `GET /readyz-strict` answers 503. Pinned by
`TestWithStrictReadiness_RegradesNonCriticalFailures` and
`TestWithStrictReadiness_PassesWhenEveryCheckPasses`. One probe, two gradings:
the strict route regrades the same readiness response the graded route serves,
so the dashboard and the probe routes keep their lenient view while drain
fails both surfaces.

## Drain ordering, in one picture

```
SIGTERM ─▶ readyProbe=false ─▶ DrainHooks ─▶ DrainDelay ─▶ connections close ─▶ ShutdownHooks
                                    │
                                    └─ mounted.Drain(): probe shutting-down → /readyz 503
                                       (every readiness surface down for the WHOLE drain window)
```

## API

| Symbol                             | Purpose                                                                                                                                                                                                                                                                                                                                        |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NewProbe(checks, opts...)`        | Injector-free go-health probe: per-check `CheckFunc` map, concurrent batches, per-check self-timing (`duration_ns` in every response), per-check panic isolation, deadline-bound checks (a ctx-ignoring check fails closed at the batch deadline). SDK options pass through (`WithCriticalServices`, `WithTimeout`, `WithRefreshInterval`, …). |
| `New(probe, opts...)`              | Lifecycle handle without routes — the primary appkit flow (config references the handle before the mux exists).                                                                                                                                                                                                                                |
| `Mounted.RegisterRoutes(mux)`      | Registers probe routes (and dashboard routes with `WithDashboard`).                                                                                                                                                                                                                                                                            |
| `Mount(mux, probe, opts...)`       | `New` + `RegisterRoutes` for muxes that already exist.                                                                                                                                                                                                                                                                                         |
| `Mounted.Start(ctx)`               | Initial synchronous batch + background refresh + dashboard pusher.                                                                                                                                                                                                                                                                             |
| `Mounted.Drain()`                  | Probe → shutting-down: every readiness surface 503, liveness stays 200.                                                                                                                                                                                                                                                                        |
| `Mounted.Shutdown(ctx)`            | Drain + stop pusher/refresh loop. Idempotent.                                                                                                                                                                                                                                                                                                  |
| `Mounted.Ready()`                  | Cached readiness verdict — pass as `ServiceConfig.ReadyCheck` if you keep appkit's endpoints.                                                                                                                                                                                                                                                  |
| `Mounted.Probe()` / `.Dashboard()` | Escape hatches for advanced wiring (webhooks, middleware, accessors).                                                                                                                                                                                                                                                                          |

## Gotchas

- **Set `RegisterHealth: &false` with the dashboard** — the dashboard serves
  `/health` by default; the mux panics on the duplicate registration if you
  forget. Without the dashboard, appkit's defaults and this module's probe
  routes coexist peacefully.
- **No `GET /` catch-all with the dashboard** — the dashboard registers
  method-agnostic routes (`/health`), and Go's ServeMux precedence rules
  panic on `GET /` vs `/health`. Register your root handler without a method.
- **Checks must honor their context** — they receive the batch's
  timeout-bounded context (5s default); a check that ignores cancellation
  stalls its whole batch until the deadline.
- **Eagerly exercise lazily-initialized dependencies** — a check that only
  lazily connects on first use reports pass on a cold process. Ping for real.
- **One dashboard per process is plenty** — one probe can carry all checks;
  go-health's `aggregate` merges multi-probe setups if you outgrow that.
- **Import aliasing** — this package and the SDK are both named `health`.
  Alias this module (`appkithealth "github.com/larsartmann/go-appkit/health"`)
  when you also import `github.com/larsartmann/go-health`.
- **The dashboard SSE stream wants `WriteTimeout: appkit.NoTimeout`** — the
  dashboard's live view rides `GET /health/sse`, and the appkit default
  `WriteTimeout` (30s) cuts the stream every 30s. The browser reconnects
  automatically, so the default is degraded-but-working; for a stable live
  view, set `WriteTimeout: appkit.NoTimeout` (keep `ReadHeaderTimeout` and
  `IdleTimeout` on — appkit's defaults already do). Verified live
  2026-09-16: the example holds the stream across multiple push intervals.
- **The default appkit stack sets NO Content-Security-Policy**, so the
  dashboard's scripts (Datastar bundle + Tailwind via CDN, plus inline
  bootstrap) execute unblocked — verified 2026-09-16 (response carries
  `X-Frame-Options`/`nosniff` only). The inverse is the real risk: if you
  adopt a strict CSP (e.g. httputil's `RecommendedCSP`, `script-src 'self'`),
  the CDN scripts and inline bootstrap are BLOCKED and the dashboard renders
  as a static page. For hardened deployments, pair a nonce-carrying CSP with
  the dashboard's nonce bootstrap (go-health-dashboard v0.8.1+) and
  self-host/vendor the two CDN scripts. The runnable composition lives in
  the example: `go run ./example -hardened` serves the dashboard behind
  `DashboardHardenedPreset` + a strict `security.BuildCSP` middleware
  (per-request nonce) — the same composition the integration module's
  hardened-dashboard test pins.

## Integration with flightrecorderhealth

`flightrecorderhealth.Trigger` auto-captures flight-recorder traces on
health-check failures. It plugs into go-health's _recorder path_, which
requires a samber/do injector — build the probe with the SDK's
`health.New(injector, health.WithHealthRecorder(trigger))` instead of
`NewProbe` (whose explicit batch function bypasses the recorder, by design).
`flightrecorderhealth.NewCheckable(rec)` also registers the recorder's own
state as a check. See that module's README for the full wiring.

[go-appkit]: https://github.com/larsartmann/go-appkit
[go-health]: https://github.com/larsartmann/go-health
[go-health-dashboard]: https://github.com/larsartmann/go-health-dashboard

## Build & verify

```bash
cd health
GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1
GOWORK=off GOTOOLCHAIN=go1.27.5 go vet ./... && GOWORK=off GOTOOLCHAIN=go1.27.5 go build ./...
golangci-lint run ./...        # from this directory
```

`GOTOOLCHAIN=go1.27.5` is pinned below as the tested toolchain
(the repo floor is `go 1.27`; module go.mods carry their dependency-forced tidy minimums). `GOWORK=off` makes the run
hermetic: the module resolves exactly what its own go.mod pins,
via the module proxy — how consumers resolve it.

The `example/` demo runs against PUBLISHED lifecycle tags (no replace directives);
`PORT` env overrides the port, `-hardened` switches the dashboard preset.
