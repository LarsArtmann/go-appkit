package preset

import (
	"time"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/errorpages"
	"github.com/larsartmann/go-appkit/health"
	appkitotel "github.com/larsartmann/go-appkit/otel"
	"github.com/larsartmann/go-appkit/realtime"
	gohealth "github.com/larsartmann/go-health"
	dashboard "github.com/larsartmann/go-health-dashboard"
	"github.com/larsartmann/httputil"
)

// TimeoutsConfig passes the appkit timeout knobs through to the ServiceConfig
// verbatim; zero values keep appkit's defaults (and the NoTimeout /
// NoDrainDelay sentinels flow through unchanged).
type TimeoutsConfig struct {
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	// WriteTimeout bounds every response the service writes, except the
	// streams the preset mounts itself (the dashboard's SSE route and the
	// realtime stream): they are exempt from it and run until the client
	// goes away or the service drains.
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	DrainDelay      time.Duration
}

// Config assembles a service from the always-on spine plus opt-in legs.
//
// Every leg is a pointer: nil means the corresponding APPKIT_* env switch
// decides (see the package doc for the frozen grammar); non-nil means the leg
// decides itself via its Enabled field and the env var is ignored.
type Config struct {
	// Addr is the listen address (appkit.ServiceConfig.Addr).
	Addr string

	// LogLevel / LogFormat pass through to the appkit logger.
	LogLevel  appkit.LogLevel
	LogFormat appkit.LogFormat

	// Version stamps GET /version and the build-info metric label.
	Version string

	// Metrics passes through verbatim — the preset never invents
	// credentials. Nil disables the metrics surface.
	Metrics *appkit.MetricsConfig

	// Endpoints passes through verbatim: the preset never invents
	// credentials and no env switch turns the listing on (the grammar is
	// frozen), so it is enabled in code only. Nil mounts no listing.
	//
	// Known gap: the health surface and the error-pages catch-all register
	// on the mux through their own modules, so they are served but absent
	// from the listing; appkit routes, the realtime stream, and every consumer
	// route registered through the Service are listed.
	Endpoints *appkit.EndpointsConfig

	// ReadyCheck passes through to /health/ready.
	ReadyCheck func() bool

	// Timeouts passes through to the appkit ServiceConfig.
	Timeouts TimeoutsConfig

	// HealthChecks are the probe's named checks. The nil map boots the
	// probe with no checks (endpoints still serve; checks can be added
	// later by the health module's own API).
	HealthChecks map[string]health.CheckFunc

	// HealthOptions pass to the probe after the preset's own version
	// stamp (gohealth.WithVersion), so a consumer option wins where the
	// two overlap. gohealth.WithCriticalServices is the one that turns a
	// failing dependency into a 503 on every readiness surface of the
	// service. Nil passes nothing.
	HealthOptions []gohealth.Option

	// NoDashboard omits the health module's real-time dashboard
	// (healthz/readyz/startupz still mount).
	NoDashboard bool

	// DashboardOptions pass to the dashboard when it is mounted: every
	// dashboard.With* option (title, embedded Datastar SDK, base path,
	// a middleware, ...). Under NoDashboard they are inert; the preset
	// keeps them for the day the dashboard is turned back on. A
	// dashboard.WithMiddleware among them is composed with the preset's
	// own dashboard middleware, never replaced by it.
	DashboardOptions []dashboard.Option

	// Lifecycle hooks pass through to the appkit ServiceConfig. Consumer
	// hooks run FIRST in every phase; the preset's spine closures (health
	// Mounted, realtime hub, otel provider flush) run after, so otel spans
	// cover app shutdown work.
	StartHooks    []appkit.Hook
	DrainHooks    []appkit.Hook
	ShutdownHooks []appkit.Hook

	// Legs — nil means the env switch decides.
	OTEL     *OTELConfig
	Security *SecurityConfig
	Realtime *RealtimeConfig

	// UI opts in to the framed UI leg (the minor-version design note at
	// docs/planning/2026-12-09_19-55_appkit-preset-ui-leg-design-note.md).
	// Nil means APPKIT_UI decides (absent is off); non-nil means
	// UIConfig.Enabled decides and the environment variable is ignored.
	UI         *UIConfig
	ErrorPages *ErrorPagesConfig
}

// OTELConfig controls the OpenTelemetry leg. Enabled=true boots otel.Setup
// with WithService (when ServiceName/ServiceVersion are set) and mounts
// otel.Middleware at the outer edge of the chain, inside the preset's
// stream capture; the provider's Shutdown joins ShutdownHooks so spans
// cover the final in-flight requests.
type OTELConfig struct {
	Enabled bool

	// ServiceName / ServiceVersion / InstanceID map to otel.WithService.
	// Version falls back to Config.Version when ServiceVersion is empty.
	ServiceName    string
	ServiceVersion string
	InstanceID     string

	// Options append to otel.Setup (after WithService).
	Options []appkitotel.SetupOption
}

// SecurityProfile selects the security leg's shape.
type SecurityProfile string

const (
	// SecurityNone adds nothing — the absent-env default. Security never
	// silently joins a stack.
	SecurityNone SecurityProfile = "none"

	// SecurityStandard adds SecurityHeaders (production posture) plus a
	// request body limit (1 MiB unless BodyLimitBytes overrides).
	SecurityStandard SecurityProfile = "standard"

	// SecurityStrict adds OriginCheck on top of standard. Origins is
	// REQUIRED — New rejects without it (a strict profile with no origins
	// would reject every browser request; fail fast instead).
	SecurityStrict SecurityProfile = "strict"
)

// SecurityConfig controls the security leg.
type SecurityConfig struct {
	Enabled bool

	// Profile selects the composed batteries. Empty defaults to Standard
	// when Enabled (explicit code, explicit shape).
	//
	// With Enabled false the leg is off and the profile is inert — it stays
	// recorded for the day the leg is turned back on, so keep it truthful.
	Profile SecurityProfile

	// Origins is the OriginCheck allowlist — required for Strict.
	Origins []string

	// BodyLimitBytes overrides the standard-profile body limit
	// (default 1 MiB; <=0 keeps the default).
	BodyLimitBytes int64
}

// RealtimeConfig controls the SSE leg: a hub mounted at Pattern (default
// "GET /events"); the hub's graceful Shutdown joins DrainHooks (streams must
// terminate BEFORE server.Shutdown waits on connections — Hub.Shutdown's own
// contract).
type RealtimeConfig struct {
	Enabled bool

	// Pattern is the mount pattern (stdlib ServeMux syntax, method
	// included). Default "GET /events".
	Pattern string

	// Options pass to realtime.Mount (e.g. WithHeartbeat).
	Options []realtime.MountOption

	// Hub receives the constructed hub when New returns — register
	// broadcasts on it after boot. Optional.
	Hub **realtime.Hub
}

// ErrorPagesConfig controls the pretty-error-pages leg. The zero Config
// mounts errorpages with its defaults.
type ErrorPagesConfig struct {
	Enabled bool

	Config errorpages.Config
}

// UIConfig controls the UI leg: Enabled plus the zero value composes
// appshell's defaults; each pointer field is an override, and nil means the
// leg's default.
type UIConfig struct {
	// Enabled decides when Config.UI is non-nil, and APPKIT_UI is then
	// ignored.
	Enabled bool

	// Contributors run through builder.Contribute in slice order, so a
	// Build problem is reported under the contributor's name.
	Contributors []appshell.Contributor

	// Title is the document-title suffix; empty leaves appshell's behavior.
	Title string

	// Brand is the text at the top of the sidebar; empty leaves none.
	Brand string

	// Shell is the axes and hooks to start from; nil is appshell's
	// zero-value Config, and the leg writes the Nonce and CSRFHeaders hooks
	// last whatever it holds.
	Shell *appshell.Config

	// NoCSRF removes the CSRF guard from the chain.
	NoCSRF bool

	// CSRF is the guard's config; nil means
	// httputil.CSRFConfig{Secure: true}.
	CSRF *httputil.CSRFConfig
}
