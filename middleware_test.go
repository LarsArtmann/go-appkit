package appkit

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/httputil"
)

func TestMiddleware_PanicRecovery_Returns500(t *testing.T) {
	t.Parallel()

	svc, err := NewService(ServiceConfig{
		Addr:       "localhost:0",
		DrainDelay: NoDrainDelay,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	svc.Mux.HandleFunc("GET /panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("test panic")
	})

	errCh, err := svc.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	waitForRunning(t, svc)

	resp := httpGet(t, t.Context(), "http://"+svc.Addr().String()+"/panic")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("panic should return 500, got %d", resp.StatusCode)
	}

	_ = svc.Close()

	assertServerStopped(t, errCh)
}

func TestMiddleware_DefaultStackHeaders_Present(t *testing.T) {
	t.Parallel()

	svc, err := NewService(ServiceConfig{
		Addr:       "localhost:0",
		DrainDelay: NoDrainDelay,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	svc.Mux.HandleFunc("GET /test-reqid", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	errCh, err := svc.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	waitForRunning(t, svc)

	resp := httpGet(t, t.Context(), "http://"+svc.Addr().String()+"/test-reqid")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer func() { _ = resp.Body.Close() }()

	if resp.Header.Get("X-Request-ID") == "" {
		t.Error("expected X-Request-Id header to be set")
	}

	// Family composition (owner ruling 2026-11-03): the W3C Server-Timing
	// middleware (httputil/server_timing) rides the default stack outermost
	// and auto-records total at first write.
	if st := resp.Header.Get("Server-Timing"); !strings.Contains(st, "total") {
		t.Errorf("expected Server-Timing header carrying total on the default stack, got %q", st)
	}

	_ = svc.Close()

	assertServerStopped(t, errCh)
}

func TestMiddleware_SecurityHeaders_Present(t *testing.T) {
	t.Parallel()

	svc, err := NewService(ServiceConfig{
		Addr:       "localhost:0",
		DrainDelay: NoDrainDelay,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	svc.Mux.HandleFunc("GET /test-sec", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	errCh, err := svc.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	waitForRunning(t, svc)

	resp := httpGet(t, t.Context(), "http://"+svc.Addr().String()+"/test-sec")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer func() { _ = resp.Body.Close() }()

	tests := []struct {
		header string
		want   string
	}{
		{"X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "DENY"},
		{"Referrer-Policy", "strict-origin-when-cross-origin"},
	}

	for _, tt := range tests {
		got := resp.Header.Get(tt.header)
		if got != tt.want {
			t.Errorf("%s = %q, want %q", tt.header, got, tt.want)
		}
	}

	_ = svc.Close()

	assertServerStopped(t, errCh)
}

func TestMiddleware_ReplacedStack(t *testing.T) {
	t.Parallel()

	svc, err := NewService(ServiceConfig{
		Addr:       "localhost:0",
		DrainDelay: NoDrainDelay,
		Middlewares: []httputil.Middleware{
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					next.ServeHTTP(w, r)
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	svc.Mux.HandleFunc("GET /test-custom", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	errCh, err := svc.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	waitForRunning(t, svc)

	resp := httpGet(t, t.Context(), "http://"+svc.Addr().String()+"/test-custom")

	_, _ = io.Copy(io.Discard, resp.Body)
	defer func() { _ = resp.Body.Close() }()

	// With replaced stack, default RequestID middleware is gone — no X-Request-Id header.
	if resp.Header.Get("X-Request-ID") != "" {
		t.Error("replaced stack should not include default RequestID middleware")
	}

	// The default Server-Timing middleware is gone with it — family
	// composition rides the DEFAULT stack only, never a replaced one.
	if resp.Header.Get("Server-Timing") != "" {
		t.Error("replaced stack should not include default Server-Timing middleware")
	}

	_ = svc.Close()

	assertServerStopped(t, errCh)
}
