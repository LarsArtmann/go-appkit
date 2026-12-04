package health

import (
	"bytes"
	"encoding/json/v2"
	"net/http"

	"github.com/larsartmann/go-health"
)

// WithStrictReadiness mounts a second readiness surface at path beside the
// graded one: 503 when ANY check is not passing — non-critical failures
// included, which the graded /readyz only downgrades to a warn — while the
// dashboard and the probe routes keep their lenient view. One probe, two
// gradings, for probers that must see every configured check. The response
// body is the probe's own; only the status tightens.
func WithStrictReadiness(path string) MountOption {
	return func(c *mountConfig) { c.strictReadiness = path }
}

// registerStrictReadiness mounts the strict surface when one was requested.
// It is independent of the dashboard: both mount modes can carry it.
func (m *Mounted) registerStrictReadiness(mux *http.ServeMux) {
	if m.strictReadiness == "" {
		return
	}

	mux.HandleFunc(m.strictReadiness, m.strictReadinessHandler())
}

// strictReadinessHandler regrades the probe's readiness response: go-health
// keeps 200 for a warn roll-up (only non-critical checks failing); the
// strict surface answers 503 for everything but pass. The upstream handler
// still owns evaluation, throttling and the shutdown overlay — only the
// status line is rewritten, the body is the probe's own.
func (m *Mounted) strictReadinessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//nolint:exhaustruct_v5 // capture buffer and wrote-flag start zeroed
		rec := &strictRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		m.probe.ReadinessHandler()(rec, r)

		if rec.status != http.StatusOK || strictAllPassing(rec.body.Bytes()) {
			w.WriteHeader(rec.status)
			_, _ = w.Write(rec.body.Bytes())

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write(rec.body.Bytes())
	}
}

// strictAllPassing reports whether a readiness body rolled up to pass.
func strictAllPassing(body []byte) bool {
	var rollup struct {
		Status string `json:"status"`
	}

	if err := json.Unmarshal(body, &rollup); err != nil {
		return false
	}

	return rollup.Status == string(health.StatusPass)
}

// strictRecorder captures the upstream readiness response (status, headers,
// body) so the strict surface can regrade it before anything reaches the
// client.
type strictRecorder struct {
	http.ResponseWriter

	status int
	body   bytes.Buffer
	wrote  bool
}

func (s *strictRecorder) WriteHeader(status int) {
	if !s.wrote {
		s.status = status
		s.wrote = true
	}
}

func (s *strictRecorder) Write(b []byte) (int, error) {
	s.WriteHeader(http.StatusOK)
	_, _ = s.body.Write(b)

	return len(b), nil
}
