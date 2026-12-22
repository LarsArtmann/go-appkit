package preset

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"time"

	dashboard "github.com/larsartmann/go-health-dashboard"
)

// streamExemption is what a stream handler needs to outlive the service's
// WriteTimeout, captured before any middleware wrapped anything: the
// server's own ResponseWriter, whose write deadline the handler releases,
// and the connection's own lifetime, which ends when the client goes away.
type streamExemption struct {
	connection http.ResponseWriter
	disconnect <-chan struct{}
}

// streamExemptionKey is the unexported context key that carries the
// exemption from the outermost middleware to the stream handlers.
type streamExemptionKey struct{}

// streamContext is the request context of an exempt stream: the timeout
// middleware's deadline is gone, every value of the request context stays
// reachable, and the stream ends exactly when the connection does.
type streamContext struct {
	lookup     func(key any) any
	disconnect <-chan struct{}
}

// Deadline reports none: a stream has no fixed lifetime.
func (c *streamContext) Deadline() (time.Time, bool) {
	return time.Time{}, false
}

// Done is the connection's own lifetime, closed when the client goes away
// or the request ends.
func (c *streamContext) Done() <-chan struct{} {
	return c.disconnect
}

// Err reports the connection's end; it is nil while the stream is open.
func (c *streamContext) Err() error {
	select {
	case <-c.disconnect:
		return context.Canceled
	default:
		return nil
	}
}

// Value keeps every value of the request context reachable.
func (c *streamContext) Value(key any) any {
	return c.lookup(key)
}

// captureStreamExemption is the OUTERMOST middleware of the preset's
// chain: it records the server's own ResponseWriter and the connection's
// own request context in the request, before the default stack's Logging
// middleware hides the connection behind a recorder and its Timeout
// middleware adds a deadline. Stream handlers reach it through
// [streamExemptionKey].
func captureStreamExemption(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exemption := &streamExemption{connection: w, disconnect: r.Context().Done()}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), streamExemptionKey{}, exemption)))
	})
}

// exemptStream serves next as a long-lived stream: the connection's write
// deadline is released, and next sees a context without the timeout
// middleware's deadline that still ends when the client goes away. Without
// a captured exemption (no [captureStreamExemption] above) next runs
// untouched.
func exemptStream(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exemption, ok := r.Context().Value(streamExemptionKey{}).(*streamExemption)
		if !ok {
			next.ServeHTTP(w, r)

			return
		}

		exemption.releaseWriteDeadline(r)

		ctx := &streamContext{lookup: r.Context().Value, disconnect: exemption.disconnect}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// releaseWriteDeadline removes the server's WriteTimeout from the
// connection. An unreachable connection is a wiring bug (a middleware
// outside the capture wrapped the writer), so it is logged, not hidden;
// the stream then ends at WriteTimeout as it did before the exemption.
func (e *streamExemption) releaseWriteDeadline(r *http.Request) {
	err := http.NewResponseController(e.connection).SetWriteDeadline(time.Time{})
	if err != nil {
		slog.Error("preset: stream write deadline not released, the stream ends at WriteTimeout",
			"error", err, "method", r.Method, "path", r.URL.Path)
	}
}

// dashboardStream is the dashboard's SSE route as the mounted dashboard
// resolved it. New writes the path once, before the first request is
// served; an empty path exempts nothing.
type dashboardStream struct {
	path string
}

// dashboardOptions are the options New hands the health mount for the
// dashboard: the consumer's own plus the preset's stream guard, composed
// around whatever middleware the consumer registered. The dashboard's
// WithMiddleware is last-wins, so the preset must compose with the
// consumer's middleware rather than append its own after it.
func dashboardOptions(opts []dashboard.Option, stream *dashboardStream) []dashboard.Option {
	consumer := consumerMiddleware(opts)

	return append(slices.Clone(opts), dashboard.WithMiddleware(func(next http.Handler) http.Handler {
		if consumer != nil {
			next = consumer(next)
		}

		return stream.exempt(next)
	}))
}

// consumerMiddleware returns the middleware the options register, or nil
// when they register none. A dashboard Option is a plain field write on
// the dashboard's Config, so a throwaway Config recovers the one field the
// preset has to compose with.
func consumerMiddleware(opts []dashboard.Option) func(http.Handler) http.Handler {
	var scratch dashboard.Config

	for _, opt := range opts {
		opt(&scratch)
	}

	return scratch.Middleware
}

// exempt serves next untouched on every route but the SSE one, which runs
// as an exempt stream.
func (s *dashboardStream) exempt(next http.Handler) http.Handler {
	if s.path == "" {
		return next
	}

	stream := exemptStream(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == s.path {
			stream.ServeHTTP(w, r)

			return
		}

		next.ServeHTTP(w, r)
	})
}
