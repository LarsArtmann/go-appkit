package otel

import (
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// TestSetup_EnvEndpointAutoEnablesOTLP is the zero-code contract: nothing
// but OTEL_EXPORTER_OTLP_ENDPOINT in the environment, and Setup wires both
// signals itself.
func TestSetup_EnvEndpointAutoEnablesOTLP(t *testing.T) {
	server, receipts := newOTLPCollector(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)

	provider, err := Setup(
		WithService("env-svc", "", ""),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, span := provider.AsTracerProvider().Tracer("test").Start(t.Context(), "env-driven")
	span.End()

	err = provider.AsTracerProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	waitForOTLPReceipts(t, receipts.spanCount)

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestSetup_ResourceFromEnvFillsGaps: OTEL_RESOURCE_ATTRIBUTES and
// OTEL_SERVICE_NAME flow into the resource without code, and explicit code
// configuration still wins on conflict.
func TestSetup_ResourceFromEnvFillsGaps(t *testing.T) {
	exporter := &tracetest.InMemoryExporter{}
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "deployment.environment.name=qa-team,region=eu-1")

	provider, err := Setup(
		WithService("env-resource-svc", "", ""),
		WithSpanExporter(exporter),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, span := provider.AsTracerProvider().Tracer("test").Start(t.Context(), "resourced")
	span.End()

	err = provider.AsTracerProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	spans := exporter.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("recorded %d spans, want 1", len(spans))
	}

	resAttrs := attribute.NewSet(spans[0].Resource.Attributes()...)
	if got, ok := resAttrs.Value(attribute.Key("deployment.environment.name")); !ok || got.AsString() != "qa-team" {
		t.Errorf(
			"deployment.environment.name = %q (found=%v), want qa-team from OTEL_RESOURCE_ATTRIBUTES",
			got.AsString(),
			ok,
		)
	}

	if got, ok := resAttrs.Value(attribute.Key("service.name")); !ok || got.AsString() != "env-resource-svc" {
		t.Errorf("service.name = %q (found=%v), want explicit WithService to beat env", got.AsString(), ok)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestSetup_EnvServiceNameWhenNoWithService: OTEL_SERVICE_NAME alone names
// the service — completes the zero-code story for consumers that discover
// their identity from the platform.
func TestSetup_EnvServiceNameWhenNoWithService(t *testing.T) {
	exporter := &tracetest.InMemoryExporter{}
	t.Setenv("OTEL_SERVICE_NAME", "platform-named")

	provider, err := Setup(WithSpanExporter(exporter), WithoutGlobalRegistration())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, span := provider.AsTracerProvider().Tracer("test").Start(t.Context(), "named-by-env")
	span.End()

	err = provider.AsTracerProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	spans := exporter.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("recorded %d spans, want 1", len(spans))
	}

	resAttrs := attribute.NewSet(spans[0].Resource.Attributes()...)
	if got, ok := resAttrs.Value(attribute.Key("service.name")); !ok || got.AsString() != "platform-named" {
		t.Errorf("service.name = %q (found=%v), want platform-named from OTEL_SERVICE_NAME", got.AsString(), ok)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestSetup_EnvSamplerHonored: OTEL_TRACES_SAMPLER works without a
// WithSampler option — production can head-sample by deployment env alone.
func TestSetup_EnvSamplerHonored(t *testing.T) {
	exporter := &tracetest.InMemoryExporter{}
	t.Setenv("OTEL_TRACES_SAMPLER", "always_off")

	provider, err := Setup(WithService("sampled-env", "", ""), WithSpanExporter(exporter), WithoutGlobalRegistration())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, span := provider.AsTracerProvider().Tracer("test").Start(t.Context(), "dropped-by-env")
	span.End()

	err = provider.AsTracerProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	if spans := exporter.GetSpans(); len(spans) != 0 {
		t.Errorf("OTEL_TRACES_SAMPLER=always_off exported %d spans, want 0", len(spans))
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}
