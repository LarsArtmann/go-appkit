package flightrecorderhealth_test

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	frhealth "github.com/larsartmann/go-appkit/flightrecorderhealth"
	fr "github.com/larsartmann/go-flightrecorder"
	"github.com/samber/do/v2"
)

// --- Trigger tests ---

func TestTrigger_CapturesOnHealthCheckFailure(t *testing.T) {
	rec, tracePath := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	trigger := frhealth.NewTrigger(rec)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	rec.Reset()

	results := trigger.RecordHealthCheckWithContext(context.Background(), injector)

	if results["database"] == nil {
		t.Fatal("expected database error in results")
	}

	drainAndStop(rec)
	assertTraceWritten(t, tracePath)
}

func TestTrigger_DoesNotCaptureOnSuccess(t *testing.T) {
	rec, tracePath := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	trigger := frhealth.NewTrigger(rec)

	injector := do.New()
	registerSvc(injector, "database", nil)
	registerSvc(injector, "cache", nil)

	rec.Reset()

	results := trigger.RecordHealthCheckWithContext(context.Background(), injector)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	drainAndStop(rec)
	assertTraceNotWritten(t, tracePath)
}

func TestTrigger_NilRecorder_PassThrough(t *testing.T) {
	trigger := frhealth.NewTrigger(nil)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	results := trigger.RecordHealthCheckWithContext(context.Background(), injector)

	if results["database"] == nil {
		t.Fatal("expected pass-through to return injector results directly")
	}
}

func TestTrigger_NilReceiver_PassThrough(t *testing.T) {
	var trigger *frhealth.Trigger

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	results := trigger.RecordHealthCheckWithContext(context.Background(), injector)

	if results["database"] == nil {
		t.Fatal("expected nil Trigger to pass through to injector")
	}
}

func TestTrigger_WithLogger(t *testing.T) {
	rec, _ := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	trigger := frhealth.NewTrigger(rec,
		frhealth.WithTriggerLogger(logger),
		frhealth.WithServiceName("orders-recorder"),
	)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	rec.Reset()

	_ = trigger.RecordHealthCheckWithContext(context.Background(), injector)

	drainAndStop(rec)

	logOutput := buf.String()
	if logOutput == "" {
		t.Fatal("expected log output, got empty string")
	}

	if !bytes.Contains(buf.Bytes(), []byte("trace snapshot triggered by health check")) {
		t.Fatalf("expected log to contain trigger message, got: %s", logOutput)
	}

	if !bytes.Contains(buf.Bytes(), []byte("database")) {
		t.Fatalf("expected log to contain failing service name, got: %s", logOutput)
	}

	if !bytes.Contains(buf.Bytes(), []byte("orders-recorder")) {
		t.Fatalf("expected log to contain service name, got: %s", logOutput)
	}
}

func TestTrigger_WithServiceName_NotLoggedWhenEmpty(t *testing.T) {
	rec, _ := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	trigger := frhealth.NewTrigger(rec,
		frhealth.WithTriggerLogger(logger),
		// no WithServiceName
	)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	rec.Reset()

	_ = trigger.RecordHealthCheckWithContext(context.Background(), injector)

	drainAndStop(rec)

	if bytes.Contains(buf.Bytes(), []byte("service=")) {
		t.Fatalf("expected no 'service' attribute when service name empty, got: %s", buf.String())
	}
}

func TestTrigger_ConcurrentCooldownIsRaceFree(t *testing.T) {
	rec, _ := newBufferRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	trigger := frhealth.NewTrigger(rec,
		frhealth.WithCooldown(50*time.Millisecond),
	)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	rec.Reset()

	const goroutines = 8
	const iterations = 25

	var wg sync.WaitGroup

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range iterations {
				_ = trigger.RecordHealthCheckWithContext(context.Background(), injector)
			}
		}()
	}

	wg.Wait()

	drainAndStop(rec)
}

func TestTrigger_WithCooldown(t *testing.T) {
	rec, buf := newBufferRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	trigger := frhealth.NewTrigger(rec,
		frhealth.WithCooldown(1*time.Hour),
	)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	// First capture — should fire (cooldown not yet started).
	rec.Reset()

	_ = trigger.RecordHealthCheckWithContext(context.Background(), injector)

	drainAndStop(rec)

	firstSize := buf.Len()
	if firstSize == 0 {
		t.Fatal("expected first capture to write trace data")
	}

	// Restart recorder for the second batch.
	err := rec.Start()
	if err != nil {
		t.Fatalf("rec.Start() error: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	// Second capture — should be suppressed by cooldown.
	rec.Reset()

	_ = trigger.RecordHealthCheckWithContext(context.Background(), injector)

	drainAndStop(rec)

	secondSize := buf.Len()
	if secondSize > firstSize {
		t.Fatalf("expected cooldown to suppress second capture: first=%d, second=%d", firstSize, secondSize)
	}
}

func TestTrigger_CustomTriggerFunc(t *testing.T) {
	rec, tracePath := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	// Use OnAlways — should capture even when health checks pass.
	trigger := frhealth.NewTrigger(rec,
		frhealth.WithTriggerFunc(fr.OnAlways()),
	)

	injector := do.New()
	registerSvc(injector, "database", nil)

	rec.Reset()

	_ = trigger.RecordHealthCheckWithContext(context.Background(), injector)

	drainAndStop(rec)
	assertTraceWritten(t, tracePath)
}

func TestTrigger_RecordsResultsFaithfully(t *testing.T) {
	rec, _ := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	trigger := frhealth.NewTrigger(rec)

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)
	registerSvc(injector, "cache", nil)
	registerSvc(injector, "queue", errTestTimeout)

	rec.Reset()

	got := trigger.RecordHealthCheckWithContext(context.Background(), injector)

	if len(got) != 3 {
		t.Fatalf("expected 3 results, got %d", len(got))
	}

	for _, name := range []string{"database", "cache", "queue"} {
		if _, ok := got[name]; !ok {
			t.Fatalf("expected result for %q, missing", name)
		}
	}

	if got["database"] == nil {
		t.Fatal("expected database to have an error")
	}

	if got["cache"] != nil {
		t.Fatal("expected cache to have no error")
	}

	if got["queue"] == nil {
		t.Fatal("expected queue to have an error")
	}
}
