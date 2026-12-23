// Package otel provides opt-in OpenTelemetry instrumentation for HTTP
// services. Import it with the alias appkitotel to avoid colliding with
// go.opentelemetry.io/otel:
//
//	import appkitotel "github.com/larsartmann/go-appkit/otel"
//
// The package has no dependency on the go-appkit lifecycle module: every piece
// works on plain net/http. In an appkit service, three wiring points make a fully traced,
// metric-emitting, correctly-flushed service:
//
//	provider, err := appkitotel.Setup(
//		appkitotel.WithService("myapp", "1.0.0", os.Getenv("POD_NAME")),
//		appkitotel.WithOTLP(), // production; endpoint from OTEL_EXPORTER_OTLP_ENDPOINT
//	)
//	if err != nil {
//		return err
//	}
//
//	cfg := appkit.DefaultServiceConfig()
//	cfg.OuterMiddlewares = []httputil.Middleware{appkitotel.Middleware()}
//	cfg.ExtraMiddlewares = []httputil.Middleware{appkitotel.Recovery(logger)}
//	cfg.ShutdownHooks = []func(context.Context) error{provider.Shutdown}
//
// All instrumentation is opt-in and no-op until a provider is configured:
// without [Setup], [Middleware] propagates nothing, records nothing, and
// adds near-zero overhead — the same posture as go-cqrs-lite's otel module.
//
// # SigNoz (and any OTLP backend) with zero code
//
// Export stays off until something asks for it — code ([WithOTLP]) or the
// environment. With the standard variables set, a bare Setup() call is
// fully configured:
//
//	OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
//	OTEL_SERVICE_NAME=orders-api
//	OTEL_TRACES_SAMPLER=parentbased_traceidratio   # optional
//	OTEL_TRACES_SAMPLER_ARG=0.1                    # optional
//	OTEL_RESOURCE_ATTRIBUTES=deployment.environment.name=production
//
// Explicit code options win per signal, so partial migrations are safe.
// [WithOTLPHeaders] carries SigNoz Cloud's signoz-ingestion-key. A
// ready-made dashboard lives in dashboards/appkit-http-dashboard.json
// (Dashboards → Import JSON in the SigNoz UI).
//
// # Exceptions
//
// Backends like SigNoz read `exception` span events into a dedicated
// exceptions view. Two call shapes produce them:
//
//   - [Recovery]: panic-recovery middleware that records
//     exception.type/exception.message/exception.stacktrace on the active
//     span (plus error span status and the usual log line) and answers 500.
//     Place it in ServiceConfig.ExtraMiddlewares so it sits inside the span
//     and inside any outer recovery.
//   - [RecordError]: call from handlers wherever an error is handled
//     instead of panicking — same event shape, one line.
//
// # What the middleware emits
//
// [Middleware] bridges go.opentelemetry.io/contrib's otelhttp:
//
//   - One SERVER span per request, named after the matched ServeMux pattern
//     ("GET /users/{id}") when Go 1.22+ pattern routing is in play, falling
//     back to the HTTP method. Panic-safe and SSE-safe: the span ends when
//     the response stream ends.
//   - W3C trace-context + baggage propagation in both directions: incoming
//     traceparent continues the caller's trace, and outgoing client requests
//     made with [Transport] continue this service's trace (one CLIENT span
//     per call, W3C injection, client-side metrics).
//   - Semantic-convention metrics (http.server.request.duration and friends)
//     when a meter provider is registered, with http.route from the matched
//     pattern — cardinality-safe for parametrized routes.
//   - Health endpoints (/health, /health/live, /health/ready) are filtered
//     out by default; extend with [WithFilter] or [WithFilteredPaths].
//   - A panic in a handler does NOT lose the span: otelhttp ends it via
//     defer — but the exception event and error status only appear when
//     [Recovery] runs inside it.
//
// # Self-diagnostics
//
// Setup wires the OTel SDK's error handler and internal logger through slog:
// exporter failures surface as grep-able `otel export failed` error lines and
// SDK-internal records (deprecation warnings, env-parse problems) join the
// normal log pipeline instead of dying on stderr. Pass
// [WithDiagnosticsLogger] to use the service's logger; without it the
// contract routes through slog.Default(). Under [WithoutGlobalRegistration]
// the wiring is skipped with the other process globals.
//
// # Shutdown ordering
//
// ServiceConfig.ShutdownHooks run after the server released its connections,
// so a flushed [Provider] captures spans from the final in-flight requests.
// The listener is gone before providers shut down — the ordering telemetry
// needs.
//
// # Log correlation
//
// Wrap your slog handler with [TraceHandler] to stamp trace_id and span_id
// onto every record logged with a request context:
//
//	logger := slog.New(appkitotel.TraceHandler(slog.NewJSONHandler(os.Stdout, nil)))
//
// Handlers should log via logger.InfoContext(r.Context(), ...) — records
// logged without a span in their context pass through unchanged.
//
// The request-COMPLETION line is the one record the Logging middleware in
// appkit's default stack emits WITHOUT the request context. Since httputil
// v1.6.0 the fix ships: swap that default entry for
// [httputil.LoggingFromContext] via cfg.Middlewares — the README's
// "Correlating the request-completion line" recipe mirrors the default
// stack with exactly that one swap.
//
// # Relationship to go-cqrs-lite's otel module
//
// Both modules expose a Setup with the same shape (WithService,
// WithSpanExporter, WithoutGlobalRegistration, ...); a process uses exactly
// ONE of them — both register the process-global providers. This module
// exists so plain HTTP services need no go-cqrs-lite dependency; when you
// already use go-cqrs-lite, call its Setup (or this one — the resource,
// propagator, and provider mechanics are equivalent) and wire BOTH
// instrumentations against the same globals.
package otel
