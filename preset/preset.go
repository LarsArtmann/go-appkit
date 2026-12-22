package preset

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/errorpages"
	"github.com/larsartmann/go-appkit/health"
	appkitotel "github.com/larsartmann/go-appkit/otel"
	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-appkit/systemd"
	errorfamily "github.com/larsartmann/go-error-family"
	gohealth "github.com/larsartmann/go-health"
	"github.com/larsartmann/httputil"
)

// defaultBodyLimitBytes is the standard-profile body limit (1 MiB).
const defaultBodyLimitBytes int64 = 1 << 20

// defaultRealtimePattern is the SSE mount pattern when RealtimeConfig leaves
// it empty.
const defaultRealtimePattern = "GET /events"

// realtimeRouteSummary is the listing's description of the SSE stream.
const realtimeRouteSummary = "Server-sent events: the realtime hub's live event stream"

// New assembles the service: the always-on spine (core Service, sd_notify,
// health probe + dashboard, error classification, version stamp) plus every
// leg the grammar resolves to on. The consumer registers routes on
// svc.Mux (specific patterns win over the error-pages catch-all per stdlib
// ServeMux precedence) and calls svc.Run.
//
// The SSE streams the preset mounts itself (the dashboard's SSE route and
// the realtime stream) are exempt from Timeouts.WriteTimeout: each runs
// until the client goes away or the service drains.
//
// Fail-fast contract: invalid env values reject BEFORE any listener binds.
func New(cfg Config) (*appkit.Service, error) {
	legs, err := resolveLegs(cfg)
	if err != nil {
		return nil, err
	}

	// The otel provider exists before the service does; its Shutdown joins
	// ShutdownHooks via a closure, and startup-error paths below flush it
	// (the core never runs hooks for a service that never started).
	provider, setupErr := setupProvider(cfg, legs.otel)
	if setupErr != nil {
		return nil, setupErr
	}

	var (
		mounted *health.Mounted
		hub     *realtime.Hub
	)

	// The dashboard's SSE route is learned once the dashboard is mounted
	// (below); the stream guard reads it per request, long after New
	// assigned it.
	dashStream := &dashboardStream{path: ""}

	svcConfig := appkit.ServiceConfig{ //nolint:exhaustruct_v5 // maps only the preset-owned fields; core defaults carry the rest
		Addr:      cfg.Addr,
		LogLevel:  cfg.LogLevel,
		LogFormat: cfg.LogFormat,
		Version:   cfg.Version,
		Metrics:   cfg.Metrics,
		Endpoints: cfg.Endpoints,
		ReadyCheck: func() bool {
			return spineReadyCheck(cfg.ReadyCheck, mounted)
		},
		ReadTimeout:       cfg.Timeouts.ReadTimeout,
		ReadHeaderTimeout: cfg.Timeouts.ReadHeaderTimeout,
		WriteTimeout:      cfg.Timeouts.WriteTimeout,
		IdleTimeout:       cfg.Timeouts.IdleTimeout,
		ShutdownTimeout:   cfg.Timeouts.ShutdownTimeout,
		DrainDelay:        cfg.Timeouts.DrainDelay,

		// Consumer hooks run FIRST in every phase; the spine closures below
		// run after, so otel spans (flushed last) cover app shutdown work.
		//
		// Nil-guard closures: the pointed-to values are assigned after
		// NewService (below) — hooks and the ready check only run at Start/Run or Shutdown,
		// long after assignment, so the closures are safe.
		StartHooks: append(slices.Clone(cfg.StartHooks), func(ctx context.Context) error {
			return startMounted(ctx, mounted)
		}),
		DrainHooks: append(slices.Clone(cfg.DrainHooks), func(ctx context.Context) error {
			drainMounted(mounted)

			return drainHub(ctx, hub)
		}),
		ShutdownHooks: append(slices.Clone(cfg.ShutdownHooks), func(ctx context.Context) error {
			return shutdownMounted(ctx, mounted)
		}, func(ctx context.Context) error {
			return shutdownProvider(ctx, provider)
		}),
	}

	// The dashboard owns /health (the health module's documented contract):
	// core's default /health family would collide and panic the mux. Without
	// the dashboard, core's family registers normally.
	registerHealth := cfg.NoDashboard
	svcConfig.RegisterHealth = &registerHealth

	svcConfig.OuterMiddlewares = outerMiddlewares(provider)

	if legs.hasSecurity {
		if err := applySecurity(&svcConfig, cfg.Security, legs.security); err != nil {
			return nil, bootFail(provider, err)
		}
	}

	applyUIGuards(&svcConfig, &cfg, legs)

	systemd.Install(&svcConfig)
	appkit.RegisterClassifications()

	svc, err := appkit.NewService(svcConfig)
	if err != nil {
		return nil, bootFail(provider, err)
	}

	// The spine's version stamp reaches the probe: go-health >= v0.9 serves
	// the build version from it on every probe surface and the dashboard's
	// version card.
	//
	// The consumer's options follow the version stamp, so they win where
	// they overlap.
	probeOpts := append([]gohealth.Option{gohealth.WithVersion(cfg.Version)}, cfg.HealthOptions...)
	probe := health.NewProbe(cfg.HealthChecks, probeOpts...)

	mounted, err = health.Mount(svc.Mux, probe, dashboardOpts(cfg, dashStream)...)
	if err != nil {
		return nil, bootFail(provider, err)
	}

	// The dashboard resolves its SSE route from its options (base path,
	// custom routes); the stream guard exempts exactly that path.
	if dash := mounted.Dashboard(); dash != nil {
		dashStream.path = dash.Routes().SSE
	}

	if legs.errorPages {
		mountErrorPages(svc.Mux, cfg)
	}

	if legs.realtime {
		hub, err = mountRealtime(svc, &cfg)
		if err != nil {
			return nil, bootFail(provider, err)
		}
	}

	if err := mountUILeg(svc, &cfg, legs, mounted); err != nil {
		return nil, bootFail(provider, err)
	}

	return svc, nil
}

// outerMiddlewares is the chain outside the core default stack: the stream
// capture sits outermost (it needs the server's own writer and request
// context, before any middleware wraps either), the otel middleware
// follows when the leg is on.
func outerMiddlewares(provider *appkitotel.Provider) []httputil.Middleware {
	chain := []httputil.Middleware{captureStreamExemption}

	if provider != nil {
		chain = append(chain, appkitotel.Middleware())
	}

	return chain
}

// startMounted starts the health dashboard when mounted (nil until New
// finishes wiring — the hook only runs at Start/Run, long after assignment).
func startMounted(ctx context.Context, mounted *health.Mounted) error {
	if mounted == nil {
		return nil
	}

	return mounted.Start(ctx) //nolint:wrapcheck // health module classifies its own start errors
}

// drainMounted flips the dashboard to draining when mounted and ends its
// live SSE streams: the pusher stops and the broadcaster closes, so
// server.Shutdown sees idle connections instead of waiting out its budget
// on open streams (drainHub follows the same contract for the realtime
// hub). The probe's refresh loop keeps running through the drain window.
func drainMounted(mounted *health.Mounted) {
	if mounted == nil {
		return
	}

	mounted.Drain()

	if dash := mounted.Dashboard(); dash != nil {
		dash.Shutdown()
	}
}

// shutdownMounted stops the probe's refresh loop once the server released
// its connections (Mounted.Shutdown's documented phase). StartHooks
// receive context.Background, so without this call the loop outlived every
// shut-down service.
func shutdownMounted(ctx context.Context, mounted *health.Mounted) error {
	if mounted == nil {
		return nil
	}

	return mounted.Shutdown(ctx) //nolint:wrapcheck // the health module owns its shutdown errors
}

// spineReadyCheck ANDs the consumer's ReadyCheck with the probe's verdict.
// Under NoDashboard core serves /health/ready itself; without the probe's
// half, a critical-service failure (gohealth.WithCriticalServices) would
// fail /readyz and leave /health/ready at 200. mounted is assigned after
// NewService; the check only runs once the service serves.
func spineReadyCheck(consumer func() bool, mounted *health.Mounted) bool {
	if consumer != nil && !consumer() {
		return false
	}

	return mounted == nil || mounted.Ready()
}

// drainHub drains the realtime hub while the server still serves: Hub.Shutdown
// closes the subscriber channels so open SSE streams terminate and
// server.Shutdown sees idle connections instead of waiting on them (its
// contract: run BEFORE the HTTP server stops, so browsers auto-reconnect to
// another instance). The ShutdownHooks placement deadlocked every graceful
// drain with an open stream: the bounded server wait expired before the hub
// ever ran, since core runs ShutdownHooks only after the server released its
// connections.
func drainHub(ctx context.Context, hub *realtime.Hub) error {
	if hub == nil {
		return nil
	}

	if err := hub.Shutdown(ctx); err != nil {
		return errorfamily.WrapInfrastructuref(err, "preset.realtime_shutdown_failed", "shutdown realtime hub")
	}

	return nil
}

// shutdownProvider flushes the otel provider last (core runs ShutdownHooks
// after the server released its connections, so spans cover the final
// in-flight requests).
func shutdownProvider(ctx context.Context, provider *appkitotel.Provider) error {
	if provider == nil {
		return nil
	}

	return provider.Shutdown(ctx) //nolint:wrapcheck // flush errors propagate to core's classified join
}

// setupProvider builds and starts the otel provider when the leg resolved
// on; a nil provider (leg off) makes every downstream no-op.
func setupProvider(cfg Config, enabled bool) (*appkitotel.Provider, error) {
	if !enabled {
		return nil, nil //nolint:nilnil // nil provider IS the leg-off signal — every consumer nil-checks
	}

	provider, err := appkitotel.Setup(cfg.OTEL.setupOptions(cfg.Version)...)
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "preset.otel_setup_failed", "setup otel provider")
	}

	return provider, nil
}

// mountRealtime mounts the SSE hub at the configured pattern (default
// /events) through the service's route registry — so the endpoint listing
// carries the stream like every other route — and hands the hub to the
// config's out-field when set.
func mountRealtime(svc *appkit.Service, cfg *Config) (*realtime.Hub, error) {
	hub := realtime.NewHub()

	pattern := defaultRealtimePattern
	if cfg.Realtime != nil && cfg.Realtime.Pattern != "" {
		pattern = cfg.Realtime.Pattern
	}

	var mountOpts []realtime.MountOption
	if cfg.Realtime != nil {
		mountOpts = cfg.Realtime.Options
	}

	stream := exemptStream(realtime.Handler(hub, mountOpts...))

	err := svc.Handle(pattern, stream, realtimeRouteSummary)
	if err != nil {
		return nil, errorfamily.WrapRejectionf(
			err, "preset.realtime_mount_failed", "mount the realtime stream at %q", pattern)
	}

	if cfg.Realtime != nil && cfg.Realtime.Hub != nil {
		*cfg.Realtime.Hub = hub
	}

	return hub, nil
}

// mountUILeg mounts the UI leg's pages when the leg resolved on; an off leg
// mounts nothing, and an error leaves New through bootFail like every mount.
// The mounted health surface passes through for appkit's status page and pill.
func mountUILeg(svc *appkit.Service, cfg *Config, legs resolvedLegs, mounted *health.Mounted) error {
	if !legs.ui {
		return nil
	}

	return mountUI(svc, cfg, mounted)
}

// applySecurity resolves the profile's middlewares onto the service config.
// The profile is the one resolveLegs settled on, so the env-selected and the
// code-selected shape compose identically.
// ExtraMiddlewares run inside the default stack; httputil's header writes
// use Set semantics, so the profile's environment-tuned values are
// authoritative over the default stack's basic set.
func applySecurity(svcConfig *appkit.ServiceConfig, secCfg *SecurityConfig, profile SecurityProfile) error {
	middlewares, err := securityMiddlewares(secCfg, profile)
	if err != nil {
		return err
	}

	svcConfig.ExtraMiddlewares = middlewares

	return nil
}

// applyUIGuards appends the UI leg's guard chain when the leg resolved on. It
// runs after applySecurity wrote the profile's slice: the chain takes the
// profile's posture and joins that slice, outer to inner, where core runs it
// before the mux.
func applyUIGuards(svcConfig *appkit.ServiceConfig, cfg *Config, legs resolvedLegs) {
	if !legs.ui {
		return
	}

	guards := uiGuardChain(cfg, legs.security)
	svcConfig.ExtraMiddlewares = append(slices.Clone(svcConfig.ExtraMiddlewares), guards...)
}

// dashboardOpts mounts the real-time dashboard unless opted out, carrying
// the consumer's DashboardOptions and the preset's stream guard (see
// dashboardOptions). Without the dashboard the probe routes are requested
// by name: go-health's DefaultRoutes adds a build-version endpoint that
// collides with the spine's own GET /version on a stamped probe, and
// panics at registration on an unstamped one (go-health >= v0.9).
func dashboardOpts(cfg Config, stream *dashboardStream) []health.MountOption {
	if cfg.NoDashboard {
		return []health.MountOption{health.WithProbeRoutes(probeRoutesWithoutVersion())}
	}

	return []health.MountOption{health.WithDashboard(dashboardOptions(cfg.DashboardOptions, stream)...)}
}

// probeRoutesWithoutVersion is go-health's conventional probe set minus the
// build-version endpoint, which the spine's GET /version already serves.
func probeRoutesWithoutVersion() gohealth.Routes {
	//art-dupl:accept mirrors health.probeOnlyRoutes deliberately: preset pins the PUBLISHED health tag, so it cannot call the unreleased helper
	routes := gohealth.DefaultRoutes()
	routes.Version = ""

	return routes
}

// mountErrorPages mounts the pretty-error catch-all with the consumer's
// embedded config when set.
func mountErrorPages(mux *http.ServeMux, cfg Config) {
	var pages errorpages.Config
	if cfg.ErrorPages != nil {
		pages = cfg.ErrorPages.Config
	}

	errorpages.Mount(mux, pages)
}

// bootFail is the shared startup-error exit: flush the partially-initialized
// otel provider (the core never runs ShutdownHooks for a service that never
// started), then propagate the cause untouched.
func bootFail(provider *appkitotel.Provider, err error) error {
	flushProvider(provider)

	return err
}

// flushProvider shuts the otel provider down on startup-error paths — the
// core never runs ShutdownHooks for a service that never started.
func flushProvider(provider *appkitotel.Provider) {
	if provider == nil {
		return
	}

	if err := provider.Shutdown(context.Background()); err != nil {
		slog.Error("preset: otel provider flush failed", "error", err)
	}
}

// setupOptions builds the otel Setup options, prefixing WithService when the
// leg names a service (version falls back to the spine's Version).
func (c *OTELConfig) setupOptions(version string) []appkitotel.SetupOption {
	if c == nil {
		return nil
	}

	opts := make([]appkitotel.SetupOption, 0, 1+len(c.Options))

	svcVersion := c.ServiceVersion
	if svcVersion == "" {
		svcVersion = version
	}

	if c.ServiceName != "" || svcVersion != "" {
		opts = append(opts, appkitotel.WithService(c.ServiceName, svcVersion, c.InstanceID))
	}

	return append(opts, c.Options...)
}
