package preset

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"

	appkitotel "github.com/larsartmann/go-appkit/otel"
	"github.com/larsartmann/httputil"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// uiSpanRecorder is a SpanExporter that keeps the name of every span it
// exported. It keeps them across Shutdown, which tracetest.InMemoryExporter
// does not: the preset flushes its provider only when the service shuts down.
type uiSpanRecorder struct {
	mu    sync.Mutex
	names []string
}

func (e *uiSpanRecorder) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, span := range spans {
		e.names = append(e.names, span.Name())
	}

	return nil
}

func (e *uiSpanRecorder) Shutdown(context.Context) error { return nil }

func (e *uiSpanRecorder) exported() []string {
	e.mu.Lock()
	defer e.mu.Unlock()

	return slices.Clone(e.names)
}

// TestUI_NoCSRF: with the guard on, a POST without a token is 403 and the
// token httputil.CSRFTestToken mints passes. With NoCSRF the guard leaves the
// chain, so the same POST needs no token. The guard sits in the chain, so the
// POST it guards here is the consumer's own route.
func TestUI_NoCSRF(t *testing.T) {
	noGuard := uiTestLeg()
	noGuard.NoCSRF = true

	rows := []struct {
		name   string
		ui     *UIConfig
		signed bool
		want   int
	}{
		{name: "guard on: a token-less POST is 403", ui: uiTestLeg(), want: http.StatusForbidden},
		{name: "guard on: the test token passes", ui: uiTestLeg(), signed: true, want: http.StatusNoContent},
		{name: "NoCSRF: the token-less POST passes", ui: noGuard, want: http.StatusNoContent},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			ts := uiBoot(t, func(c *Config) { c.UI = row.ui }, uiRegisterEcho)

			var (
				cookie *http.Cookie
				token  string
			)

			if row.signed {
				// The token mechanism is the appshell README's; the guard it
				// is minted from is the one New installs for a nil UIConfig.CSRF.
				token, cookie = httputil.CSRFTestToken(uiCSRFGuard(nil))
				if token == "" || cookie == nil {
					t.Fatal("httputil.CSRFTestToken returned no token or no cookie")
				}
			}

			answer := uiPost(t, ts.FullChainURL+"/ui-test/echo", cookie, token)
			if answer.status != row.want {
				t.Errorf("POST /ui-test/echo = %d, want %d", answer.status, row.want)
			}
		})
	}
}

// TestUI_OtelSpanKeepsPattern: with the otel leg and the UI leg on, the span
// of a page request keeps its pattern. Both of the leg's middlewares fork the
// request; without the copy-back otelhttp, outermost, would name the span by
// the bare method.
func TestUI_OtelSpanKeepsPattern(t *testing.T) {
	exporter := &uiSpanRecorder{}

	ts := uiBoot(t, func(c *Config) {
		c.UI = uiTestLeg()
		c.Security = &SecurityConfig{Enabled: true}
		c.OTEL = &OTELConfig{
			Enabled: true,
			Options: []appkitotel.SetupOption{appkitotel.WithSpanExporter(exporter)},
		}
	}, nil)

	page := uiGet(t, ts.FullChainURL+"/ui-test/page", "")
	if page.status != http.StatusOK {
		t.Fatalf("GET /ui-test/page = %d, want 200", page.status)
	}

	// The provider is flushed by the ShutdownHooks, so the spans land here.
	if err := ts.Shutdown(t.Context()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	names := exporter.exported()
	if len(names) != 1 {
		t.Fatalf("exported the spans %q, want only the page request's", names)
	}

	if names[0] != "GET /ui-test/page" {
		t.Errorf("the page span is named %q, want its pattern %q: the bare method means the chain dropped it",
			names[0], "GET /ui-test/page")
	}
}
