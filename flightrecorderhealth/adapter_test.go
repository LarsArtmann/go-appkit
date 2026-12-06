package flightrecorderhealth_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	frhealth "github.com/larsartmann/go-appkit/flightrecorderhealth"
	fr "github.com/larsartmann/go-flightrecorder"
	"github.com/larsartmann/go-health"
	"github.com/samber/do/v2"
)

// Static test-error sentinels — err113 forbids dynamic errors.New("...") in tests.
var (
	errTestConnectionRefused = errors.New("connection refused")
	errTestTimeout           = errors.New("timeout")
)

// recorderMu serializes tests that call Start/Stop because Go's
// runtime/trace allows only ONE active flight recorder per process.
var recorderMu sync.Mutex

// healthSvc is a configurable service implementing do.HealthcheckerWithContext.
type healthSvc struct {
	err error
}

func (h *healthSvc) HealthCheck(_ context.Context) error {
	return h.err
}

func newTestRecorder(t *testing.T) (*fr.Recorder, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "trace.out")

	rec, err := fr.New(
		fr.WithFile(path),
		fr.WithMinAge(50*time.Millisecond),
		fr.WithMaxBytes(1<<20),
	)
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	return rec, path
}

func newBufferRecorder(t *testing.T) (*fr.Recorder, *bytes.Buffer) {
	t.Helper()

	buf := &bytes.Buffer{}

	rec, err := fr.New(
		fr.WithWriter(buf),
		fr.WithMinAge(50*time.Millisecond),
		fr.WithMaxBytes(1<<20),
	)
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	return rec, buf
}

func startRecorder(t *testing.T, rec *fr.Recorder) func() {
	t.Helper()

	recorderMu.Lock()

	err := rec.Start()
	if err != nil {
		recorderMu.Unlock()
		t.Fatalf("rec.Start() error: %v", err)
	}

	// Let the trace buffer accumulate data before any capture attempt.
	time.Sleep(100 * time.Millisecond)

	return func() {
		rec.Stop()
		_ = rec.Close()
		recorderMu.Unlock()
	}
}

// registerSvc registers a named health-checkable service in the injector and
// eagerly invokes it.
func registerSvc(injector do.Injector, name string, err error) {
	do.ProvideNamed(injector, name, func(_ do.Injector) (*healthSvc, error) {
		return &healthSvc{err: err}, nil
	})
	_, _ = do.InvokeNamed[*healthSvc](injector, name)
}

func assertTraceWritten(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("trace file not created at %s: %v", path, err)
	}

	if info.Size() == 0 {
		t.Fatalf("trace file is empty at %s", path)
	}
}

func assertTraceNotWritten(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		return
	}

	if info.Size() > 0 {
		t.Fatalf("expected no trace file but %s has %d bytes", path, info.Size())
	}
}

// drainAndStop stops the recorder, which drains in-flight async captures via
// wg.Wait() internally. Called before assertions to ensure the async goroutine
// has completed. Stop/Close are idempotent so the deferred cleanup is safe.
func drainAndStop(rec *fr.Recorder) {
	rec.Stop()
	_ = rec.Close()
}

// --- Checkable tests ---

func TestCheckable_HealthyWhenEnabled(t *testing.T) {
	rec, _ := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	c := frhealth.NewCheckable(rec)

	err := c.HealthCheck(context.Background())
	if err != nil {
		t.Fatalf("expected nil error when recorder is enabled, got: %v", err)
	}
}

func TestCheckable_UnhealthyWhenNotEnabled(t *testing.T) {
	rec, _ := newTestRecorder(t)

	c := frhealth.NewCheckable(rec)

	err := c.HealthCheck(context.Background())
	if err == nil {
		t.Fatal("expected error when recorder is not enabled, got nil")
	}
}

func TestCheckable_NilReceiver(t *testing.T) {
	var c *frhealth.Checkable

	err := c.HealthCheck(context.Background())
	if err == nil {
		t.Fatal("expected error for nil Checkable, got nil")
	}

	if got := c.Name(); got != "" {
		t.Fatalf("expected empty name for nil Checkable, got %q", got)
	}
}

func TestCheckable_Name(t *testing.T) {
	rec, _ := newTestRecorder(t)

	c := frhealth.NewCheckable(rec, frhealth.WithCheckableName("my-recorder"))

	if got := c.Name(); got != "my-recorder" {
		t.Fatalf("expected name 'my-recorder', got %q", got)
	}
}

func TestCheckable_DefaultName(t *testing.T) {
	rec, _ := newTestRecorder(t)

	c := frhealth.NewCheckable(rec)

	if got := c.Name(); got != "flight-recorder" {
		t.Fatalf("expected default name 'flight-recorder', got %q", got)
	}
}

// --- Integration tests ---

func TestIntegration_HealthDashboardShowsRecorder(t *testing.T) {
	rec, _ := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	injector := do.New()

	frhealth.Register(injector, rec, "flight-recorder")

	results := injector.HealthCheckWithContext(context.Background())

	if len(results) == 0 {
		t.Fatal("expected at least one health-check result from injector")
	}

	recorderErr, ok := results["flight-recorder"]
	if !ok {
		t.Fatalf("expected 'flight-recorder' in results, got: %v", results)
	}

	if recorderErr != nil {
		t.Fatalf("expected healthy recorder, got error: %v", recorderErr)
	}
}

func TestIntegration_CheckableAppearsAsUnhealthyWhenStopped(t *testing.T) {
	rec, _ := newTestRecorder(t)

	injector := do.New()

	frhealth.Register(injector, rec, "flight-recorder")

	// Don't start the recorder — it should appear as unhealthy.
	results := injector.HealthCheckWithContext(context.Background())

	recorderErr, ok := results["flight-recorder"]
	if !ok {
		t.Fatalf("expected 'flight-recorder' in results, got: %v", results)
	}

	if recorderErr == nil {
		t.Fatal("expected unhealthy recorder (not started), got nil error")
	}

	if fmt.Sprint(recorderErr) == "" {
		t.Fatal("expected non-empty error message")
	}
}

// TestIntegration_RealProbeEndToEnd wires a real go-health Probe exactly as
// the README documents, and proves the full chain: probe batch → Trigger →
// SnapshotIfAsync → trace file on disk.
func TestIntegration_RealProbeEndToEnd(t *testing.T) {
	rec, tracePath := newTestRecorder(t)

	cleanup := startRecorder(t, rec)
	defer cleanup()

	injector := do.New()
	registerSvc(injector, "database", errTestConnectionRefused)

	probe := health.New(injector,
		health.WithCriticalServices("database"),
		health.WithHealthRecorder(frhealth.NewTrigger(rec)),
	)

	rec.Reset()

	resp := probe.Evaluate(context.Background())

	if resp.Status != health.StatusFail {
		t.Fatalf("expected fail status for failing critical service, got %q", resp.Status)
	}

	drainAndStop(rec)
	assertTraceWritten(t, tracePath)
}
