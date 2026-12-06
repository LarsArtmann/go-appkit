package otel

import (
	"io"
	"testing"

	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// TestSetup_ExplicitExporterBeatsEnvEndpoint: code wins per signal — a
// service with its own exporter must not double-export to the environment's
// collector, so the OTLP path stays off for that signal.
func TestSetup_ExplicitExporterBeatsEnvEndpoint(t *testing.T) {
	cold, coldReceipts := newOTLPCollector(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", cold.URL)

	exporter := &tracetest.InMemoryExporter{}

	provider, err := Setup(
		WithService("manual-svc", "", ""),
		WithSpanExporter(exporter),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, span := provider.AsTracerProvider().Tracer("test").Start(t.Context(), "in-memory")
	span.End()

	err = provider.AsTracerProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	if spans := exporter.GetSpans(); len(spans) != 1 {
		t.Fatalf("explicit exporter recorded %d spans, want 1", len(spans))
	}

	if got := coldReceipts.spanCount(); got != 0 {
		t.Errorf("env collector received %d spans, want 0 — explicit exporter must win", got)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestSetup_OTLPMetricsShareExplicitSpanExporter: WithSpanExporter alone
// switches off only the trace signal; the metric signal still follows the
// environment. Signal independence is what makes partial migrations safe.
func TestSetup_OTLPMetricsShareExplicitSpanExporter(t *testing.T) {
	server, receipts := newOTLPCollector(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)

	exporter, err := stdouttrace.New(stdouttrace.WithWriter(io.Discard))
	if err != nil {
		t.Fatalf("stdout exporter: %v", err)
	}

	provider, err := Setup(
		WithService("mixed-svc", "", ""),
		WithSpanExporter(exporter),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	counter, err := provider.AsMeterProvider().Meter("test").Int64Counter("mixed_test_total")
	if err != nil {
		t.Fatalf("counter: %v", err)
	}

	counter.Add(t.Context(), 1)

	err = provider.AsMeterProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	waitForOTLPReceipts(t, receipts.metricCount)

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestSetup_ExplicitMetricReaderBeatsOTLP: WithOTLP + WithMetricReader
// composes — the custom reader owns the metric signal, OTLP owns traces.
func TestSetup_ExplicitMetricReaderBeatsOTLP(t *testing.T) {
	t.Parallel()

	server, receipts := newOTLPCollector(t)

	reader := sdkmetric.NewManualReader()

	provider, err := Setup(
		WithService("compose-svc", "", ""),
		WithOTLP(WithOTLPEndpoint(server.URL)),
		WithMetricReader(reader),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	counter, err := provider.AsMeterProvider().Meter("test").Int64Counter("compose_test_total")
	if err != nil {
		t.Fatalf("counter: %v", err)
	}

	counter.Add(t.Context(), 1)

	var data metricdata.ResourceMetrics
	err = reader.Collect(t.Context(), &data)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}

	found := false
	for _, sm := range data.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name == "compose_test_total" {
				found = true
			}
		}
	}

	if !found {
		t.Error("manual reader missing compose_test_total — explicit reader must own the metric signal")
	}

	if got := receipts.metricCount(); got != 0 {
		t.Errorf("collector received %d metric requests, want 0", got)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func TestApplyOTLPWiring_ExporterNoneVetoesSignals(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318")

	tests := []struct {
		name            string
		tracesExporter  string
		metricsExporter string
		wantTraces      bool
		wantMetrics     bool
	}{
		{"no veto", "", "", true, true},
		{"traces off", "none", "", false, true},
		{"metrics off", "", "none", true, false},
		{"both off", "none", "none", false, false},
		{"case and space", " None ", "NONE", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("OTEL_TRACES_EXPORTER", tt.tracesExporter)
			t.Setenv("OTEL_METRICS_EXPORTER", tt.metricsExporter)

			cfg := &setupConfig{}

			if err := applyOTLPWiring(t.Context(), cfg); err != nil {
				t.Fatalf("apply wiring: %v", err)
			}

			if got := cfg.spanExporter != nil; got != tt.wantTraces {
				t.Errorf("span exporter wired = %v, want %v", got, tt.wantTraces)
			}

			if got := cfg.metricReader != nil; got != tt.wantMetrics {
				t.Errorf("metric reader wired = %v, want %v", got, tt.wantMetrics)
			}
		})
	}
}

func TestApplyOTLPWiring_ExplicitOTLPBeatsNoneVeto(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318")
	t.Setenv("OTEL_TRACES_EXPORTER", "none")
	t.Setenv("OTEL_METRICS_EXPORTER", "none")

	cfg := &setupConfig{otlp: &otlpConfig{}}

	if err := applyOTLPWiring(t.Context(), cfg); err != nil {
		t.Fatalf("apply wiring: %v", err)
	}

	if cfg.spanExporter == nil || cfg.metricReader == nil {
		t.Fatal("explicit WithOTLP must win over the env exporter veto — code beats env")
	}
}

func TestApplyOTLPWiring_UnsupportedExporterNamesAreNoOps(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318")
	t.Setenv("OTEL_TRACES_EXPORTER", "console")
	t.Setenv("OTEL_METRICS_EXPORTER", "prometheus")

	cfg := &setupConfig{}

	if err := applyOTLPWiring(t.Context(), cfg); err != nil {
		t.Fatalf("apply wiring: %v", err)
	}

	if cfg.spanExporter == nil || cfg.metricReader == nil {
		t.Fatal("unsupported exporter names must be documented no-ops — only `none` vetoes")
	}
}
