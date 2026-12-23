package preset

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/larsartmann/go-appkit/security"
	"github.com/larsartmann/httputil"
)

// patternCellKey is the context key of the per-request patternCell.
type patternCellKey struct{}

// patternCell is a per-request cell for the pattern ServeMux matched. The mux
// stamps Pattern on the request it is handed, and a fork copies Pattern by
// value when it is made, so a stamped pattern never travels up through
// WithContext. A pointer in the context is the one thing that travels down
// through every fork and can be written from below; uiCSRFGuard relies on it
// to carry the pattern across the CSRF guard.
type patternCell struct {
	pattern string
}

// uiGuardChain composes the UI leg's request path from shipped batteries
// only: the preset adds no capability of its own. The slice runs outer to
// inner and belongs in ServiceConfig.ExtraMiddlewares after the profile's
// middlewares, where appkit runs it before the mux.
//
//	standard, strict: uiNonceAndPolicy, then uiCSRFGuard
//	none:             uiCSRFGuard alone
//
// The posture follows the security leg. The nonce and the policy join under
// the standard and strict profiles only, and a profile the leg does not know
// composes like none: under none, the absent default, the leg mints no nonce
// and sends no policy, because a policy header is a security posture and
// security never silently joins a stack. The CSRF guard joins under every
// profile unless UIConfig.NoCSRF is set: the shell advertises a token to every
// page, and a token no guard checks is a false promise.
//
// profile is the resolved selection, as securityMiddlewares takes it. A nil
// cfg or a nil cfg.UI means the leg is off: nothing joins the stack.
func uiGuardChain(cfg *Config, profile SecurityProfile) []httputil.Middleware {
	if cfg == nil || cfg.UI == nil {
		return nil
	}

	middlewares := make([]httputil.Middleware, 0, 2)

	if profile == SecurityStandard || profile == SecurityStrict {
		middlewares = append(middlewares, uiNonceAndPolicy)
	}

	if !cfg.UI.NoCSRF {
		middlewares = append(middlewares, uiCSRFGuard(cfg.UI.CSRF))
	}

	return middlewares
}

// uiNonceAndPolicy mints one nonce per request, stores it in the request
// context and sends the policy header: the appshell recipe's nonceAndCSP,
// step for step. The policy is the one security.BuildCSP builds for
// security.Production and the nonce, and the shell's Nonce hook reads the
// nonce back with security.NonceFromContext, so the header and the document
// name one nonce.
//
// The middleware forks the request, so the matched pattern is copied back
// once the inner chain returns, as httputil's own Nonce middleware does:
// otelhttp, outermost, names the span by it.
func uiNonceAndPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		nonce, err := security.GenerateNonce()
		if err != nil {
			http.Error(response, "nonce generation failed", http.StatusInternalServerError)

			return
		}

		policy := security.BuildCSP(security.CSPConfig{ //nolint:exhaustruct_v5 // recipe: tier and nonce only
			Environment: security.Production,
			Nonce:       nonce,
		})
		response.Header().Set("Content-Security-Policy", policy)

		// ServeMux stamps the matched pattern on the forked request;
		// propagate it back so outer pattern readers (otelhttp) see the route.
		forked := request.WithContext(security.WithNonce(request.Context(), nonce))
		next.ServeHTTP(response, forked)

		request.Pattern = forked.Pattern
	})
}

// uiCSRFGuard is the leg's CSRF guard: security.CSRF over the leg's config,
// which is the recipe's value, httputil.CSRFConfig{Secure: true}, whenever
// UIConfig.CSRF is nil.
//
// The guard also carries the matched pattern across itself. httputil's
// CSRFMiddleware forks the request inside nosurf and once more for its token
// context, and copies nothing back, so the pattern ServeMux stamps is out of
// reach once the guard returns: a copy made outside it would always read
// empty. The guard hands each request a patternCell in its context, which
// crosses both forks. recordMatchedPattern, wrapped inside the guard, records
// the stamped pattern in the cell, and the guard writes it onto the request
// it was handed, as httputil's own Nonce middleware does for its fork.
// Without it otelhttp, outermost, would name every span by the bare method.
func uiCSRFGuard(csrfConfig *httputil.CSRFConfig) httputil.Middleware {
	config := httputil.CSRFConfig{ //nolint:exhaustruct_v5 // Secure alone is the recipe's value
		Secure: true,
	}

	if csrfConfig != nil {
		config = *csrfConfig
	}

	guard := security.CSRF(config, slog.Default())

	return func(next http.Handler) http.Handler {
		guarded := guard(recordMatchedPattern(next))

		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			// The cell travels down through every fork; a stamped Pattern
			// never travels up.
			cell := new(patternCell)
			cellContext := context.WithValue(request.Context(), patternCellKey{}, cell)
			forked := request.WithContext(cellContext)
			guarded.ServeHTTP(response, forked)

			request.Pattern = cell.pattern
		})
	}
}

// recordMatchedPattern records the pattern ServeMux stamped onto the request
// in the patternCell uiCSRFGuard put into the context. It runs innermost in
// the leg, past the CSRF guard's forks, where the stamped request is still in
// reach.
func recordMatchedPattern(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		next.ServeHTTP(response, request)

		cell, _ := request.Context().Value(patternCellKey{}).(*patternCell)
		if cell != nil {
			cell.pattern = request.Pattern
		}
	})
}
