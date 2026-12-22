# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Health and dashboard option passthrough (go-appkit#108).**
  `Config.HealthOptions` (`go-health` options) reach the probe after the
  preset's own version stamp, so a consumer option wins where they overlap;
  `Config.DashboardOptions` (`go-health-dashboard` options) reach the
  dashboard when it is mounted and are inert under `NoDashboard` (kept for
  the day the dashboard is turned back on). `gohealth.WithCriticalServices`
  now reaches a preset service, and its verdict lands on every readiness
  surface: under `NoDashboard` core's `/health/ready` ANDs the consumer's
  `ReadyCheck` with the probe's `Ready()` (before, only `/readyz` could
  fail). A `dashboard.WithMiddleware` among the options is composed with
  the preset's own dashboard guard, never replaced by it (the dashboard's
  option is last-wins, so the preset recovers the consumer's middleware
  from a throwaway `dashboard.Config` and wraps around it).
  `go-health-dashboard` becomes a direct require. Pinned by
  `TestHealthOptions_ReachEveryReadinessSurface` (four rows),
  `TestHealthOptions_UnknownCriticalServiceFailsStart`,
  `TestDashboardOptions_ReachTheDashboard` and
  `TestDashboardOptions_AreInertWithoutDashboard` in
  `healthoptions_test.go`.

### Fixed

- **The SSE streams the preset mounts are no longer cut at WriteTimeout
  (go-appkit#109).** Two mechanisms cut the dashboard's `/health/sse` and
  the realtime `/events` at `Timeouts.WriteTimeout` (30s by default): the
  connection's write deadline and the context deadline of core's
  default-stack timeout middleware. The preset now captures the server's
  own writer and request context in its outermost middleware
  (`captureStreamExemption`; the otel middleware, when on, sits inside it)
  and serves both streams through `exemptStream`: the write deadline is
  released through the captured writer (the default stack's Logging
  recorder hides the connection from inside) and the handler sees a
  context without the timeout's deadline that still ends when the client
  goes away. Every other route keeps the deadline. The dashboard's SSE
  route is exempted by its resolved path (learned after the mount, so a
  base path or custom routes work); the realtime handler is wrapped
  directly. Pinned by `TestStreams_OutliveWriteTimeout` (both streams
  deliver an event after three write timeouts),
  `TestWriteTimeout_StillCutsPlainRoutes` and
  `TestDashboardStream_ConsumerMiddlewareIsComposed` in `stream_test.go`.

- **Graceful shutdown ends the dashboard's streams and stops the probe
  loop (found while fixing go-appkit#109).** Nothing stopped the
  dashboard's pusher at drain, so a graceful shutdown with an open
  dashboard stream waited out the whole `ShutdownTimeout` and failed with
  `server.shutdown_failed`; and `Mounted.Shutdown` was never wired, so the
  probe's refresh loop (StartHooks receive `context.Background()`)
  outlived every shut-down service. The drain phase now calls
  `Dashboard.Shutdown()` (the live streams end; the probe's loop keeps
  running through the drain window) and the ShutdownHooks run
  `Mounted.Shutdown`. Pinned by `TestDashboardStream_EndsAtDrain` (shutdown
  with an open stream: a few milliseconds against a 3s budget) and
  `TestProbeLoop_StopsAtShutdown` in `streamlifecycle_test.go`.

## [0.2.0] - 2026-12-19

### Added

- Endpoint listing passthrough: `Config.Endpoints` passes through verbatim
  to core's opt-in route listing, `GET /endpoints`
  (`appkit.ServiceConfig.Endpoints`). It is enabled in code only: nil mounts
  no listing, and no env switch turns it on (the grammar is frozen). The
  listing demands auth unless the config says otherwise (Basic Auth by
  default, a `Guard` replaces it, `AllowUnauthenticated` is the explicit
  opt-out). Known gap inherited from the mux: the health surface and the
  error-pages catch-all register through their own modules, so they are
  served but absent from the listing; core routes, the realtime stream, and
  every consumer route registered through the Service are listed. Pinned by
  `TestEndpoints_ListingCarriesCoreRealtimeAndConsumerRoutes`.

- Framed UI leg (opt-in): `Config.UI` plugs a consumer's pages into the
  `go-appkit/appshell` frame. `UIConfig.Contributors` record their pages on
  an appshell `Builder`, and `Shell.Mount` registers each one through
  `Service.Handle`, so a page is a served and listed route. Appkit's own
  contributors ride the same leg: a status page and a header pill reading
  the probe's cached verdict, a routes page under the listing's own guard,
  and a version pill in the footer, listed last in a closing Operations
  section so consumer pages come first. The switch is
  `APPKIT_UI` (`on|off`, absent is off) under the explicit-code-wins
  precedence: nil `Config.UI` lets the switch decide, non-nil decides
  itself through `UIConfig.Enabled`; an invalid value rejects at `New` as
  `preset.env_invalid`. Boot Rejections: the leg on with a nil or
  contributor-less `Config.UI` is `preset.ui_no_pages` (also when only
  `APPKIT_UI=on` is set: the pages are the consumer's); a page on a pattern
  already on the mux (the error-pages catch-all owns `/`) fails as
  `preset.ui_mount_failed` around appshell's `route_rejected`; a `Build`
  Rejection fails `New` unchanged (`appshell.invalid`). The request path
  adds a guard chain inside the security profile's middlewares: `standard`
  and `strict` add a nonce and policy middleware (one nonce per request,
  named by the `Content-Security-Policy` it sends) ahead of the CSRF guard,
  `none` runs the guard alone; the guard joins under every profile unless
  `UIConfig.NoCSRF` is set. Pinned by the seven `TestUI_*` tests in
  `ui_test.go`, the eight `TestUIContributors_*` tests in
  `uicontributors_test.go`, the `APPKIT_UI` rows in `env_test.go`, and
  `TestConflictMatrix_UI` (twelve rows: the six-row grammar under the
  dashboard and under `NoDashboard`).

### Changed

- The realtime stream now mounts through the service's route registry
  (`svc.Handle` with the listing summary, previously
  `realtime.Mount(svc.Mux, ...)`): same pattern, same handler, so the
  listing carries it like every other route. This is the consumer-visible
  behavior change: `mountRealtime`'s refusal now fails `preset.New` with a
  Rejection (`preset.realtime_mount_failed`) instead of being impossible to
  report (previously a ServeMux panic at registration).

- Dependency sweep onto the 2026-12-07 family tags: core `v0.13.1` → `v0.14.0`,
  errorpages `v0.1.3` → `v0.1.4`, health `v0.3.2` → `v0.4.0`, otel `v0.4.0` →
  `v0.4.1`, realtime `v0.2.0` → `v0.2.1`, security `v0.3.0` → `v0.3.1`, systemd
  `v0.2.0` → `v0.2.1`. No API change.

## [0.1.2] - 2026-12-07

### Fixed

- `Config.NoDashboard: true` no longer panics at boot once go-health >= v0.9
  is in the graph (go-appkit#85). Two causes, both removed: the preset never
  stamped the probe, and the dashboard-less mount rode go-health's
  `DefaultRoutes()`, whose `GET /version` panics at registration on an
  unstamped probe (and collides with the spine's own `GET /version` on a
  stamped one). `preset.New` now stamps the probe with `Config.Version` —
  every probe response carries the build and the dashboard's version card
  lights up — and requests the probe routes without the version endpoint, so
  `/version` stays the spine's route. Pinned by `TestNew_NoDashboard`.
- `APPKIT_SECURITY=strict` no longer boots the standard profile
  (go-appkit#84). The env grammar resolved the profile but never passed it
  to the middleware builder, so an env-selected strict boot was
  byte-identical to a standard one — no OriginCheck, and the
  origins-required Rejection never fired. The resolved profile now reaches
  the builder: strict via env owes `Config.Security.Origins` exactly like
  strict via code (`preset.strict_origins_missing` otherwise, naming the
  code path that can supply origins — the frozen env grammar carries none).
  Ruling recorded on `SecurityConfig.Profile`: `Enabled: false` turns the
  leg off and leaves the profile inert. Pinned by
  `TestSecurity_EnvStrict_RejectsWithoutOrigins`.

### Changed

- Dependency sweep: `httputil` v1.8.0 → v1.9.0, `go-sse` v0.6.2 → v0.7.0,
  `go-health` v0.10.0 (now a direct require, for the version stamp),
  `go-health-dashboard` v0.13.3, `templ-components` v1.27.2.

## [0.1.1] - 2026-11-13

### Fixed — realtime hub drains in DrainHooks, not ShutdownHooks (graceful-shutdown deadlock with open SSE streams)

- `preset.New` wired the realtime hub's graceful `Shutdown` into
  `ShutdownHooks`, which core runs AFTER `server.Shutdown` has released the
  connections. With an open SSE stream the bounded server wait (default
  `ShutdownTimeout` 15s) always expired first — `graceful shutdown complete
  result=error`, `server.shutdown_failed: context deadline exceeded` — and the
  hub's own contract ("call this BEFORE shutting down the HTTP server so
  browsers auto-reconnect to another instance") was never met. The
  pre-swap core (≤ v0.11.0) masked the wrong-bucket placement with a
  deadline-less server wait that hung until the client's own connection died.
- The hub drain now joins `DrainHooks` (streams terminate while the server
  still serves; `server.Shutdown` then sees idle connections), and the otel
  provider flush stays in `ShutdownHooks` (spans still cover the final
  in-flight requests). Pinned by `TestRealtime_StreamsEvents` (graceful
  shutdown WITH an open stream): shutdown now completes in ~2ms instead of
  burning the 15s deadline. Error classification unchanged
  (`preset.realtime_shutdown_failed`).
- Surfaced by the 2026-11-07 core v0.12.0 composition swap once the 2026-11-08
  daemon dependency bump (e1a1b55) moved the module onto it; the bump's CI run
  was never verified (the session-close ritual gap), so master's `test
  (./preset)` job stayed red from 2026-11-08 to 2026-11-13.

## [0.1.0] - 2026-11-06

### Added — initial module (SUPERB v12 P-train, the composition preset)

- `New(Config)` one-call composition: always-on spine — core `appkit.Service`
  (Server-Timing default stack, RegisterClassifications), `systemd.Install`
  sd_notify, health probe + real-time dashboard (owns the `/health` surface:
  `/health`, `/healthz`, `/readyz`, `/startupz`; core's own health family
  mounts only under `Config.NoDashboard`), pretty error pages, and the
  version stamp (`GET /version`) when `Config.Version` is set.
- Env-driven legs with explicit-code-wins precedence (nil leg field = the env
  switch decides; non-nil leg decides itself): `APPKIT_OTEL` (provider Setup +
  middleware + shutdown flush), `APPKIT_REALTIME` (SSE hub at `/events`,
  configurable pattern, hub exposed via `RealtimeConfig.Hub` out-field),
  `APPKIT_ERRORPAGES` (spine member, default on), `APPKIT_SECURITY`
  (`none`/`standard`/`strict`; strict requires `SecurityConfig.Origins` and
  rejects at boot without it). Invalid values fail fast at `New` with a
  Rejection naming the variable.
- Lifecycle hook passthrough, consumer-first: `Config.StartHooks` /
  `DrainHooks` / `ShutdownHooks` run before the preset's spine closures in
  every phase (health Mounted start/drain, realtime hub drain, otel provider
  flush) — consumer shutdown work stays covered by traces.
- `Config.Metrics` passes through to core verbatim; the preset never invents
  credentials (nil = no metrics surface).
- Test suite pins the whole contract (spine, hooks, env grammar, leg
  matrix, metrics passthrough, graceful SSE shutdown); example app = 35 LOC.
