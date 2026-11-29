package health

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http"
	"sync"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-health"
	dashboard "github.com/larsartmann/go-health-dashboard"
)

// MountOption configures [Mount].
type MountOption func(*mountConfig)

type mountConfig struct {
	dashboardEnabled bool
	dashboardOptions []dashboard.Option
	probeRoutes      health.Routes
	strictReadiness  string
}

// WithDashboard opts into the real-time HTML dashboard (SSE updates, trend
// history, Prometheus exposition, webhooks — everything the dashboard's own
// Option values control). The dashboard registers the probe endpoints from
// its route configuration, so WithBasePath and WithRoutes apply uniformly to
// everything Mount serves; WithProbeRoutes is ignored in this mode.
//
// The dashboard serves /health by default, which collides with appkit's
// default health endpoint — set ServiceConfig.RegisterHealth to &false when
// enabling it.
func WithDashboard(opts ...dashboard.Option) MountOption {
	return func(c *mountConfig) {
		c.dashboardEnabled = true
		c.dashboardOptions = opts
	}
}

// WithProbeRoutes overrides the Kubernetes probe paths. Only used when the
// dashboard is disabled (the default): the dashboard registers probe
// endpoints from its own route configuration.
//
// Routes.Version is the one route this option adds: go-health's DefaultRoutes
// mounts a build-version endpoint, and since go-health v0.9 that mount panics
// at registration on a probe without a WithVersion stamp. The dashboard-less
// default therefore leaves it unmounted (see probeOnlyRoutes); an explicit
// Version route here is a request for the endpoint and keeps go-health's
// boot-time contract — stamp the probe (NewProbe forwards go-health's
// WithVersion) or the registration panics.
func WithProbeRoutes(routes health.Routes) MountOption {
	return func(c *mountConfig) { c.probeRoutes = routes }
}

// probeOnlyRoutes is the default route set of the dashboard-less mount:
// go-health's conventional probe paths WITHOUT the build-version endpoint.
// An unstamped probe must boot there — consumers of this module never asked
// for a version endpoint, and before go-health v0.9 none existed — while a
// service that wants one still gets go-health's honest-or-nothing behavior
// by asking for it through [WithProbeRoutes].
func probeOnlyRoutes() health.Routes {
	routes := health.DefaultRoutes()
	routes.Version = ""

	return routes
}

// WithStrictReadiness mounts a second readiness surface at path beside the
// graded one: 503 when ANY check is not passing — non-critical failures
// included, which the graded /readyz only downgrades to a warn — while the
// dashboard and the probe routes keep their lenient view. One probe, two
// gradings, for probers that must see every configured check. The response
// body is the probe's own; only the status tightens.
func WithStrictReadiness(path string) MountOption {
	return func(c *mountConfig) { c.strictReadiness = path }
}

// New creates the health surface lifecycle handle without registering any
// routes. Use it when the config must reference the handle before the
// service's mux exists — the primary appkit flow:
//
//	mounted, err := appkithealth.New(probe, appkithealth.WithDashboard())
//	cfg.DrainHooks = append(cfg.DrainHooks, func(context.Context) error {
//		mounted.Drain()
//		return nil
//	})
//	cfg.ShutdownHooks = append(cfg.ShutdownHooks, mounted.Shutdown)
//	svc, err := appkit.NewService(cfg)
//	mounted.RegisterRoutes(svc.Mux)
//
// Register the routes with [Mounted.RegisterRoutes] before serving. [Mount]
// is the one-shot convenience for muxes that already exist.
func New(probe *health.Probe, opts ...MountOption) (*Mounted, error) {
	if probe == nil {
		return nil, errorfamily.Newf(
			errorfamily.Rejection,
			"health.probe_missing",
			"probe must not be nil",
		)
	}

	cfg := mountConfig{ //nolint:exhaustruct_v5 // dashboard fields default to disabled
		probeRoutes: probeOnlyRoutes(),
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	m := &Mounted{ //nolint:exhaustruct_v5 // dashboard, mu, started are deliberate zero values
		probe:           probe,
		probeRoutes:     cfg.probeRoutes,
		strictReadiness: cfg.strictReadiness,
	}

	if cfg.dashboardEnabled {
		m.dashboard = dashboard.New(probe, cfg.dashboardOptions...)
	}

	return m, nil
}

// Mount registers the health surface on the mux and returns lifecycle
// handles for appkit's DrainHooks and ShutdownHooks. It is [New] followed by
// [Mounted.RegisterRoutes] — use it when the mux already exists.
func Mount(mux *http.ServeMux, probe *health.Probe, opts ...MountOption) (*Mounted, error) {
	if mux == nil {
		return nil, errorfamily.Newf(
			errorfamily.Rejection,
			"health.mount_mux_missing",
			"mux must not be nil",
		)
	}

	m, err := New(probe, opts...)
	if err != nil {
		return nil, err
	}

	m.RegisterRoutes(mux)

	return m, nil
}

// RegisterRoutes registers the health surface's routes on the mux: the probe
// endpoints (/healthz, /readyz, /startupz by default), plus the dashboard's
// routes when mounted with [WithDashboard] — the dashboard then owns the
// probe endpoints too, so its WithBasePath / WithRoutes options apply
// uniformly. Without the dashboard no build-version endpoint is mounted
// unless [WithProbeRoutes] asks for one. Register exactly once; the mux
// panics on duplicate patterns.
func (m *Mounted) RegisterRoutes(mux *http.ServeMux) {
	if m.dashboard != nil {
		m.dashboard.RegisterRoutes(mux)

		return
	}

	m.probe.RegisterRoutes(mux, m.probeRoutes)

	m.registerStrictReadiness(mux)
}

// registerStrictReadiness mounts the strict surface when one was requested.
// It is independent of the dashboard: both mount modes can carry it.
func (m *Mounted) registerStrictReadiness(mux *http.ServeMux) {
	if m.strictReadiness == "" {
		return
	}

	mux.HandleFunc(m.strictReadiness, m.strictReadinessHandler())
}

// strictReadinessHandler regrades the probe's readiness response: go-health
// keeps 200 for a warn roll-up (only non-critical checks failing); the
// strict surface answers 503 for everything but pass. The upstream handler
// still owns evaluation, throttling and the shutdown overlay — only the
// status line is rewritten, the body is the probe's own.
func (m *Mounted) strictReadinessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//nolint:exhaustruct_v5 // capture buffer and wrote-flag start zeroed
		rec := &strictRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		m.probe.ReadinessHandler()(rec, r)

		if rec.status != http.StatusOK || strictAllPassing(rec.body.Bytes()) {
			w.WriteHeader(rec.status)
			_, _ = w.Write(rec.body.Bytes())

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write(rec.body.Bytes())
	}
}

// strictAllPassing reports whether a readiness body rolled up to pass.
func strictAllPassing(body []byte) bool {
	var rollup struct {
		Status string `json:"status"`
	}

	if err := json.Unmarshal(body, &rollup); err != nil {
		return false
	}

	return rollup.Status == string(health.StatusPass)
}

// strictRecorder captures the upstream readiness response (status, headers,
// body) so the strict surface can regrade it before anything reaches the
// client.
type strictRecorder struct {
	http.ResponseWriter

	status int
	body   bytes.Buffer
	wrote  bool
}

func (s *strictRecorder) WriteHeader(status int) {
	if !s.wrote {
		s.status = status
		s.wrote = true
	}
}

func (s *strictRecorder) Write(b []byte) (int, error) {
	s.WriteHeader(http.StatusOK)
	_, _ = s.body.Write(b)

	return len(b), nil
}

// Mounted is the lifecycle handle for a health surface created by [New] and
// registered with [Mounted.RegisterRoutes]. Wire [Mounted.Drain] into
// ServiceConfig.DrainHooks and [Mounted.Shutdown] into
// ServiceConfig.ShutdownHooks; call [Mounted.Start] before serving.
type Mounted struct {
	probe     *health.Probe
	dashboard *dashboard.Dashboard

	probeRoutes health.Routes

	strictReadiness string

	mu      sync.Mutex
	started bool
}

// setStarted stores the Mounted lifecycle flag under the mutex. A false
// write unwedges a failed [Mounted.Start] (the surface stays restartable);
// it does NOT clear the probe's drain latch — after [Mounted.Shutdown],
// readiness stays 503 even across a restart, and only a fresh probe and
// Mounted heal it (see the drain-latch note on [Mounted.Shutdown]).
func (m *Mounted) setStarted(started bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.started = started
}

// Start begins the probe's background evaluation — an initial synchronous
// batch runs first, so handlers and the dashboard see fresh data
// immediately — and, when mounted with [WithDashboard], the SSE pusher
// goroutine. Call it once before serving traffic; call it again only after
// [Mounted.Shutdown].
//
// An invalid probe configuration surfaces here, wrapped as a rejection —
// match with errors.Is against health.ErrInvalidTimeout /
// health.ErrInvalidRefreshInterval.
func (m *Mounted) Start(ctx context.Context) error {
	m.mu.Lock()
	if m.started {
		m.mu.Unlock()

		return errorfamily.Newf(
			errorfamily.Rejection,
			"health.already_started",
			"health surface already started",
		)
	}

	m.started = true
	m.mu.Unlock()

	err := m.probe.Start(ctx)
	if err != nil {
		m.setStarted(false)

		// Config-validation errors from the SDK stay matchable via
		// errors.Is (e.g. health.ErrInvalidTimeout) through the wrap.
		return errorfamily.WrapRejectionf(err, "health.probe_start_failed", "start health probe")
	}

	if m.dashboard != nil {
		err = m.dashboard.Start(ctx)
		if err != nil {
			// Roll the started flag back for symmetry with the probe path:
			// a failed Start must leave the surface restartable, not wedged
			// on health.already_started. The running probe refresh loop is
			// deliberately left up — the SDK's Start is re-entry safe (it
			// no-ops when the loop is already armed), so a retry heals the
			// dashboard without leaking a second loop. Defensive today: the
			// pinned dashboard's Start never returns an error, but the
			// contract must not depend on that.
			m.setStarted(false)

			return errorfamily.WrapInfrastructuref(err, "health.dashboard_start_failed", "start dashboard pusher")
		}
	}

	return nil
}

// Drain marks the probe as shutting down: every readiness surface it serves
// reports 503 immediately — even from a stale cache — while liveness stays
// 200. Wire it into ServiceConfig.DrainHooks so external readiness flips at
// the start of appkit's drain window, in lockstep with the framework's own
// ready probe:
//
//	cfg.DrainHooks = append(cfg.DrainHooks, func(context.Context) error {
//		mounted.Drain()
//		return nil
//	})
//
// Safe to call multiple times; [Mounted.Shutdown] drains too.
//
// Drain uses the probe's two-phase API (go-health Probe.MarkShuttingDown):
// readiness surfaces flip to 503 immediately, while the background refresh
// loop KEEPS RUNNING, so the cached response stays fresh during a long drain
// window (dashboards and trend data keep updating). Mounted.Shutdown then
// stops the loop with Probe.Shutdown.
func (m *Mounted) Drain() {
	m.probe.MarkShuttingDown()
}

// Shutdown drains the probe, stops the SSE pusher (draining connected
// dashboard clients when the dashboard's WithShutdownDrain option is set),
// and stops the background refresh loop. Wire it into
// ServiceConfig.ShutdownHooks:
//
//	cfg.ShutdownHooks = append(cfg.ShutdownHooks, mounted.Shutdown)
//
// Safe to call multiple times. [Mounted.Start] may be called again
// afterwards, but note the drain latch: readiness stays 503 after a
// restart — go-health latches shutting-down state and Probe.Start never
// clears it. For a healthy surface again, build a fresh probe and Mounted.
func (m *Mounted) Shutdown(_ context.Context) error {
	m.Drain()
	m.probe.Shutdown()

	m.setStarted(false)

	if m.dashboard != nil {
		m.dashboard.Shutdown()
	}

	return nil
}

// Ready reports whether the probe's cached view allows traffic: not
// shutting down and roll-up status not fail. Pass it as
// ServiceConfig.ReadyCheck to gate appkit's /health/ready on probe health in
// addition to the drain probe.
func (m *Mounted) Ready() bool {
	return m.probe.Ready()
}

// Probe returns the underlying go-health probe for advanced wiring —
// programmatic accessors (Status, Alive, AwaitReady), the injector-free
// HealthCheck for samber/do registration, or WithEvaluationHook metrics.
func (m *Mounted) Probe() *health.Probe {
	return m.probe
}

// Dashboard returns the dashboard, or nil when mounted without
// [WithDashboard]. Use it for post-construction wiring that has no Mount
// passthrough — webhooks, middleware protection, CSP nonce extraction.
func (m *Mounted) Dashboard() *dashboard.Dashboard {
	return m.dashboard
}

// DashboardHardenedPreset bundles the hardened-posture dashboard options:
// everything mounts under basePath and the dashboard's per-request CSP nonce
// is extracted with nonceFn (pair it with a nonce-carrying Content-Security-
// Policy — build the policy with the security module's BuildCSP and serve it
// from a middleware OUTSIDE this module: rate limiting belongs in the chain
// in front of the mux, by decision, because the health module is core-free).
//
// Usage:
//
//	nonceFn := func(r *http.Request) string { return security.NonceFromContext(r.Context()) }
//	mounted, err := appkithealth.New(probe, appkithealth.WithDashboard(
//	    appkithealth.DashboardHardenedPreset("/ops", nonceFn),
//	)...)
//
// The extractor takes the REQUEST (the dashboard's WithNonceExtractor
// contract); bridge from the security module's context-based
// [security.NonceFromContext] with the one-line lambda shown above — the
// security module stores the nonce in the request context, not on the
// request itself.
func DashboardHardenedPreset(basePath string, nonceFn func(*http.Request) string) []dashboard.Option {
	return []dashboard.Option{
		dashboard.WithBasePath(basePath),
		dashboard.WithNonceExtractor(nonceFn),
	}
}
