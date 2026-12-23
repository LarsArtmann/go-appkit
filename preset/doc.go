// Package preset composes the go-appkit family into a one-call service
// bootstrap: the always-on spine (lifecycle Service, sd_notify, health dashboard,
// error pages, error classification, version stamp) plus opt-in legs
// (OpenTelemetry, security profiles, realtime SSE, framed UI) driven by
// five frozen environment switches with explicit-code-wins precedence.
//
// Grammar (frozen: the first four per
// docs/planning/2026-11-06_appkit-preset-design-note.md, the fifth per
// docs/planning/2026-12-09_19-55_appkit-preset-ui-leg-design-note.md):
//
//	APPKIT_OTEL        on|off      absent = off
//	APPKIT_REALTIME    on|off      absent = off
//	APPKIT_ERRORPAGES  on|off      absent = on (spine member)
//	APPKIT_SECURITY    none|standard|strict   absent = none
//	APPKIT_UI          on|off      absent = off
//
// strict carries an allowlist the env cannot express: APPKIT_SECURITY=strict
// without Config.Security.Origins (set Enabled, Profile and Origins together
// in code) rejects at New instead of silently serving the standard profile.
//
// The UI leg carries pages the env cannot express: APPKIT_UI=on without
// Config.UI.Contributors (the consumer's pages) rejects at New instead of
// booting a shell with no page. Once on, the leg builds the appshell shell
// from those contributors, mounts every page through Service.Handle (listed
// like any other route), and places the nonce, policy and CSRF guard chain,
// whose posture follows the security profile.
//
// The SSE streams the preset mounts itself (the dashboard's SSE route and
// the realtime stream) are exempt from Timeouts.WriteTimeout: each runs
// until the client goes away or the service drains. The health module's
// own options reach the probe and the dashboard through
// Config.HealthOptions and Config.DashboardOptions.
//
// A nil leg field in Config means the env switch decides; a non-nil leg
// decides itself via its Enabled field and the env var's value is ignored
// for that leg (an invalid one still rejects). Invalid values fail fast at
// New with a Rejection naming the variable and the valid values, before any
// listener binds.
//
// The preset composes shipped batteries only; it never invents credentials
// (Metrics passthrough), never wraps Run (the consumer owns blocking and
// route registration), and never lets security silently join a stack.
package preset
