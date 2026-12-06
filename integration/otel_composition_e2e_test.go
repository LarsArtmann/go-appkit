package integration_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	appkit "github.com/larsartmann/go-appkit"
	appkithealth "github.com/larsartmann/go-appkit/health"
	appkitotel "github.com/larsartmann/go-appkit/otel"
	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-appkit/testkit"
	"github.com/larsartmann/go-health"
	"github.com/larsartmann/go-sse"
	"github.com/larsartmann/go-sse/ssetest"
	"github.com/larsartmann/httputil"
	"github.com/samber/do/v2"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// spanNamed returns the last span with the given name, or nil.
//
//nolint:ireturn // ReadOnlySpan is the only shape a traced span has
func spanNamed(spans []sdktrace.ReadOnlySpan, name string) sdktrace.ReadOnlySpan {
	var found sdktrace.ReadOnlySpan

	for _, span := range spans {
		if span.Name() == name {
			found = span
		}
	}

	return found
}

// waitRunning blocks until the service answers Running() or fails the test.
func waitRunning(t *testing.T, svc *appkit.Service) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for !svc.Running() {
		if time.Now().After(deadline) {
			t.Fatal("service did not start within timeout")
		}

		time.Sleep(time.Millisecond)
	}
}

// sseRouteDatapoint reports whether the collected metrics carry an
// http.server.request.duration datapoint attributed to the given route.
func sseRouteDatapoint(rm *metricdata.ResourceMetrics, route string) bool {
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != "http.server.request.duration" {
				continue
			}

			hist, ok := m.Data.(metricdata.Histogram[float64])
			if !ok {
				continue
			}

			for _, dp := range hist.DataPoints {
				if v, ok := dp.Attributes.Value(attribute.Key("http.route")); ok && v.AsString() == route {
					return true
				}
			}
		}
	}

	return false
}

// TestSSEStreamSpanThroughAppkitOuterMiddlewares pins the NoTimeout span-end
// contract at the composition level: an SSE stream served through the otel
// middleware (OuterMiddlewares) produces ONE server span whose lifetime is
// the STREAM, not the response write — the span must not exist while the
// stream is open and must exist (named "/sse", route-attributed) after the
// client disconnects. The name carries no method prefix because
// realtime.Mount registers a method-less Handle("/sse") — unlike mux
// patterns such as "GET /users/{id}". House protocol applies:
// subscriber-count sync before the broadcast and a timeout client (the
// 2026-10-13 hang class).
func TestSSEStreamSpanThroughAppkitOuterMiddlewares(t *testing.T) {
	t.Parallel()

	spanExporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spanExporter))
	mr := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(mr))

	hub := realtime.NewHub()

	svc, err := appkit.NewService(appkit.ServiceConfig{
		Addr:         testkit.FreeAddr(t),
		ReadTimeout:  appkit.NoTimeout,
		WriteTimeout: appkit.NoTimeout,
		DrainDelay:   time.Millisecond,
		OuterMiddlewares: []httputil.Middleware{
			appkitotel.Middleware(
				appkitotel.WithTracerProvider(tp),
				appkitotel.WithMeterProvider(mp),
			),
		},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	realtime.Mount(svc.Mux, "/sse", hub)
	testkit.Serve(t, svc)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"http://"+svc.Addr().String()+"/sse", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	deadline := time.Now().Add(2 * time.Second)
	for hub.SubscriberCount() != 1 {
		if time.Now().After(deadline) {
			t.Fatal("subscriber never registered with the hub")
		}

		time.Sleep(time.Millisecond)
	}

	hub.Broadcast(sse.Event{Event: "ping", Data: "{}", ID: sse.NewEventID("evt-1")})

	events := ssetest.MustReadNEvents(t, resp.Body, 1)
	if events[0].Type != "ping" {
		t.Fatalf("event type = %q, want ping", events[0].Type)
	}

	// The stream is still open — otelhttp must NOT have ended the span.
	if spans := spanExporter.GetSpans().Snapshots(); spanNamed(spans, "/sse") != nil {
		t.Fatal("/sse span ended while the stream was still open — the NoTimeout span-end contract broke")
	}

	_ = resp.Body.Close()

	deadline = time.Now().Add(2 * time.Second)
	for {
		if span := spanNamed(spanExporter.GetSpans().Snapshots(), "/sse"); span != nil {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("/sse span never ended after the stream closed")
		}

		time.Sleep(time.Millisecond)
	}

	var rm metricdata.ResourceMetrics
	if err := mr.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect metrics: %v", err)
	}

	if !sseRouteDatapoint(&rm, "/sse") {
		t.Error(
			"no http.server.request.duration datapoint with http.route=/sse — route attribution lost on the SSE path",
		)
	}
}

// TestDashboardRoutesTracedVsFiltered pins the otel×health-dashboard tracing
// matrix through PUBLISHED tags. The otel middleware filters /health and
// /health/ UNCONDITIONALLY (probe volume, no distributed context) — and the
// go-health-dashboard's DEFAULT routes live under /health (page /health, SSE
// /health/sse, metrics/trend/export/introspect below it — the latter group
// option-gated), so the default dashboard is NOT traced, while the
// kubelet-convention routes (/healthz, /readyz, /startupz) sit OUTSIDE the
// filter and ARE traced. The matrix this test pins (defaults):
//
//	/health (dashboard page)  → filtered, no span
//	/healthz (kubelet live)   → traced
//	/readyz (kubelet ready)   → traced
//
// Consumers who WANT the dashboard traced must move it off /health via
// dashboard.Routes — the filter is deliberately name-based, not
// registration-aware.
func TestDashboardRoutesTracedVsFiltered(t *testing.T) {
	t.Parallel()

	spanExporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spanExporter))

	registerHealthOff := false
	cfg := appkit.DefaultServiceConfig()
	cfg.Addr = testkit.FreeAddr(t)
	cfg.RegisterHealth = &registerHealthOff
	cfg.DrainDelay = appkit.NoDrainDelay
	cfg.OuterMiddlewares = []httputil.Middleware{
		appkitotel.Middleware(appkitotel.WithTracerProvider(tp)),
	}

	svc, err := appkit.NewService(cfg)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	mounted, err := appkithealth.New(
		health.New(do.New()),
		appkithealth.WithDashboard(),
	)
	if err != nil {
		t.Fatalf("appkithealth.New: %v", err)
	}

	mounted.RegisterRoutes(svc.Mux)

	errCh, err := svc.Start()
	if err != nil {
		t.Fatalf("start service: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if shutdownErr := svc.Shutdown(ctx); shutdownErr != nil {
			t.Errorf("shutdown: %v", shutdownErr)
		}

		select {
		case err := <-errCh:
			if err != nil {
				t.Errorf("server returned error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("server did not stop after shutdown")
		}
	})

	waitRunning(t, svc)

	base := "http://" + svc.Addr().String()

	type expectation struct {
		path     string
		spanName string
		wantSpan bool
		wantHTML bool
	}

	cases := []expectation{
		{"/health", "/health", false, true},
		{"/healthz", "/healthz", true, false},
		{"/readyz", "/readyz", true, false},
	}

	for _, tc := range cases {
		resp := testkit.HTTPGetURL(t, base+tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.path, err)
		}

		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200", tc.path, resp.StatusCode)
		}

		if tc.wantHTML && !strings.Contains(string(body), "<") {
			t.Errorf("GET %s: expected an HTML document, got %q", tc.path, truncate(string(body), 80))
		}
	}

	spans := spanExporter.GetSpans().Snapshots()

	for _, tc := range cases {
		span := spanNamed(spans, tc.spanName)

		if tc.wantSpan && span == nil {
			t.Errorf("GET %s: expected a server span (outside the /health filter), none recorded", tc.path)
		}

		if !tc.wantSpan && span != nil {
			t.Errorf("GET %s: expected NO span (health filter), found one — the unconditional filter broke", tc.path)
		}
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return s[:n] + "..."
}
