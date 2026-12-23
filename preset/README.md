# appkit/preset

One-call composition of the go-appkit family: `preset.New` boots a service
with the always-on spine plus opt-in legs, driven by five frozen environment
switches with explicit-code-wins precedence.

## What joins the service

**Spine (always on):** the lifecycle module's `appkit.Service` (lifecycle, middleware stack),
`systemd.Install` sd_notify (no-op outside systemd), health probe + real-time
dashboard (the dashboard owns the health surface: `/health` + `/healthz`
`/readyz` `/startupz`; with `Config.NoDashboard` the lifecycle module's own `/health` family
mounts instead), pretty error pages (opt-out via env),
`appkit.RegisterClassifications()`, and the version stamp (`GET /version` +
build-info label) when `Config.Version` is set.

**Lifecycle hooks pass through, consumer first:** `Config.StartHooks`,
`Config.DrainHooks`, and `Config.ShutdownHooks` run before the preset's own
spine closures in every phase (health Mounted start/drain, realtime hub
drain, otel provider flush), so consumer shutdown work is still covered by
traces.

**Streams the preset mounts outlive `Timeouts.WriteTimeout`:** the dashboard's
SSE route and the realtime stream are exempt from the service's write timeout
(both the connection deadline and the timeout middleware's context deadline),
so each runs until the client goes away or the service drains; every other
route keeps the deadline. Drain ends them before the server waits on
connections: the dashboard's pusher stops and the realtime hub closes its
subscribers.

**Legs (env-driven, code overridable):** see the grammar table below.

## Env grammar (frozen)

| Switch              | Values                       | Absent | Meaning                                                                                   |
| ------------------- | ---------------------------- | ------ | ----------------------------------------------------------------------------------------- |
| `APPKIT_OTEL`       | `on` \| `off`                | off    | otel tracing: Setup + middleware + shutdown flush                                         |
| `APPKIT_REALTIME`   | `on` \| `off`                | off    | SSE hub mounted at `/events` (configurable pattern) through the route registry, so listed |
| `APPKIT_ERRORPAGES` | `on` \| `off`                | on     | spine member, opt out with `off`                                                          |
| `APPKIT_SECURITY`   | `none`\|`standard`\|`strict` | none   | security profile (see below)                                                              |
| `APPKIT_UI`         | `on` \| `off`                | off    | framed UI leg: consumer pages through `Config.UI` in the appshell frame                   |

Invalid values fail fast at `New` with a Rejection naming the variable.

**Explicit code wins over env, both directions:** a nil leg field in `Config`
means the env switch decides; a non-nil leg decides itself via its `Enabled`
field and the env var's value is ignored for that leg (an invalid one still
rejects).

## Security profiles

- `standard`: `security.SecurityHeaders` (production posture) + `BodyLimit`
  (1 MiB default, configurable).
- `strict`: standard + `security.OriginCheck`; `Config.Security.Origins` is
  REQUIRED and boot rejects without it.

## UI leg

`APPKIT_UI=on` (or `Config.UI` set in code) mounts a framed UI over
`go-appkit/appshell`: your pages render inside the shell's sidebar and
header document, each registered through `svc.Handle`, so it is served and
listed. Appkit contributes its own pages onto the same shell: a status page
and a header pill reading the probe's cached verdict, a routes page under
the endpoint listing's own guard, and a version pill in the sidebar footer
— listed last in a closing `Operations` section, so your pages come first.

```go
svc, err := preset.New(preset.Config{
    Addr: ":8080",
    UI: &preset.UIConfig{
        Enabled:      true,
        Contributors: []appshell.Contributor{myPages{}},
    },
})
```

- The switch alone never boots an appless shell: `APPKIT_UI=on` with no
  `Config.UI` (or with no contributors) rejects at `New` with
  `preset.ui_no_pages`. A page on a pattern the mux already owns (the
  error-pages catch-all takes `/`) rejects with `preset.ui_mount_failed`.
- Under `standard` and `strict` the leg adds a nonce and policy middleware
  (one nonce per request, named by the `Content-Security-Policy` it sends)
  ahead of a CSRF guard (token-less mutations are 403); `none` runs the
  guard alone. `UIConfig.NoCSRF` drops the guard.

## Health probe and dashboard options

The health module's own options pass through in code:

- `Config.HealthOptions` (`github.com/larsartmann/go-health` options) reach
  the probe after the preset's version stamp.
  `gohealth.WithCriticalServices("db")` is the one that turns a failing
  dependency into a 503 on every readiness surface of the service (`/readyz`,
  and `/health/ready` under `NoDashboard`); every other failing check is
  warn-only and stays 200.
- `Config.DashboardOptions` (`github.com/larsartmann/go-health-dashboard`
  options) reach the dashboard when it is mounted: `WithEmbeddedDatastarSDK`
  (a same-origin SDK, no CDN and no CSP exception), `WithTitle`, `WithBasePath`,
  `WithMiddleware`, ... Under `NoDashboard` they are inert. A `WithMiddleware`
  among them is composed with the preset's own dashboard guard, never replaced.

```go
svc, err := preset.New(preset.Config{
	Addr: ":8080",
	HealthChecks: map[string]health.CheckFunc{
		"db": db.Ping, // func(context.Context) error
	},
	HealthOptions:    []gohealth.Option{gohealth.WithCriticalServices("db")},
	DashboardOptions: []dashboard.Option{dashboard.WithEmbeddedDatastarSDK()},
})
```

## Quick start

```go
svc, err := preset.New(preset.Config{
    Addr:    ":8080",
    Version: "1.2.3",
})
if err != nil {
    log.Fatal(err)
}
// Register routes through the service: the mount and the endpoint-listing
// entry are one declaration. Specific patterns win over the error-pages
// catch-all per stdlib ServeMux precedence.
err = svc.HandleFunc("GET /hello", func(w http.ResponseWriter, _ *http.Request) {
    w.Write([]byte("hello"))
}, "Say hello")
if err != nil {
    log.Fatal(err)
}
if err := svc.Run(ctx); err != nil {
    log.Fatal(err)
}
```

Boot with telemetry and the standard security profile:

```bash
APPKIT_OTEL=on APPKIT_SECURITY=standard OTEL_EXPORTER_OTLP_ENDPOINT=https://otel.example:4317 ./myapp
```

The preset never invents credentials: `Config.Metrics` passes through to
`appkit.ServiceConfig.Metrics` verbatim (nil disables the metrics surface).

`Config.Endpoints` passes through the same way (`appkit.ServiceConfig.Endpoints`):
set it in code to mount `GET /endpoints`, the live route table, behind Basic
Auth, your own `Guard`, or an explicit `AllowUnauthenticated`. No env switch
turns it on (the grammar below is frozen). The listing carries lifecycle routes,
the realtime stream, and every route registered through `svc.HandleFunc` /
`svc.Handle`. Known gap: the health surface and the error-pages catch-all
register on the mux through their own modules, so they are served but not
listed.

## Build & verify

```bash
cd preset && GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1
```

vet/build with the same prefix; lint from this directory
(`golangci-lint run ./...`, one module at a time; concurrent runs race on the
shared build cache).

## Design

Grammar freeze, posture table, conflict-matrix plan:
`docs/planning/2026-11-06_appkit-preset-design-note.md` (repo root).

UI leg design note (grammar, guards, release shape):
`docs/planning/2026-12-09_19-55_appkit-preset-ui-leg-design-note.md`.
