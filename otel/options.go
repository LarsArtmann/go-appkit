package otel

import (
	"io"
	"log/slog"

	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// SetupOption configures the provider setup.
type SetupOption func(*setupConfig)

type setupConfig struct {
	serviceName            string
	serviceVersion         string
	instanceID             string
	environment            string
	spanExporter           sdktrace.SpanExporter
	sampler                sdktrace.Sampler
	metricReader           sdkmetric.Reader
	propagator             propagation.TextMapPropagator
	stdoutWriter           io.Writer
	otlp                   *otlpConfig
	diagnosticsLogger      *slog.Logger
	skipGlobalRegistration bool
}

// WithService identifies the service in telemetry via resource attributes.
// serviceName is required for meaningful traces; version and instanceID are
// optional (pass "" to omit). When WithService is not used, OTEL_SERVICE_NAME
// supplies the name without code changes.
func WithService(name, version, instanceID string) SetupOption {
	return func(c *setupConfig) {
		c.serviceName = name
		c.serviceVersion = version
		c.instanceID = instanceID
	}
}

// WithEnvironment records the deployment environment ("production",
// "staging", ...) as the deployment.environment.name resource attribute —
// the dimension SigNoz filters services and exceptions by. The key follows
// the semconv 1.27.0 rename from deployment.environment; SigNoz dual-reads
// both spellings, so saved filters on the old key keep resolving.
func WithEnvironment(name string) SetupOption {
	return func(c *setupConfig) {
		c.environment = name
	}
}

// WithSpanExporter attaches a span exporter (OTLP, stdout, etc.).
// Without one, spans are recorded but not exported — unless the standard
// OTEL_EXPORTER_OTLP_* environment variables ask for OTLP, in which case
// Setup builds the OTLP exporters itself (see [WithOTLP]).
func WithSpanExporter(e sdktrace.SpanExporter) SetupOption {
	return func(c *setupConfig) {
		c.spanExporter = e
	}
}

// WithSampler overrides the default sampler (ParentBased AlwaysSample).
// Typical production choices: sdktrace.TraceIDRatioBased(0.1) for head
// sampling, or a tail-based sampler making the decision per-span.
// When omitted, the sampler itself is env-native: OTEL_TRACES_SAMPLER and
// OTEL_TRACES_SAMPLER_ARG configure sampling without code changes (e.g.
// parentbased_traceidratio + 0.1), and invalid values fall back to the
// default via the OTel global error handler.
func WithSampler(s sdktrace.Sampler) SetupOption {
	return func(c *setupConfig) {
		c.sampler = s
	}
}

// WithMetricReader attaches a metric reader (OTLP, prometheus, stdout,
// manual, etc.). When omitted, no metric reader is configured and metrics
// instruments become no-ops.
func WithMetricReader(r sdkmetric.Reader) SetupOption {
	return func(c *setupConfig) {
		c.metricReader = r
	}
}

// WithPropagator overrides the default W3C (trace-context + baggage)
// propagator.
func WithPropagator(p propagation.TextMapPropagator) SetupOption {
	return func(c *setupConfig) {
		c.propagator = p
	}
}

// WithStdoutExporter pretty-prints spans to the given writer. Ideal for
// local development — pass os.Stdout to see traces in your terminal. The
// exporter is constructed internally; for custom stdout configuration use
// WithSpanExporter.
func WithStdoutExporter(w io.Writer) SetupOption {
	return func(c *setupConfig) {
		c.stdoutWriter = w
	}
}

// WithoutGlobalRegistration skips registering the providers as the
// process-wide global TracerProvider, MeterProvider, and TextMapPropagator.
// Use this when you need an isolated Provider — e.g. in tests, or when
// running multiple services in one process where each owns its providers.
// The returned Provider is fully functional; only the otel.Set* globals are
// skipped, so otel.GetTracerProvider() is left unchanged. The SDK
// self-diagnostics wiring ([WithDiagnosticsLogger]) is skipped with it —
// both touch the same process globals.
func WithoutGlobalRegistration() SetupOption {
	return func(c *setupConfig) {
		c.skipGlobalRegistration = true
	}
}

// WithDiagnosticsLogger routes the OTel SDK's self-diagnostics through the
// given logger instead of the stderr fallback: exporter failures become
// `otel export failed` error lines, and SDK-internal logs (deprecation
// warnings, env-parse errors) become regular slog records. Pass the
// service's logger so telemetry problems appear in the same pipeline
// operators already grep. Without it, Setup wires the same contract through
// slog.Default(). The wiring is part of global registration: it applies
// when Setup registers the providers (last write wins, like every
// otel.Set* global) and is skipped under [WithoutGlobalRegistration].
func WithDiagnosticsLogger(logger *slog.Logger) SetupOption {
	return func(c *setupConfig) {
		c.diagnosticsLogger = logger
	}
}
