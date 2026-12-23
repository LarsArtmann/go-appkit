package preset

import (
	"net/http"
	"slices"

	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/errorpages"
	"github.com/larsartmann/go-appkit/health"
	"github.com/larsartmann/go-appkit/realtime"
	errorfamily "github.com/larsartmann/go-error-family"
	gohealth "github.com/larsartmann/go-health"
)

// defaultBodyLimitBytes is the standard-profile body limit (1 MiB).
const defaultBodyLimitBytes int64 = 1 << 20

// defaultRealtimePattern is the SSE mount pattern when RealtimeConfig leaves
// it empty.
const defaultRealtimePattern = "GET /events"

// realtimeRouteSummary is the listing's description of the SSE stream.
const realtimeRouteSummary = "Server-sent events: the realtime hub's live event stream"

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
// profile's posture and joins that slice, outer to inner, where appkit runs it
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
