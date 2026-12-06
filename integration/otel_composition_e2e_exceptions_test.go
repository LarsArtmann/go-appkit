package integration_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	appkit "github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/errorpages"
	appkitotel "github.com/larsartmann/go-appkit/otel"
	"github.com/larsartmann/go-appkit/testkit"
	errorfamily "github.com/larsartmann/go-error-family"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// exceptionEvent returns the span's exception event, or nil.'s exception event, or nil.
func exceptionEvent(span sdktrace.ReadOnlySpan) *sdktrace.Event {
	for i, event := range span.Events() {
		if event.Name == "exception" {
			return &span.Events()[i]
		}
	}

	return nil
}

// TestBothExceptionFlavorsThroughAppkitChain pins BOTH exception flavors —
// panic (Recovery middleware) and handled error (RecordError) — through one
// real appkit Service wired exactly as the otel README prescribes: otel
// middleware in OuterMiddlewares (the span wraps everything), Recovery in
// ExtraMiddlewares (inside the span). SigNoz's Exceptions view indexes both
// flavors the same way; this is the composition-level pin that the module's
// own unit tests cannot make (they lack the default middleware stack).
func TestBothExceptionFlavorsThroughAppkitChain(t *testing.T) {
	t.Parallel()

	svc, spanExporter := newTracedTestService(t)

	handledErr := errorfamily.NewRejection("itest.payment", "payment gateway timed out")

	svc.Mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("integration panic boom")
	})
	svc.Mux.HandleFunc("GET /handled", func(w http.ResponseWriter, r *http.Request) {
		appkitotel.RecordError(r.Context(), handledErr)
		http.Error(w, "checkout failed", http.StatusInternalServerError)
	})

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

	resp := testkit.HTTPGetURL(t, base+"/panic")
	if err != nil {
		t.Fatalf("panic request: %v", err)
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("panic status = %d, want 500", resp.StatusCode)
	}

	resp = testkit.HTTPGetURL(t, base+"/handled")
	if err != nil {
		t.Fatalf("handled request: %v", err)
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("handled status = %d, want 500", resp.StatusCode)
	}

	spans := spanExporter.GetSpans().Snapshots()

	panicSpan := spanNamed(spans, "GET /panic")
	if panicSpan == nil {
		t.Fatalf("no GET /panic span (have %d spans)", len(spans))
	}

	handledSpan := spanNamed(spans, "GET /handled")
	if handledSpan == nil {
		t.Fatalf("no GET /handled span (have %d spans)", len(spans))
	}

	panicEvent := exceptionEvent(panicSpan)
	if panicEvent == nil {
		t.Fatal("panic span carries no exception event — SigNoz's Exceptions view would miss this failure")
	}

	handledEvent := exceptionEvent(handledSpan)
	if handledEvent == nil {
		t.Fatal("handled-error span carries no exception event — RecordError did not survive the chain")
	}

	if panicSpan.Status().Code != codes.Error {
		t.Errorf("panic span status code = %v, want Error", panicSpan.Status().Code)
	}

	if handledSpan.Status().Code != codes.Error {
		t.Errorf("handled span status code = %v, want Error", handledSpan.Status().Code)
	}
}

// TestErrorpagesBehindOtelMiddleware pins the errorpages×otel composition
// contract as it ACTUALLY composes (source-verified against errorpages.Wrap:
// it replaces only the mux's bare 404/405 — it never renders panics or
// handler errors). The honest matrix through PUBLISHED tags:
//
//   - PANIC → recovered by the stack, plain 500 text/plain, exception event
//     on the error span (Recovery's recording is what feeds SigNoz).
//   - HANDLED error → the handler records the exception (RecordError) AND
//     renders the pretty classified page via errorpages.Handler — pretty
//     page for the user, indexed exception for SigNoz, status from the
//     error-family classification (Infrastructure → 503 here).
//   - 404 → pretty HTML from Wrap (no span unless unfiltered — /health-style
//     filtering does not apply here).
func TestErrorpagesBehindOtelMiddleware(t *testing.T) {
	t.Parallel()

	svc, spanExporter := newTracedTestService(t)

	errorpages.Wrap(svc.Mux, errorpages.Config{})

	unclassified := errorfamily.NewInfrastructure("itest.unhandled", "unhandled infrastructure failure")
	wantHandledStatus := appkit.HTTPStatus(unclassified)

	svc.Mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("integration errorpages boom")
	})
	svc.Mux.HandleFunc("GET /handled", func(w http.ResponseWriter, r *http.Request) {
		appkitotel.RecordError(r.Context(), unclassified)
		errorpages.Handler(unclassified, errorpages.Config{}).ServeHTTP(w, r)
	})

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

	resp := testkit.HTTPGetURL(t, base+"/panic")
	if err != nil {
		t.Fatalf("GET /panic: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("GET /panic: status = %d, want 500", resp.StatusCode)
	}

	if strings.Contains(string(body), "<html") {
		t.Error(
			"GET /panic: body is an HTML page — Wrap must NOT render panics (it owns 404/405 only); contract drifted",
		)
	}

	panicSpan := spanNamed(spanExporter.GetSpans().Snapshots(), "GET /panic")
	if panicSpan == nil {
		t.Fatal("GET /panic: no server span recorded")
	}

	if exceptionEvent(panicSpan) == nil {
		t.Error("GET /panic: span carries no exception event")
	}

	resp = testkit.HTTPGetURL(t, base+"/handled")
	if err != nil {
		t.Fatalf("GET /handled: %v", err)
	}

	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != wantHandledStatus {
		t.Fatalf("GET /handled: status = %d, want the family classification %d", resp.StatusCode, wantHandledStatus)
	}

	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("GET /handled: content-type = %q, want a pretty HTML page", ct)
	}

	if !strings.Contains(string(body), "<") {
		t.Errorf("GET /handled: body is not HTML: %q", truncate(string(body), 80))
	}

	handledSpan := spanNamed(spanExporter.GetSpans().Snapshots(), "GET /handled")
	if handledSpan == nil {
		t.Fatal("GET /handled: no server span recorded")
	}

	if exceptionEvent(handledSpan) == nil {
		t.Error(
			"GET /handled: span carries no exception event — the Exceptions view would be empty while users saw the pretty page",
		)
	}

	resp = testkit.HTTPGetURL(t, base+"/definitely-not-a-route")
	if err != nil {
		t.Fatalf("GET /definitely-not-a-route: %v", err)
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /definitely-not-a-route: status = %d, want 404", resp.StatusCode)
	}
}
