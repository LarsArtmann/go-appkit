package integration_test

// The native query log through PUBLISHED tags (cqrs v0.11.0 over go-cqrs-lite
// system v4.20.0 + query v4.11.0): the default audit trail is written by
// go-cqrs-lite's own recorder, and a consumer reads one user's queries back.
//
// Proven here:
//  1. A query dispatched with a user on it is recorded exactly once (one
//     writer: the native recorder, no second local one).
//  2. QueriesForUser returns that user's records with their request IDs and
//     none of another user's; the zero user matches the anonymous reads.
//  3. The record carries a correlation ID on every dispatched query.

import (
	"context"
	"testing"
	"time"

	"github.com/larsartmann/go-appkit/cqrs"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
)

func TestCQRSQueryLogPerUserThroughPublishedPins(t *testing.T) {
	t.Parallel()

	es, err := cqrs.NewEventService(cqrs.EventConfig{Driver: "memory"})
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = es.Shutdown(context.Background()) })

	err = cqrs.RegisterQuery[*query.BasicQuery, int](es, "audit.lookup",
		func(context.Context, *query.BasicQuery) (int, error) {
			return 1, nil
		})
	if err != nil {
		t.Fatalf("RegisterQuery: %v", err)
	}

	alice, bob := id.NewUserID(), id.NewUserID()
	aliceRequests := []id.RequestID{
		dispatchLookupAs(t, es, alice),
		dispatchLookupAs(t, es, alice),
	}
	dispatchLookupAs(t, es, bob)
	anonymousRequest := dispatchLookupAs(t, es, id.UserID{})

	records, err := es.QueriesForUser(context.Background(), alice)
	if err != nil {
		t.Fatalf("QueriesForUser: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("records for one user: got %d, want 2", len(records))
	}

	for i, record := range records {
		if record.ID() != aliceRequests[i] {
			t.Errorf("record %d request ID = %v, want %v", i, record.ID(), aliceRequests[i])
		}

		if record.Metadata().CorrelationID.IsZero() {
			t.Errorf("record %d carries no correlation ID", i)
		}
	}

	anonymous, err := es.QueriesForUser(context.Background(), id.UserID{})
	if err != nil {
		t.Fatalf("QueriesForUser (zero user): %v", err)
	}

	if len(anonymous) != 1 || anonymous[0].ID() != anonymousRequest {
		t.Errorf("records for the zero user: got %d, want 1 (%v)", len(anonymous), anonymousRequest)
	}

	total, err := es.QueryStore().LoadQueries(context.Background(), time.Time{})
	if err != nil {
		t.Fatalf("LoadQueries: %v", err)
	}

	if len(total) != 4 {
		t.Errorf("records in the query log: got %d, want 4 (one writer per dispatch)", len(total))
	}
}

// dispatchLookupAs dispatches one audit.lookup query carrying the user and
// returns its request ID.
func dispatchLookupAs(t *testing.T, es *cqrs.EventService, userID id.UserID) id.RequestID {
	t.Helper()

	requestID := id.NewRequestID()
	qry, err := query.New("audit.lookup")
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	qry.ApplyOptions(query.WithUserID(userID), query.WithRequestID(requestID))

	if _, err = cqrs.DispatchQuery[*query.BasicQuery, int](context.Background(), es, qry); err != nil {
		t.Fatalf("dispatch query: %v", err)
	}

	return requestID
}
