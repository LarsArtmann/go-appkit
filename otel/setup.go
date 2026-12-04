package otel

import (
	"context"
	"errors"
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

// Provider wraps the TracerProvider and MeterProvider with a unified
// Shutdown. Its Shutdown method matches the signature expected by
// appkit.ServiceConfig.ShutdownHooks:
//
//	cfg.ShutdownHooks = []func(context.Context) error{provider.Shutdown}
type Provider struct {
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
}

// AsTracerProvider returns the underlying OTel TracerProvider.
func (p *Provider) AsTracerProvider() *sdktrace.TracerProvider {
	return p.tracerProvider
}

// AsMeterProvider returns the underlying OTel MeterProvider.
func (p *Provider) AsMeterProvider() *sdkmetric.MeterProvider {
	return p.meterProvider
}

// Classified sentinels: shutdown and SDK-build failures are environmental
// (Infrastructure), so consumers get HTTPStatus 503 and correct retry
// semantics instead of an unclassified error. Messages are pinned — tests
// and grep-based ops runbooks match on them.
var (
	errShutdown error = errorfamily.NewInfrastructure(
		"otel.shutdown_incomplete",
		"otel provider shutdown incomplete",
	)
	errBuildRes    error = errorfamily.NewInfrastructure("otel.resource_build_failed", "failed to build OTel resource")
	errStdoutSetup error = errorfamily.NewInfrastructure(
		"otel.stdout_exporter_failed",
		"failed to build stdout exporter",
	)
)

// Shutdown flushes pending spans and metrics, then releases resources.
// Always call this on application exit — via ServiceConfig.ShutdownHooks in
// an appkit service, which runs it after the server released its
// connections.
//
// A ForceFlush precedes each provider's Shutdown: spans finished moments
// before shutdown can still sit in the batch processor's asynchronous
// queue, and Shutdown alone does not guarantee they reach the exporter.
func (p *Provider) Shutdown(ctx context.Context) error {
	var errs []error

	err := p.tracerProvider.ForceFlush(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("tracer flush: %w", err))
	}

	err = p.tracerProvider.Shutdown(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("tracer shutdown: %w", err))
	}

	err = p.meterProvider.ForceFlush(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("meter flush: %w", err))
	}

	err = p.meterProvider.Shutdown(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("meter shutdown: %w", err))
	}

	if len(errs) > 0 {
		return errors.Join(append([]error{errShutdown}, errs...)...)
	}

	return nil
}

// Setup creates and registers a TracerProvider and MeterProvider in one
// call. It configures the W3C propagator (trace-context + baggage),
// HTTP-optimized histogram views, and a resource identifying the service.
// The returned Provider owns both providers.
//
// Typical usage:
//
//	provider, err := appkitotel.Setup(
//	    appkitotel.WithService("orders-api", "1.0.0", "instance-1"),
//	    appkitotel.WithOTLP(),
//	)
//	if err != nil {
//	    return err
//	}
//	cfg := appkit.DefaultServiceConfig()
//	cfg.ShutdownHooks = []func(context.Context) error{provider.Shutdown}
//
// # Environment-driven setup (zero code)
//
// Export is off until something asks for it. Asking happens in code
// ([WithOTLP], [WithSpanExporter], [WithStdoutExporter], [WithMetricReader])
// or through the environment: when OTEL_EXPORTER_OTLP_ENDPOINT (or a
// signal-specific OTEL_EXPORTER_OTLP_TRACES_ENDPOINT /
// OTEL_EXPORTER_OTLP_METRICS_ENDPOINT) is set, Setup builds the OTLP/HTTP
// exporters for the affected signals itself. Explicit code options win per
// signal. Combined with OTEL_SERVICE_NAME and OTEL_TRACES_SAMPLER, a bare
// Setup() call is fully deployment-configurable.
//
// The global TracerProvider, MeterProvider, and propagator are set so
// [Middleware] picks them up automatically; pass WithoutGlobalRegistration
// to keep the process globals untouched.
func Setup(opts ...SetupOption) (*Provider, error) {
	cfg := &setupConfig{} //nolint:exhaustruct_v5 // options applied below

	for _, opt := range opts {
		opt(cfg)
	}

	err := applyOTLPWiring(context.Background(), cfg)
	if err != nil {
		return nil, err
	}

	res, err := buildResource(cfg)
	if err != nil {
		return nil, err
	}

	spanExporter, _, err := resolveSpanExporter(cfg)
	if err != nil {
		return nil, err
	}

	tracerProvider := buildTracerProvider(cfg, res, spanExporter)
	meterProvider := buildMeterProvider(cfg, res)

	if !cfg.skipGlobalRegistration {
		otel.SetTextMapPropagator(propagatorOrDefault(cfg.propagator))
		otel.SetTracerProvider(tracerProvider)
		otel.SetMeterProvider(meterProvider)
		installTelemetryDiagnostics(cfg.diagnosticsLogger)
	}

	return &Provider{tracerProvider: tracerProvider, meterProvider: meterProvider}, nil
}

// resolveSpanExporter picks the configured span exporter, falling back to
// the stdout exporter when one was requested. The boolean reports whether
// an exporter was resolved at all; without one, spans are recorded but not
// exported.
func resolveSpanExporter(cfg *setupConfig) (sdktrace.SpanExporter, bool, error) {
	if cfg.spanExporter != nil {
		return cfg.spanExporter, true, nil
	}

	if cfg.stdoutWriter == nil {
		return nil, false, nil
	}

	exporter, err := stdouttrace.New(
		stdouttrace.WithWriter(cfg.stdoutWriter),
		stdouttrace.WithPrettyPrint(),
	)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %w", errStdoutSetup, err)
	}

	return exporter, true, nil
}

// buildTracerProvider assembles the tracer provider. An explicit sampler
// overrides the env-derived one (the SDK reads OTEL_TRACES_SAMPLER itself
// when WithSampler is not passed); with neither, the SDK default
// ParentBased(AlwaysSample) applies.
func buildTracerProvider(
	cfg *setupConfig,
	res *resource.Resource,
	exporter sdktrace.SpanExporter,
) *sdktrace.TracerProvider {
	opts := []sdktrace.TracerProviderOption{
		sdktrace.WithResource(res),
	}

	if cfg.sampler != nil {
		opts = append(opts, sdktrace.WithSampler(cfg.sampler))
	}

	if exporter != nil {
		opts = append(opts, sdktrace.WithBatcher(exporter))
	}

	return sdktrace.NewTracerProvider(opts...)
}

// buildMeterProvider assembles the meter provider with the HTTP views; the
// reader may be nil (instruments become no-ops).
func buildMeterProvider(cfg *setupConfig, res *resource.Resource) *sdkmetric.MeterProvider {
	opts := []sdkmetric.Option{
		sdkmetric.WithResource(res),
		sdkmetric.WithView(NewHTTPViews()...),
	}

	if cfg.metricReader != nil {
		opts = append(opts, sdkmetric.WithReader(cfg.metricReader))
	}

	return sdkmetric.NewMeterProvider(opts...)
}

// propagatorOrDefault resolves the propagation set: the configured one when
// present, else the W3C default.
func propagatorOrDefault(p propagation.TextMapPropagator) propagation.TextMapPropagator {
	if p != nil {
		return p
	}

	return NewTextMapPropagator()
}

// applyOTLPWiring fills the unset exporter slots from OTLP: an explicit
// [WithOTLP] always wires both signals (unless the signal has its own
// explicit option); otherwise the environment decides per signal — with the
// spec's off-switch honored: OTEL_TRACES_EXPORTER=none (or the metrics
// counterpart) vetoes the env-driven signal. Explicit code wins over the
// veto, as over every other environment variable. This is the zero-code
// path — the deployment env turns telemetry on and off. Construction
// failures surface to Setup's caller: a misconfigured exporter must fail
// the process at startup, not silently drop telemetry.
func applyOTLPWiring(ctx context.Context, cfg *setupConfig) error {
	tracesWanted := cfg.otlp != nil ||
		(otlpTracesEnvConfigured() && !envExporterOff(envTracesExporter))

	if cfg.spanExporter == nil && cfg.stdoutWriter == nil && tracesWanted {
		exp, err := newOTLPSpanExporter(ctx, cfg.otlp)
		if err != nil {
			return err
		}

		cfg.spanExporter = exp
	}

	metricsWanted := cfg.otlp != nil ||
		(otlpMetricsEnvConfigured() && !envExporterOff(envMetricsExporter))

	if cfg.metricReader == nil && metricsWanted {
		reader, err := newOTLPMetricReader(ctx, cfg.otlp)
		if err != nil {
			return err
		}

		cfg.metricReader = reader
	}

	return nil
}

// buildResource assembles the OTel resource: the SDK standard detectors
// (environment variables incl. OTEL_SERVICE_NAME, telemetry SDK, host) fill
// the base, the process identity adds the non-sensitive subset (pid,
// runtime name/version, executable name — command args are deliberately
// EXCLUDED because secrets get passed through flags), and the code-configured
// service identity wins on conflict.
func buildResource(cfg *setupConfig) (*resource.Resource, error) {
	var attrs []attribute.KeyValue

	if cfg.serviceName != "" {
		attrs = ServiceResourceAttributes(cfg.serviceName, cfg.serviceVersion, cfg.instanceID)
	}

	if cfg.environment != "" {
		attrs = append(attrs, semconv.DeploymentEnvironmentNameKey.String(cfg.environment))
	}

	res, err := resource.New(
		context.Background(),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithProcessPID(),
		resource.WithProcessRuntimeName(),
		resource.WithProcessRuntimeVersion(),
		resource.WithProcessExecutableName(),
		resource.WithAttributes(attrs...),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errBuildRes, err)
	}

	return res, nil
}
