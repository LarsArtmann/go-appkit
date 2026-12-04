package appkit

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func (m *metricsCollector) writeBuildInfo(b *strings.Builder) {
	b.WriteString("# HELP appkit_build_info Build information. The value is always 1.\n")
	b.WriteString("# TYPE appkit_build_info gauge\n")
	fmt.Fprintf(b, "appkit_build_info{version=%q} 1\n", escapeLabelValue(m.version))
}

func (m *metricsCollector) writeInFlight(b *strings.Builder) {
	b.WriteString("# HELP appkit_http_requests_in_flight Requests currently being served.\n")
	b.WriteString("# TYPE appkit_http_requests_in_flight gauge\n")
	fmt.Fprintf(b, "appkit_http_requests_in_flight %d\n", m.inFlight)
}

// seriesKey identifies one per-route series. A struct keeps the three axes
// first-class instead of a pipe-joined string that every scrape has to
// SplitN back apart. An aggregates-only series leaves method and route
// empty and carries the status class in status.
type seriesKey struct {
	method string
	route  string
	status string
}

// labels renders the series' label set: `{method, route}` plus the status
// label for a per-route series, nothing plus `status_class` for an
// aggregates-only one.
func (k seriesKey) labels() (string, string) {
	if k.method == "" && k.route == "" {
		return "", `status_class="` + k.status + `"`
	}

	return `method="` + escapeLabelValue(k.method) + `",route="` + escapeLabelValue(k.route) + `"`,
		`status="` + k.status + `"`
}

// labelSet renders the series labels as one brace-ready list: the route
// identity prefix joined to the status label, or the status label alone for
// aggregate series.
func (k seriesKey) labelSet() string {
	prefix, statusLabel := k.labels()
	if prefix == "" {
		return statusLabel
	}

	return prefix + "," + statusLabel
}

func (m *metricsCollector) writeHistogram(b *strings.Builder) {
	help := m.helpLine("HTTP request duration by route.", "HTTP request duration by status class.")

	b.WriteString("# HELP appkit_http_request_duration_seconds " + help + "\n")
	b.WriteString("# TYPE appkit_http_request_duration_seconds histogram\n")

	for _, key := range m.sortedRoutes() {
		series := m.byRoute[key]

		labels := key.labelSet()

		var cumulative uint64
		for i, bound := range durationBuckets {
			cumulative = series.buckets[i]
			fmt.Fprintf(b, "appkit_http_request_duration_seconds_bucket{%s,le=\"%s\"} %d\n",
				labels, formatBound(bound), cumulative)
		}

		fmt.Fprintf(b, "appkit_http_request_duration_seconds_bucket{%s,le=\"+Inf\"} %d\n",
			labels, series.buckets[len(durationBuckets)])
		fmt.Fprintf(b, "appkit_http_request_duration_seconds_sum{%s} %g\n", labels, series.sum)
		fmt.Fprintf(b, "appkit_http_request_duration_seconds_count{%s} %d\n", labels, series.count)
	}
}

// helpLine picks the HELP wording that matches the exposed label set, so a
// scrape reader never sees route vocabulary over status-class series.
func (m *metricsCollector) helpLine(byRoute, byStatusClass string) string {
	if m.aggregatesOnly {
		return byStatusClass
	}

	return byRoute
}

func (m *metricsCollector) writeResponseTotals(b *strings.Builder) {
	help := m.helpLine("HTTP responses by route and status.", "HTTP responses by status class.")

	b.WriteString("# HELP appkit_http_responses_total " + help + "\n")
	b.WriteString("# TYPE appkit_http_responses_total counter\n")

	for _, key := range m.sortedRoutes() {
		fmt.Fprintf(b, "appkit_http_responses_total{%s} %d\n", key.labelSet(), m.byRoute[key].count)
	}
}

// sortedRoutes fixes the exposition order so scrapes are diffable.
func (m *metricsCollector) sortedRoutes() []seriesKey {
	return slices.SortedFunc(maps.Keys(m.byRoute), func(a, b seriesKey) int {
		return cmp.Or(
			strings.Compare(a.method, b.method),
			strings.Compare(a.route, b.route),
			strings.Compare(a.status, b.status),
		)
	})
}

func formatBound(b float64) string {
	return strconv.FormatFloat(b, 'g', -1, 64)
}

// escapeLabelValue escapes the characters Prometheus forbids inside quoted
// label values.
func escapeLabelValue(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	v = strings.ReplaceAll(v, "\n", `\n`)

	return v
}
