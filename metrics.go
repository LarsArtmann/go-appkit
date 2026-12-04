package appkit

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// MetricsConfig enables the opt-in Prometheus surface on a [Service]:
//
//	cfg.Metrics = &appkit.MetricsConfig{
//	    Path:           "/metrics",
//	    BasicAuthUser:  "metrics",
//	    BasicAuthPass:  os.Getenv("METRICS_PASS"),
//	}
//
// The exposition is pure Prometheus text format with ZERO dependencies —
// no prometheus client, no otel. The exported metric names are a stable
// contract (dashboards and alerts compile against them):
//
//	appkit_http_request_duration_seconds  histogram {method, route, status}
//	appkit_http_responses_total           counter   {method, route, status}
//	appkit_http_requests_in_flight        gauge
//	appkit_build_info                     gauge=1   {version}
//
// # The `_ratio` exporter trap
//
// OTEL's Prometheus exporter appends `_ratio` to metrics whose unit is `1`.
// A dashboard built on this surface's plain names will NOT match names
// produced by the otel module's exporter for unit-1 metrics (and vice
// versa). When migrating between the two surfaces, diff the metric names —
// do not assume a 1:1 rename.
//
// # Authentication is mandatory by default
//
// Unauthenticated metrics endpoints leak request cardinality, route
// topology, and build metadata — and Gatus/Prometheus scrapes are exactly
// how an attacker discovers them. Either set BasicAuthUser/BasicAuthPass,
// or set AllowUnauthenticated explicitly (loopback-only deployments, or a
// proxy that enforces auth in front).
type MetricsConfig struct {
	// Path is the scrape endpoint. Default: "/metrics".
	Path string

	// BasicAuthUser and BasicAuthPass enable HTTP Basic Auth on the
	// endpoint. Comparison is constant-time. When both are empty,
	// AllowUnauthenticated must be explicitly true or NewService rejects
	// the configuration.
	BasicAuthUser string
	BasicAuthPass string

	// AllowUnauthenticated serves the endpoint without auth. Opt-in only:
	// use it when a proxy in front enforces authentication, or for
	// loopback-only services.
	AllowUnauthenticated bool

	// AggregatesOnly drops the method and route labels and folds the status
	// into a class (2xx, 4xx, ...): the same series names, one series per
	// status class. For tenant-facing deployments where per-route labels
	// are a data-minimization liability regardless of who can scrape — the
	// label set itself reveals route topology and traffic shape.
	AggregatesOnly bool
}

// applyMetricsDefaults fills zero values.
func (c *MetricsConfig) applyMetricsDefaults() {
	if c.Path == "" {
		c.Path = "/metrics"
	}
}

// validate rejects unsafe metric configurations at construction time.
func (c *MetricsConfig) validate() error {
	if !strings.HasPrefix(c.Path, "/") {
		return fmt.Errorf("%w: metrics path %q must start with '/'", errInvalidMetricsConfig, c.Path)
	}

	if c.BasicAuthUser == "" && c.BasicAuthPass == "" && !c.AllowUnauthenticated {
		return fmt.Errorf(
			"%w: metrics endpoint %s is unauthenticated — set BasicAuthUser/BasicAuthPass, "+
				"or set AllowUnauthenticated explicitly (a proxy enforces auth, or loopback-only deployment)",
			errInvalidMetricsConfig, c.Path)
	}

	return nil
}

// errInvalidMetricsConfig rejects unsafe metrics configurations.
var errInvalidMetricsConfig error = errorfamily.NewRejection(
	"appkit.metrics_config_invalid", "invalid metrics configuration")

// durationBuckets are the request-duration histogram buckets in seconds
// (semconv-style 0..10s coverage).
//
//nolint:gochecknoglobals // constant bucket set, shared across collectors
var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

// metricsCollector aggregates request metrics and renders Prometheus text.
// Every exported metric name it emits is part of the stable contract
// documented on [MetricsConfig].
type metricsCollector struct {
	mu        sync.Mutex
	byRoute   map[seriesKey]*routeSeries
	inFlight  int64
	version   string
	startTime time.Time

	// aggregatesOnly: series carry a status class and no method/route.
	aggregatesOnly bool
}

// routeSeries holds the histogram + counter for one
// (method, route, status) series. Duration samples are bucketed, not
// stored — bounded memory, exact Prometheus histogram semantics.
type routeSeries struct {
	buckets []uint64 // len(durationBuckets)+1 (last is +Inf)
	count   uint64
	sum     float64
}

func newMetricsCollector(version string, aggregatesOnly bool) *metricsCollector {
	return &metricsCollector{ //nolint:exhaustruct_v5 // mu zero value is ready; inFlight starts at 0
		byRoute:        make(map[seriesKey]*routeSeries),
		startTime:      time.Now(),
		version:        version,
		aggregatesOnly: aggregatesOnly,
	}
}

// middleware returns the collection middleware. Route labels come from the
// ServeMux pattern (r.Pattern is stamped by the mux on the request it is
// handed, so it is readable after next returns); unmatched paths fall back
// to "unmatched" so cardinality stays bounded.
func (m *metricsCollector) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.inFlight++
		m.mu.Unlock()

		start := time.Now()
		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
			wroteHeader:    false,
		}
		next.ServeHTTP(rec, r)

		duration := time.Since(start).Seconds()

		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		m.inFlight--

		key := seriesKey{method: r.Method, route: route, status: strconv.Itoa(rec.status)}
		if m.aggregatesOnly {
			key = seriesKey{
				method: "",
				route:  "",
				status: statusClass(rec.status),
			}
		}

		series, ok := m.byRoute[key]
		if !ok {
			series = &routeSeries{
				buckets: make([]uint64, len(durationBuckets)+1),
				count:   0,
				sum:     0,
			}
			m.byRoute[key] = series
		}

		series.count++
		series.sum += duration

		for i, bound := range durationBuckets {
			if duration <= bound {
				series.buckets[i]++

				break
			}
		}

		series.buckets[len(durationBuckets)]++
	})
}

// statusClass folds a status code into its class label ("2xx", "4xx").
func statusClass(code int) string {
	class := code / 100
	if class < 1 || class > 5 {
		class = 5
	}

	return strconv.Itoa(class) + "xx"
}

// statusRecorder captures the response status without buffering the body.
type statusRecorder struct {
	http.ResponseWriter

	status      int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wroteHeader {
		s.status = code
		s.wroteHeader = true
	}

	s.ResponseWriter.WriteHeader(code)
}

// WriteHeader implements http.ResponseWriter; the flusher passthrough keeps
// SSE streams working under the metrics middleware.
func (s *statusRecorder) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// handler serves the Prometheus text exposition.
func (m *metricsCollector) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

		var b strings.Builder

		m.mu.Lock()
		m.writeBuildInfo(&b)
		m.writeInFlight(&b)
		m.writeHistogram(&b)
		m.writeResponseTotals(&b)
		m.mu.Unlock()

		_, _ = w.Write([]byte(b.String()))
	})
}

// basicAuth wraps next with HTTP Basic Auth for the given credentials and
// realm. Both sides are hashed before comparison so the comparison is
// constant-time regardless of input length.
func basicAuth(user, pass, realm string, next http.Handler) http.Handler {
	expectedHash := sha256.Sum256([]byte(user + ":" + pass))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		presentedHash := sha256.Sum256([]byte(user + ":" + pass))

		if !ok || subtle.ConstantTimeCompare(presentedHash[:], expectedHash[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="`+realm+`"`)
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		next.ServeHTTP(w, r)
	})
}

// metricsAuth wraps the exposition handler with the configured Basic Auth.
func metricsAuth(cfg *MetricsConfig, next http.Handler) http.Handler {
	if cfg.BasicAuthUser == "" && cfg.BasicAuthPass == "" {
		return next
	}

	return basicAuth(cfg.BasicAuthUser, cfg.BasicAuthPass, "metrics", next)
}
