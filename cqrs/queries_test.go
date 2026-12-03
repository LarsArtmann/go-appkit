package cqrs

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// TestEventService_QueriesForUser pins the per-user read over the query log:
// it returns exactly the records of one user, each carrying its request ID,
// and a zero user matches the anonymous reads.
func TestEventService_QueriesForUser(t *testing.T) {
	t.Parallel()

	eventSvc := newFacadeService(t)
	registerAuditedQuery(t, eventSvc)

	alice, bob := id.NewUserID(), id.NewUserID()
	aliceRequest := dispatchAuditedAs(t, eventSvc, alice)
	dispatchAuditedAs(t, eventSvc, bob)
	dispatchAuditedAs(t, eventSvc, id.UserID{})

	records, err := eventSvc.QueriesForUser(context.Background(), alice)
	if err != nil {
		t.Fatalf("QueriesForUser: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("records for one user: got %d, want 1", len(records))
	}

	if records[0].ID() != aliceRequest {
		t.Errorf("request ID = %v, want %v", records[0].ID(), aliceRequest)
	}

	anonymous, err := eventSvc.QueriesForUser(context.Background(), id.UserID{})
	if err != nil {
		t.Fatalf("QueriesForUser (zero user): %v", err)
	}

	if len(anonymous) != 1 {
		t.Errorf("records for the zero user: got %d, want 1", len(anonymous))
	}
}

// TestEventService_QueriesForActor pins the per-actor read: the actor on the
// record selects the records, independently of the user.
func TestEventService_QueriesForActor(t *testing.T) {
	t.Parallel()

	eventSvc := newFacadeService(t)
	registerAuditedQuery(t, eventSvc)

	actor, other := id.NewActorID(id.ActorUser, "actor-1"), id.NewActorID(id.ActorUser, "actor-2")
	want := dispatchAuditedAs(t, eventSvc, id.NewUserID(), query.WithActor(actor))
	dispatchAuditedAs(t, eventSvc, id.NewUserID(), query.WithActor(other))

	records, err := eventSvc.QueriesForActor(context.Background(), actor)
	if err != nil {
		t.Fatalf("QueriesForActor: %v", err)
	}

	if len(records) != 1 || records[0].ID() != want {
		t.Errorf("records for one actor: got %d (first ID %v), want 1 (ID %v)", len(records), records[0].ID(), want)
	}
}

// TestEventService_QueriesForUserWithoutStore pins the no-store contract: a
// deployment without a query store answers query.ErrJournalRequired instead
// of panicking on the nil store.
func TestEventService_QueriesForUserWithoutStore(t *testing.T) {
	t.Parallel()

	projectionOnly := system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{
			defaultEngineName: {Driver: memoryDriver},
		},
		Instances: []system.InstanceConfig{{Role: system.RoleProjections, Engine: defaultEngineName}},
	}

	eventSvc, err := NewEventService(EventConfig{ // Driver and Deployment are the only inputs under test.
		Driver:     memoryDriver,
		Deployment: &projectionOnly,
	})
	if err != nil {
		t.Fatalf("NewEventService: %v", err)
	}

	t.Cleanup(func() { _ = eventSvc.Shutdown(context.Background()) })

	if _, err = eventSvc.QueriesForUser(
		context.Background(),
		id.NewUserID(),
	); !errors.Is(
		err,
		query.ErrJournalRequired,
	) {
		t.Errorf("QueriesForUser error = %v, want query.ErrJournalRequired", err)
	}

	if _, err = eventSvc.QueriesForActor(
		context.Background(),
		id.NewActorID(id.ActorUser, "x"),
	); !errors.Is(
		err,
		query.ErrJournalRequired,
	) {
		t.Errorf("QueriesForActor error = %v, want query.ErrJournalRequired", err)
	}
}

// TestMergeDomain_QueryAudit pins the audit-level merge: the wrapper's
// default wins over a consumer level while the trail is on, and a consumer
// level passes through once EventConfig.Audit opts out.
func TestMergeDomain_QueryAudit(t *testing.T) {
	t.Parallel()

	on, off, payload := true, false, true

	cases := []struct {
		name   string
		cfg    EventConfig
		domain *system.DomainConfig
		want   query.AuditLevel
	}{
		{name: "default records metadata", cfg: EventConfig{}, want: query.AuditMetadata},
		{
			name:   "payload opt-in records the payload",
			cfg:    EventConfig{AuditPayload: &payload},
			domain: nil,
			want:   query.AuditFull,
		},
		{name: "explicit on records metadata", cfg: EventConfig{Audit: &on}, domain: nil, want: query.AuditMetadata},
		{
			name:   "wrapper default wins over a consumer level",
			cfg:    EventConfig{},
			domain: &system.DomainConfig{QueryAudit: query.AuditOff},
			want:   query.AuditMetadata,
		},
		{
			name:   "opt-out passes the consumer level through",
			cfg:    EventConfig{Audit: &off},
			domain: &system.DomainConfig{QueryAudit: query.AuditFull},
			want:   query.AuditFull,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := tc.cfg
			cfg.Domain = tc.domain

			got := mergeDomain(cfg, newInFlightTracker(), nil, nil)
			if got.QueryAudit != tc.want {
				t.Errorf("QueryAudit = %v, want %v", got.QueryAudit, tc.want)
			}
		})
	}
}

// dispatchAuditedAs dispatches one audited query carrying the metadata opts
// and returns its request ID.
func dispatchAuditedAs(t *testing.T, eventSvc *EventService, userID id.UserID, opts ...query.Option) id.RequestID {
	t.Helper()

	requestID := id.NewRequestID()
	qry := newAuditedQuery(t, nil)
	qry.ApplyOptions(append([]query.Option{query.WithUserID(userID), query.WithRequestID(requestID)}, opts...)...)

	if _, err := DispatchQuery[*auditedQuery, int](context.Background(), eventSvc, qry); err != nil {
		t.Fatalf("dispatch query: %v", err)
	}

	return requestID
}

// TestEventService_QueryLogTrim pins the retention recipe on a real engine:
// on SQLite, TrimQueryLogBefore removes the audit records older than the
// cutoff, so the query log does not grow without bound.
func TestEventService_QueryLogTrim(t *testing.T) {
	t.Parallel()

	eventSvc := newFacadeServiceCfg(t, EventConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "events.db")})
	registerAuditedQuery(t, eventSvc)

	userID := id.NewUserID()
	dispatchAuditedAs(t, eventSvc, userID)
	dispatchAuditedAs(t, eventSvc, userID)

	removed, err := eventSvc.TrimQueryLogBefore(context.Background(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("TrimQueryLogBefore: %v", err)
	}

	if removed != 2 {
		t.Errorf("removed = %d, want 2", removed)
	}

	records, err := eventSvc.QueriesForUser(context.Background(), userID)
	if err != nil {
		t.Fatalf("QueriesForUser after the trim: %v", err)
	}

	if len(records) != 0 {
		t.Errorf("records after the trim: got %d, want 0", len(records))
	}
}

// TestEventService_LogTrimUnavailable pins the engine contract: the memory
// engine cannot sweep, so both trim methods answer system.ErrTrimUnavailable
// instead of failing somewhere else.
func TestEventService_LogTrimUnavailable(t *testing.T) {
	t.Parallel()

	eventSvc := newFacadeService(t)
	ctx := context.Background()

	removed, err := eventSvc.TrimQueryLogBefore(ctx, time.Now())
	if !errors.Is(err, system.ErrTrimUnavailable) {
		t.Errorf("TrimQueryLogBefore error = %v, want system.ErrTrimUnavailable", err)
	}

	if removed != 0 {
		t.Errorf("TrimQueryLogBefore removed = %d, want 0", removed)
	}

	if _, err = eventSvc.TrimCommandLogBefore(ctx, time.Now()); !errors.Is(err, system.ErrTrimUnavailable) {
		t.Errorf("TrimCommandLogBefore error = %v, want system.ErrTrimUnavailable", err)
	}
}
