package systemd

import (
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestWatchdogInterval_ReadsEnv(t *testing.T) {
	envMu.Lock()
	t.Cleanup(envMu.Unlock)

	t.Setenv("WATCHDOG_USEC", "2000000")
	t.Setenv("WATCHDOG_PID", "")

	interval, err := watchdogInterval()
	if err != nil {
		t.Fatalf("watchdogInterval: %v", err)
	}

	if interval != 2*time.Second {
		t.Errorf("interval = %v, want 2s", interval)
	}
}

func TestWatchdogInterval_UnsetMeansDisabled(t *testing.T) {
	envMu.Lock()
	t.Cleanup(envMu.Unlock)

	t.Setenv("WATCHDOG_USEC", "")

	interval, err := watchdogInterval()
	if err != nil {
		t.Fatalf("watchdogInterval: %v", err)
	}

	if interval != 0 {
		t.Errorf("interval = %v, want 0 when WATCHDOG_USEC is unset", interval)
	}
}

func TestWatchdogInterval_InvalidValueIsClassified(t *testing.T) {
	envMu.Lock()
	t.Cleanup(envMu.Unlock)

	t.Setenv("WATCHDOG_USEC", "not-a-number")

	interval, err := watchdogInterval()
	if err == nil {
		t.Fatal("invalid WATCHDOG_USEC must error")
	}

	if interval != 0 {
		t.Errorf("interval = %v, want 0 on error", interval)
	}

	if code := errorfamily.Code(err); code != "systemd.watchdog_check_failed" {
		t.Errorf("error code = %q, want systemd.watchdog_check_failed", code)
	}
}

func TestRunWatchdog_PingsUntilStopped(t *testing.T) {
	envMu.Lock()
	t.Cleanup(envMu.Unlock)

	sock := newNotifySocket(t)

	stop := make(chan struct{})

	const pingEvery = 20 * time.Millisecond

	pingsBefore := Counters().WatchdogPings

	go runWatchdog(discardLogger(), stop, pingEvery)

	if got := sock.awaitMessage(t, "first WATCHDOG=1"); got != "WATCHDOG=1" {
		t.Fatalf("first datagram = %q, want WATCHDOG=1", got)
	}

	// The counter increments after the datagram is already on the wire,
	// so poll briefly instead of asserting synchronously.
	counterDeadline := time.Now().Add(2 * time.Second)

	for Counters().WatchdogPings == pingsBefore {
		if time.Now().After(counterDeadline) {
			t.Fatal("WatchdogPings never advanced after the first ping")
		}

		time.Sleep(2 * time.Millisecond)
	}

	// More pings arrive while running.
	_ = sock.awaitMessage(t, "second WATCHDOG=1")

	close(stop)

	// Allow the goroutine to observe the close and any in-flight datagram
	// to land, then demand silence for several ping periods.
	_ = sock.collectMessages(t, 100*time.Millisecond)

	sock.assertQuiet(t, 5*pingEvery)
}
