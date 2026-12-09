# appkit/preset

One-call composition of the go-appkit family: `preset.New` boots a service
with the always-on spine plus opt-in legs, driven by four frozen environment
switches with explicit-code-wins precedence.

## What joins the service

**Spine (always on):** core `appkit.Service` (lifecycle, middleware stack),
`systemd.Install` sd_notify (no-op outside systemd), health probe + real-time
dashboard (the dashboard owns the health surface: `/health` + `/healthz`
`/readyz` `/startupz`; with `Config.NoDashboard` core's own `/health` family
mounts instead), pretty error pages (opt-out via env),
`appkit.RegisterClassifications()`, and the version stamp (`GET /version` +
build-info label) when `Config.Version` is set.

**Lifecycle hooks pass through, consumer first:** `Config.StartHooks`,
`Config.DrainHooks`, and `Config.ShutdownHooks` run before the preset's own
spine closures in every phase (health Mounted start/drain, realtime hub
drain, otel provider flush) — so consumer shutdown work is still covered by
traces.

**Legs (env-driven, code overridable):** see the grammar table below.

## Env grammar (frozen)

| Switch              | Values                       | Absent | Meaning                                                                                   |
| ------------------- | ---------------------------- | ------ | ----------------------------------------------------------------------------------------- |
| `APPKIT_OTEL`       | `on` \| `off`                | off    | otel tracing: Setup + middleware + shutdown flush                                         |
| `APPKIT_REALTIME`   | `on` \| `off`                | off    | SSE hub mounted at `/events` (configurable pattern) through the route registry, so listed |
| `APPKIT_ERRORPAGES` | `on` \| `off`                | on     | spine member — opt out with `off`                                                         |
| `APPKIT_SECURITY`   | `none`\|`standard`\|`strict` | none   | security profile (see below)                                                              |

Invalid values fail fast at `New` with a Rejection naming the variable.

**Explicit code wins over env, both directions:** a nil leg field in `Config`
means the env switch decides; a non-nil leg decides itself via its `Enabled`
field and the env var is ignored for that leg.

## Security profiles

- `standard`: `security.SecurityHeaders` (production posture) + `BodyLimit`
  (1 MiB default, configurable).
- `strict`: standard + `security.OriginCheck` — `Config.Security.Origins` is
  REQUIRED and boot rejects without it.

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
turns it on (the grammar below is frozen). The listing carries core routes,
the realtime stream, and every route registered through `svc.HandleFunc` /
`svc.Handle`. Known gap: the health surface and the error-pages catch-all
register on the mux through their own modules, so they are served but not
listed.

## Build & verify

```bash
cd preset && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1
```

vet/build with the same prefix; lint from this directory
(`golangci-lint run ./...`, one module at a time — concurrent runs race on the
shared build cache).

## Design

Grammar freeze, posture table, conflict-matrix plan:
`docs/planning/2026-11-06_appkit-preset-design-note.md` (repo root).
