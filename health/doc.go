// Package health bridges go-appkit services with [go-health], the
// three-probe health-check SDK (liveness, readiness, startup with
// critical/non-critical classification, background caching, and shutdown
// awareness), and — optionally — [go-health-dashboard], the real-time HTML
// dashboard with SSE updates, trend history, Prometheus exposition, and
// webhooks.
//
// The module has NO dependency on the lifecycle module: Mount works on any
// *http.ServeMux, and the lifecycle handles wire into ServiceConfig.DrainHooks
// and ServiceConfig.ShutdownHooks as plain functions. Consumers alias the
// import (appkithealth is the convention) when they also import the SDK.
//
// Unqualified health.* references in this documentation mean the go-health
// SDK.
//
// # Quick start
//
//	no := false
//
//	checks := map[string]appkithealth.CheckFunc{
//		"database": func(ctx context.Context) error { return db.PingContext(ctx) },
//		"cache":    func(ctx context.Context) error { return cache.PingContext(ctx) },
//	}
//
//	probe := appkithealth.NewProbe(checks, health.WithCriticalServices("database"))
//
//	mounted, err := appkithealth.New(probe, appkithealth.WithDashboard(
//		dashboard.WithTrend(300),
//		dashboard.WithMetrics(true),
//	))
//	// ...
//
//	cfg := appkit.DefaultServiceConfig()
//	cfg.RegisterHealth = &no // this module serves the richer health surface
//	cfg.DrainHooks = append(cfg.DrainHooks, func(context.Context) error {
//		mounted.Drain()
//		return nil
//	})
//	cfg.ShutdownHooks = append(cfg.ShutdownHooks, mounted.Shutdown)
//
//	svc, err := appkit.NewService(cfg)
//	// ...
//
//	mounted.RegisterRoutes(svc.Mux)
//
//	ctx := context.Background()
//	if err := mounted.Start(ctx); err != nil { // probe cache + dashboard pusher
//		// ...
//	}
//
//	_ = svc.Run(ctx) // blocks until SIGINT/SIGTERM
//
// # Trace capture on health batches (injector path)
//
// NewProbe cannot drive trace capture: the checks own batch execution on the
// function path, so a WithHealthRecorder option has nothing to contribute.
// Since go-health v0.8.0 that mis-wiring is loud — Start returns
// health.ErrRecorderNotApplicable instead of the option vanishing (see the
// NewProbe godoc). To record every health batch — for example through
// [go-flightrecorderhealth] — build the probe with health.New over a
// samber/do injector instead and hand the same go-flightrecorder Recorder to
// both sides:
//
//	injector := do.New()
//	frhealth.Register(injector, recorder, "flight-recorder")
//	probe := health.New(injector,
//		health.WithHealthRecorder(frhealth.NewTrigger(recorder)))
//	mounted, err := appkithealth.New(probe) // mount and wire as usual
//
// The runnable ExampleNewProbe_recorderViaInjector in this package proves
// the recorder sees every batch on this path.
//
// # Routes
//
// Mount registers the Kubernetes probe endpoints (/healthz, /readyz,
// /startupz by default) on the mux. With WithDashboard it additionally
// serves the HTML dashboard at /health (JSON on Accept: application/json),
// the SSE stream at /health/sse, the favicon, and any metrics/trend/export
// endpoints configured through the dashboard options; the probe endpoints
// are then registered by the dashboard itself, so all dashboard routing
// (WithBasePath, WithRoutes) applies uniformly. Set
// ServiceConfig.RegisterHealth to &false so the default httputil endpoints
// do not collide with the dashboard's /health route; the mux panics on the
// duplicate registration if you forget.
//
// # Lifecycle ordering
//
//  1. mounted.Start(ctx) before serving: starts the probe's background
//     evaluation (an initial synchronous batch runs first, so the dashboard's
//     first patch has data) and the dashboard's SSE pusher.
//  2. mounted.Drain() from a DrainHook: flips every readiness surface the
//     probe serves to 503 at the start of appkit's drain window, in lockstep
//     with the framework's own ready probe, while liveness stays 200.
//  3. mounted.Shutdown(ctx) from a ShutdownHook: stops the pusher, drains
//     connected SSE clients, and stops the probe's refresh loop.
//
// Shutdown is safe to call multiple times. Restarting after Shutdown is
// NOT a full restart: go-health latches the probe's shutting-down state
// (readiness 503) and Probe.Start never clears it, so a restarted surface
// serves routes but reports 503. To test or redeploy a healthy surface,
// construct a fresh probe and Mounted. (Verified 2026-09-20; rearm
// semantics are the subject of the go-health draft in
// docs/feedback/outgoing/.)
//
// # Classification
//
// Checks are classified through the SDK's WithCriticalServices option: a
// failing critical check makes readiness report fail (503); failing
// non-critical checks degrade the roll-up to warn (readiness stays 200).
// NewProbe checks run concurrently per batch and are panic-isolated per
// check: a panicking check fails as that check's error instead of poisoning
// the batch. Each check is self-timed — every response carries per-check
// duration_ns — and a check that ignores its context is abandoned at the
// batch deadline with a fail-closed error, so one wedged dependency cannot
// hang the probe.
//
// # Build requirement
//
// Builds plain on the unified go 1.27.1 floor: json/v2 is default-on
// (go-health serializes responses with encoding/json/v2 and the dashboard
// depends on go-sse). The old GOEXPERIMENT=jsonv2 prefix is only needed on
// pre-1.26 gated toolchains.
//
// # Serving notes (verified live 2026-09-16)
//
// The dashboard's live view rides GET /health/sse; appkit's default 30s
// WriteTimeout cuts that stream every 30s (browsers reconnect, so it
// degrades but works). For a stable stream, set WriteTimeout to
// appkit.NoTimeout. The default appkit stack emits no
// Content-Security-Policy, so the dashboard's CDN scripts and inline
// bootstrap run unblocked; a strict CSP blocks them and renders the
// dashboard static unless the scripts are self-hosted and the bootstrap
// carries a nonce.
//
// [go-health]: https://github.com/larsartmann/go-health
// [go-health-dashboard]: https://github.com/larsartmann/go-health-dashboard
// [go-flightrecorderhealth]: https://github.com/larsartmann/go-flightrecorderhealth
package health
