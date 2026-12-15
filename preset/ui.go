package preset

import (
	"encoding/json/v2"
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/health"
	"github.com/larsartmann/go-appkit/security"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
)

// mountUI builds the framed UI leg and mounts its pages on the service:
// appkit's own contributors record first (health status, routes, version),
// then the consumer's contributors record their pages on an appshell Builder,
// Build is the one error gate, and Shell.Mount registers every page through
// Service.Handle, so a page joins the route listing like any other route.
// The spine registered first, so a page on a taken pattern (the error-pages
// catch-all owns "/" while that leg is on) fails New here, not at the first
// request.
//
// A leg that is on with no contributor is a Rejection, also when Config.UI is
// nil and only the switch is on: the pages are the consumer's, so APPKIT_UI=on
// on a binary without UI code fails at boot instead of booting a shell that is
// not the app.
func mountUI(svc *appkit.Service, cfg *Config, mounted *health.Mounted) error {
	if cfg.UI == nil || len(cfg.UI.Contributors) == 0 {
		return errorfamily.NewRejection(
			"preset.ui_no_pages",
			"the UI leg is on with no page: pass Config.UI.Contributors, or turn APPKIT_UI off",
		)
	}

	uiCfg := cfg.UI

	builder := appshell.New(uiShellConfig(uiCfg))

	for _, contributor := range AppkitContributors(cfg, svc, mounted) {
		builder.Contribute(contributor)
	}

	for _, contributor := range uiCfg.Contributors {
		builder.Contribute(contributor)
	}

	shell, err := builder.Build()
	if err != nil {
		return err //nolint:wrapcheck // Build answers the appshell.invalid Rejection itself, one line per owner
	}

	if shell == nil {
		return errorfamily.NewRejection(
			"preset.ui_mount_failed",
			"mount the UI pages: appshell.Build returned neither a shell nor an error",
		)
	}

	if err := shell.Mount(svc); err != nil {
		return errorfamily.WrapRejectionf(err, "preset.ui_mount_failed", "mount the UI pages")
	}

	return nil
}

// uiShellConfig builds the Config the shell is built from: the consumer's
// Shell value when set, else appshell's zero Config. The copy is the leg's to
// finish, so the consumer's value is never written to. Title and Brand are set
// only when the consumer gave the text, because the leg invents no name for a
// service; the brand goes through templ.Raw as the appshell README wraps its
// own text, escaped first, so it stays text.
//
// The two guard hooks are written last, whatever Shell holds: the leg's own
// chain mints the nonce and the CSRF token the hooks read, so no Shell value
// can point the document at another source. Nonce bridges the request to the
// security package's context (the hook takes a request, the reader a context).
// Under NoCSRF the leg places no guard, so it writes no CSRFHeaders hook.
func uiShellConfig(uiCfg *UIConfig) appshell.Config {
	var shellConfig appshell.Config

	if uiCfg.Shell != nil {
		shellConfig = *uiCfg.Shell
	}

	if uiCfg.Title != "" {
		shellConfig.Title = uiCfg.Title
	}

	if uiCfg.Brand != "" {
		shellConfig.Brand = templ.Raw(templ.EscapeString(uiCfg.Brand))
	}

	shellConfig.Nonce = func(request *http.Request) string {
		return security.NonceFromContext(request.Context())
	}

	if !uiCfg.NoCSRF {
		shellConfig.CSRFHeaders = uiCSRFHeaders
	}

	return shellConfig
}

// uiCSRFHeaders is the CSRFHeaders hook: the JSON of the body's hx-headers
// attribute, the header htmx sends back with each request. The shell takes the
// JSON alone, because it writes the attribute itself. That is why this is the
// appshell README's own function and not httputil.CSRFTokenHXHeaders, whose
// answer is the whole attribute and would end up inside the attribute as text.
func uiCSRFHeaders(request *http.Request) string {
	token := httputil.CSRFTokenFromRequest(request)
	if token == "" {
		return ""
	}

	value, err := json.Marshal(map[string]string{httputil.DefaultCSRFHeaderName: token})
	if err != nil {
		return ""
	}

	return string(value)
}
