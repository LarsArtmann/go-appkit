package flightrecorder_test

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	fr "github.com/larsartmann/go-flightrecorder"
)

// httpPostJSON issues a context-aware JSON POST against a test server (noctx
// forbids http.Post in tests).
func httpPostJSON(t *testing.T, url string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, nil)
	if err != nil {
		t.Fatalf("building POST %s: %v", url, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}

	return resp
}

// recorderMu serializes tests that call Start/Stop because Go's
// runtime/trace allows only ONE active flight recorder per process.
var recorderMu sync.Mutex

// newTestRecorder creates a flight recorder that writes snapshots to a temp
// file. The caller must hold recorderMu and call Start/Stop/Close within the
// serialized section.
func newTestRecorder(t *testing.T) (*fr.Recorder, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "trace.out")

	rec, err := fr.New(fr.WithFile(path))
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	return rec, path
}

// newBufferRecorder creates a flight recorder that writes snapshots to a
// shared *bytes.Buffer. Use this for multi-capture tests where you need to
// verify that content grows between captures (fr.WithFile opens a lazyFile
// that caches its handle, making file-deletion-based verification unreliable).
func newBufferRecorder(t *testing.T) (*fr.Recorder, *bytes.Buffer) {
	t.Helper()

	buf := &bytes.Buffer{}

	rec, err := fr.New(fr.WithWriter(buf))
	if err != nil {
		t.Fatalf("fr.New() error: %v", err)
	}

	return rec, buf
}

// startRecorder locks the process-global recorder, starts it, and returns
// a cleanup function that stops and closes it.
func startRecorder(t *testing.T, rec *fr.Recorder) func() {
	t.Helper()

	recorderMu.Lock()

	err := rec.Start()
	if err != nil {
		recorderMu.Unlock()
		t.Fatalf("rec.Start() error: %v", err)
	}

	return func() {
		rec.Stop()
		_ = rec.Close()
		recorderMu.Unlock()
	}
}

// newStartedRecorder returns a fresh recorder that is already started and
// stopped/closed automatically when the test ends, plus its trace output
// path.
func newStartedRecorder(t *testing.T) (*fr.Recorder, string) {
	t.Helper()

	rec, tracePath := newTestRecorder(t)
	t.Cleanup(startRecorder(t, rec))

	return rec, tracePath
}

// assertTraceWritten verifies that a non-empty trace file was created.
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

// assertTraceNotWritten verifies that no trace file was created (or is empty).
func assertTraceNotWritten(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		return // File doesn't exist — pass
	}

	if info.Size() > 0 {
		t.Fatalf("expected no trace file but %s has %d bytes", path, info.Size())
	}
}

// gatedWriter is an io.Writer whose Write blocks until released. It proves
// the middleware does not pay trace-write latency on the request path: the
// response must complete while a capture write is stuck on the gate.
type gatedWriter struct {
	startOnce    sync.Once
	doneOnce     sync.Once
	releaseOnce  sync.Once
	writeStarted chan struct{}
	writeDone    chan struct{}
	release      chan struct{}
	mu           sync.Mutex
	data         []byte
}

func newGatedWriter() *gatedWriter {
	return &gatedWriter{
		writeStarted: make(chan struct{}),
		writeDone:    make(chan struct{}),
		release:      make(chan struct{}),
	}
}

func (w *gatedWriter) Write(p []byte) (int, error) {
	w.startOnce.Do(func() { close(w.writeStarted) })

	<-w.release

	w.mu.Lock()
	w.data = append(w.data, p...)
	w.mu.Unlock()

	w.doneOnce.Do(func() { close(w.writeDone) })

	return len(p), nil
}

func (w *gatedWriter) unblock() {
	w.releaseOnce.Do(func() { close(w.release) })
}

func (w *gatedWriter) bytesWritten() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return len(w.data)
}

// waitForTraceFile polls until a non-empty trace file exists at path (async
// captures complete after the request returns; Stop/Close drain, but they
// permanently stop the recorder, so in-flight tests poll instead).
func waitForTraceFile(t *testing.T, path string) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		info, err := os.Stat(path)
		if err == nil && info.Size() > 0 {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatalf("trace file not written within 5s at %s", path)
}

// waitForTraceCount polls until dir holds at least want non-empty files.
func waitForTraceCount(t *testing.T, dir string, want int) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		entries, err := os.ReadDir(dir)
		if err == nil {
			nonEmpty := 0

			for _, entry := range entries {
				info, statErr := entry.Info()
				if statErr == nil && info.Size() > 0 {
					nonEmpty++
				}
			}

			if nonEmpty >= want {
				return
			}
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatalf("dir %s never reached %d non-empty trace files within 5s", dir, want)
}

// countingWriter is a goroutine-safe io.Writer for assertions on async
// captures (bytes.Buffer races with a concurrent capture goroutine under
// -race).
type countingWriter struct {
	mu     sync.Mutex
	total  int
	writes int
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.total += len(p)
	w.writes++

	return len(p), nil
}

func (w *countingWriter) totalBytes() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.total
}

// waitForBytes polls until the writer has received at least want bytes.
func waitForBytes(t *testing.T, w *countingWriter, want int) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if w.totalBytes() >= want {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatalf("writer never reached %d bytes within 5s (have %d)", want, w.totalBytes())
}
