package otel

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
	"go.opentelemetry.io/otel/attribute"
	collectormetricpb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	"google.golang.org/protobuf/proto"
)

// otlpReceipts collects what the stub collector received, one entry per
// OTLP/HTTP export request.
type otlpReceipts struct {
	mu      sync.Mutex
	traces  []*collectortracepb.ExportTraceServiceRequest
	metrics []*collectormetricpb.ExportMetricsServiceRequest
}

func (r *otlpReceipts) spanCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	total := 0
	for _, req := range r.traces {
		for _, rs := range req.GetResourceSpans() {
			for _, ss := range rs.GetScopeSpans() {
				total += len(ss.GetSpans())
			}
		}
	}

	return total
}

func (r *otlpReceipts) metricCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	total := 0
	for _, req := range r.metrics {
		for _, rm := range req.GetResourceMetrics() {
			for _, sm := range rm.GetScopeMetrics() {
				total += len(sm.GetMetrics())
			}
		}
	}

	return total
}

// newOTLPCollector runs an in-process OTLP/HTTP receiver (the /v1/traces and
// /v1/metrics endpoints SigNoz exposes) and records every decoded export
// request.
func newOTLPCollector(t *testing.T) (*httptest.Server, *otlpReceipts) {
	t.Helper()

	receipts := &otlpReceipts{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)

			return
		}

		switch r.URL.Path {
		case "/v1/traces":
			req := &collectortracepb.ExportTraceServiceRequest{}
			err := proto.Unmarshal(body, req)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)

				return
			}

			receipts.mu.Lock()
			receipts.traces = append(receipts.traces, req)
			receipts.mu.Unlock()

			writeOTLPResponse(t, w, &collectortracepb.ExportTraceServiceResponse{})
		case "/v1/metrics":
			req := &collectormetricpb.ExportMetricsServiceRequest{}
			err := proto.Unmarshal(body, req)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)

				return
			}

			receipts.mu.Lock()
			receipts.metrics = append(receipts.metrics, req)
			receipts.mu.Unlock()

			writeOTLPResponse(t, w, &collectormetricpb.ExportMetricsServiceResponse{})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	t.Cleanup(server.Close)

	return server, receipts
}

func writeOTLPResponse(t *testing.T, w http.ResponseWriter, msg proto.Message) {
	t.Helper()

	body, err := proto.Marshal(msg)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/x-protobuf")

	_, _ = w.Write(body)
}

// waitForOTLPReceipts polls until at least one export request arrived,
// because batch/periodic flush timing is asynchronous by design.
func waitForOTLPReceipts(t *testing.T, count func() int) {
	t.Helper()

	const waitStep = 10 * time.Millisecond

	for range 300 {
		if count() > 0 {
			return
		}

		time.Sleep(waitStep)
	}

	t.Fatalf("collector received %d requests, want >= 1", count())
}

// TestWithOTLP_ExportsSpansToEndpoint pins the production path: spans flow
// to the configured OTLP/HTTP endpoint carrying the service resource —
// byte-for-byte what SigNoz ingests.
func TestWithOTLP_ExportsSpansToEndpoint(t *testing.T) {
	t.Parallel()

	server, receipts := newOTLPCollector(t)

	provider, err := Setup(
		WithService("otlp-svc", "2.0.0", "pod-9"),
		WithEnvironment("staging"),
		WithOTLP(WithOTLPEndpoint(server.URL)),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, span := provider.AsTracerProvider().Tracer("test").Start(t.Context(), "exported")
	span.End()

	err = provider.AsTracerProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	waitForOTLPReceipts(t, func() int {
		receipts.mu.Lock()
		defer receipts.mu.Unlock()

		return len(receipts.traces)
	})

	receipts.mu.Lock()
	first := receipts.traces[0]
	receipts.mu.Unlock()

	resAttrs := protoResourceAttributes(first.GetResourceSpans()[0].GetResource())
	if got, ok := resAttrs.Value(attribute.Key("service.name")); !ok || got.AsString() != "otlp-svc" {
		t.Errorf("exported service.name = %q (found=%v), want otlp-svc", got.AsString(), ok)
	}

	if got, ok := resAttrs.Value(attribute.Key("deployment.environment.name")); !ok || got.AsString() != "staging" {
		t.Errorf("exported deployment.environment.name = %q (found=%v), want staging", got.AsString(), ok)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestWithOTLP_ExportsMetricsToEndpoint proves the metric signal rides the
// same OTLP wiring: a counter recorded against the provider's meter reaches
// the collector.
func TestWithOTLP_ExportsMetricsToEndpoint(t *testing.T) {
	t.Parallel()

	server, receipts := newOTLPCollector(t)

	provider, err := Setup(
		WithService("otlp-metrics", "", ""),
		WithOTLP(WithOTLPEndpoint(server.URL)),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	counter, err := provider.AsMeterProvider().Meter("test").Int64Counter("otlp_test_requests_total")
	if err != nil {
		t.Fatalf("counter: %v", err)
	}

	counter.Add(t.Context(), 1)

	err = provider.AsMeterProvider().ForceFlush(t.Context())
	if err != nil {
		t.Fatalf("flush: %v", err)
	}

	waitForOTLPReceipts(t, receipts.metricCount)

	receipts.mu.Lock()
	first := receipts.metrics[0]
	receipts.mu.Unlock()

	scopeMetrics := first.GetResourceMetrics()[0].GetScopeMetrics()
	if len(scopeMetrics) == 0 || len(scopeMetrics[0].GetMetrics()) == 0 {
		t.Fatalf("metric export empty: %v", first)
	}

	if got := scopeMetrics[0].GetMetrics()[0].GetName(); got != "otlp_test_requests_total" {
		t.Errorf("exported metric = %q, want otlp_test_requests_total", got)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// TestWithOTLP_MetricExportIntervalEnv pins the SDK contract our WithOTLP
// wiring rides: the PeriodicReader defaults to OTEL_METRIC_EXPORT_INTERVAL
// (milliseconds; sdk/metric periodic_reader.go) unless a reader carries an
// explicit interval. With the env set to 300ms and no ForceFlush anywhere,
// the only possible source of metric export requests is the periodic
// ticker — a 60s default (env ignored or overridden) produces zero.
func TestWithOTLP_MetricExportIntervalEnv(t *testing.T) {
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "300")

	server, receipts := newOTLPCollector(t)

	provider, err := Setup(
		WithService("interval-svc", "1.0.0", ""),
		WithOTLP(WithOTLPEndpoint(server.URL)),
		WithoutGlobalRegistration(),
	)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	deadline := time.Now().Add(4 * time.Second)

	for {
		receipts.mu.Lock()
		exports := len(receipts.metrics)
		receipts.mu.Unlock()

		if exports >= 3 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatalf("collector received %d metric exports in ~4s, want >= 3 (OTEL_METRIC_EXPORT_INTERVAL ignored?)",
				exports)
		}

		time.Sleep(25 * time.Millisecond)
	}

	err = provider.Shutdown(t.Context())
	if err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

// protoResourceAttributes converts the wire-format resource attributes of
// an exported span batch into an attribute set for assertions.
func protoResourceAttributes(res *resourcepb.Resource) attribute.Set {
	if res == nil {
		return attribute.NewSet()
	}

	attrs := make([]attribute.KeyValue, 0, len(res.GetAttributes()))
	for _, kv := range res.GetAttributes() {
		if value := kv.GetValue(); value != nil {
			attrs = append(attrs, attribute.String(kv.GetKey(), value.GetStringValue()))
		}
	}

	return attribute.NewSet(attrs...)
}

// TestOTLPSentinelsClassified pins the classification contract of the OTLP
// setup sentinel (Infrastructure family: reaching the collector is an
// environmental concern).
func TestOTLPSentinelsClassified(t *testing.T) {
	t.Parallel()

	errorfamilytest.AssertFamily(t, errOTLPSetup, errorfamily.Infrastructure)
	errorfamilytest.AssertCode(t, errOTLPSetup, "otel.otlp_exporter_failed")
	errorfamilytest.AssertHTTPStatus(t, errOTLPSetup, 503)
}
