// Command example is the short tour of the lifecycle module: the default
// middleware stack, the route listing, the v0.4.0 lifecycle hooks (OuterMiddlewares, DrainHooks,
// ShutdownHooks), and graceful drain — all in one runnable file.
//
// Run it, then:
//
//	curl localhost:8080/
//	curl -i localhost:8080/health/ready   # during shutdown: 503 while draining
//	curl -u "ops:$ENDPOINTS_PASS" localhost:8080/endpoints   # the live route table
//	Ctrl+C                                 # watch the shutdown phase logs
//
// PORT overrides the listen port (dev machines often have 8080 occupied —
// same convention as the otel example). ENDPOINTS_PASS sets the password of
// the route listing; unset, the listing needs the empty password.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	appkit "github.com/larsartmann/go-appkit"
	errorfamily "github.com/larsartmann/go-error-family"
)

// demoDrainDelay shortens the default 5s drain so Ctrl+C demos finish
// faster while still showing the drain window.
const demoDrainDelay = 3 * time.Second

func main() {
	appkit.RegisterClassifications() // fleet-default registry: once, idempotent

	cfg := appkit.DefaultServiceConfig()
	cfg.Addr = ":8080"

	if port := os.Getenv("PORT"); port != "" {
		cfg.Addr = ":" + port
	}

	cfg.DrainDelay = demoDrainDelay
	cfg = withLifecycle(cfg)

	// The route listing is opt-in and authenticated by default: every route
	// registered through svc.HandleFunc, plus the framework's own, is listed
	// as JSON or as an HTML table for browsers.
	cfg.Endpoints = &appkit.EndpointsConfig{
		Path:                 "GET /endpoints",
		Guard:                nil, // the built-in Basic Auth protects the listing
		BasicAuthUser:        "ops",
		BasicAuthPass:        os.Getenv("ENDPOINTS_PASS"),
		AllowUnauthenticated: false,
	}

	err := run(cfg)
	if err != nil {
		os.Exit(errorfamily.HandleError(err))
	}
}

// withLifecycle demonstrates the v0.4.0 lifecycle surface. All three hooks
// are optional; production services typically wire OuterMiddlewares for
// tracing (see the otel module) and ShutdownHooks for telemetry flushes.
func withLifecycle(cfg appkit.ServiceConfig) appkit.ServiceConfig {
	// OuterMiddlewares wrap the ENTIRE chain (default stack included) and run
	// outermost — where tracing belongs. A request-timing logger is the
	// dependency-free stand-in here; production wires the otel module's
	// middleware instead.
	cfg.OuterMiddlewares = append(cfg.OuterMiddlewares, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			next.ServeHTTP(w, r)

			took := time.Since(start).Round(time.Microsecond)

			fmt.Fprintf(os.Stdout, "[outer] %s %s took %s\n", r.Method, r.URL.Path, took)
		})
	})

	// DrainHooks run at drain start: the ready probe is already down but the
	// server still serves, so external readiness signals (health probes, LB
	// marks) flip in lockstep for the whole drain window.
	cfg.DrainHooks = append(cfg.DrainHooks, func(context.Context) error {
		fmt.Fprintln(os.Stdout, "[drain] telling the load balancer to stop routing")

		return nil
	})

	// ShutdownHooks run AFTER the server released its connections — the right
	// moment to flush telemetry covering the final in-flight requests.
	cfg.ShutdownHooks = append(cfg.ShutdownHooks, func(context.Context) error {
		fmt.Fprintln(os.Stdout, "[shutdown] flushing telemetry provider")

		return nil
	})

	return cfg
}

func run(cfg appkit.ServiceConfig) error {
	svc, err := appkit.NewService(cfg)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	defer func() { _ = svc.Close() }()

	err = svc.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write([]byte("hello"))
	}, "Hello world: the example's only consumer route")
	if err != nil {
		return fmt.Errorf("register route: %w", err)
	}

	return svc.Run(context.Background()) //nolint:wrapcheck // top-level main returns the error as-is
}
