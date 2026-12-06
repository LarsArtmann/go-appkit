package integration_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-sse/ssetest"
)

// naiveSignal is the wrong wiring's announcement: a locally-built
// realtime.FoldedSignal sent BEFORE the fold runs (the notify-on-append
// shape the contract forbids).
type naiveSignal struct {
	name string
	id   string
}

func (s naiveSignal) EventName() string { return s.name }
func (s naiveSignal) EventID() string   { return s.id }

// naivePreFoldProjection emits the signal before folding (the wrong
// wiring) and defers its marker write until the test has OBSERVED the
// stale broadcast — with a hard 2s fallback, because a fold that blocks
// indefinitely would deadlock the engine itself: watermill's
// GoChannel.Publish waits for the worker to take the message, so a
// gated fold back-pressures the whole command dispatch path (found the
// hard way — the first control design hung the suite for 10m). The
// ordering is still deterministic: FoldedSource snapshots at signal
// receipt (before the marker write can happen), and the SSE payload the
// test asserts on is the frozen copy from that snapshot.
type naivePreFoldProjection struct {
	inner    *markerProjection
	out      chan<- naiveSignal
	observed chan struct{}
}

func (p *naivePreFoldProjection) Name() string { return p.inner.Name() }

func (p *naivePreFoldProjection) EventTypes() []event.Type { return p.inner.EventTypes() }

func (p *naivePreFoldProjection) Handle(ctx context.Context, evt event.Event) error {
	p.out <- naiveSignal{name: string(evt.Type()), id: evt.ID().String()}

	select {
	case <-p.observed:
	case <-time.After(2 * time.Second):
	}

	return p.inner.Handle(ctx, evt)
}

// TestFoldedContract_PreFoldWiringFailsTheSameAssertion is the negative
// control: the SAME assertion shape must FAIL for a naive pre-fold wiring,
// or the discriminator discriminates nothing. The marker write is deferred
// (non-blockingly) until this test has read the stale broadcast, so the
// snapshot FoldedSource took provably predates the fold.
func TestFoldedContract_PreFoldWiringFailsTheSameAssertion(t *testing.T) {
	t.Parallel()

	store := newMarkerStore()
	observed := make(chan struct{})

	naive := make(chan naiveSignal, 1)

	h := newFoldedHarness(t,
		&naivePreFoldProjection{inner: &markerProjection{store: store}, out: naive, observed: observed})
	defer func() { _ = h.stream.Body.Close() }() //respdrain:ignore SSE stream — Close IS the disconnect

	ctx := t.Context()

	realtime.FoldedSource(ctx, naive, store.snapshot, h.hub)

	if status := postStatus(t, h.base+"/things"); status != http.StatusNoContent {
		t.Fatalf("POST /things status = %d, want 204", status)
	}

	// The marker write is still deferred: any broadcast arriving now is
	// provably pre-fold, and its payload is the frozen snapshot from
	// signal time.
	events := ssetest.MustReadNEvents(t, h.stream.Body, 1)
	evt := events[0]

	if evt.Type != "folded.thing_added" || evt.ID == "" {
		t.Fatalf("SSE event = %q/%q, want folded.thing_added with an id", evt.Type, evt.ID)
	}

	if strings.Contains(evt.Data(), markerFor(evt.ID)) {
		t.Fatalf(
			"pre-fold broadcast payload %q already contains the marker %q — the control is not discriminating",
			evt.Data(), markerFor(evt.ID),
		)
	}

	// Let the deferred fold complete; the marker lands after the stale
	// broadcast was already received — exactly the client-visible
	// staleness the real contract exists to prevent.
	close(observed)
}
