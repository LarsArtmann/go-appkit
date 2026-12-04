package cqrs

import (
	"log/slog"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	fr "github.com/larsartmann/go-flightrecorder"
)

// Engine names and driver identifiers used by the default deployment.
const (
	defaultEngineName   = "primary"
	defaultSQLiteDriver = "sqlite"
	memoryDriver        = "memory"
	auxCloserName       = "appkit-cqrs-aux-db"
)

// EventConfig configures the CQRS event service.
//
// Storage resolves in this precedence: Deployment (a fully pre-loaded
// operator config) > ConfigPath (koanf YAML + CQRS_ env overrides) >
// Driver/DSN/Pragmas (defaults: sqlite driver, file-backed).
type EventConfig struct {
	// DSN is the database path or connection string. Required unless
	// ConfigPath or Deployment is set, or Driver is "memory" for an
	// in-process store (tests).
	DSN string

	// Driver is the metaengine driver name: "sqlite" (default), "memory",
	// "pebble", "postgres", ... Drivers beyond "sqlite" and "memory" must be
	// blank-imported by the consumer so they self-register — a missing
	// blank import fails construction with "unknown driver".
	Driver string

	// Pragmas are SQLite pragmas passed to the sqlite driver (e.g.
	// "journal_mode=WAL"). Ignored by other drivers.
	Pragmas []string

	// ConfigPath loads the DeploymentConfig from a YAML file (system.LoadConfig:
	// koanf tags + CQRS_ env overrides, e.g. CQRS_ENGINES__PRIMARY__DRIVER).
	// When set, DSN/Driver/Pragmas are ignored. Optional.
	ConfigPath string

	// Deployment is a fully pre-loaded operator config. When set it wins over
	// every other storage field. The config MUST declare a RoleProjections
	// instance so the projection host exists. Optional.
	Deployment *system.DeploymentConfig

	// Logger receives projection host lifecycle events: worker crashes,
	// restarts, dead-letter captures, and shutdowns. Wire the same logger
	// you hand to appkit.Service so projection trouble lands in one place.
	// Default: slog.Default().
	Logger *slog.Logger

	// DLQ enables poison-event capture for projections. When nil (default),
	// a repeatedly failing event eventually exhausts the worker's restart
	// budget and the projection stalls in WorkerFailed. When set, events that
	// fail more than DLQ.Threshold times are quarantined in a dead-letter
	// store and the checkpoint advances — one poison event cannot stall a
	// projection. See DLQConfig for store and threshold defaults.
	DLQ *DLQConfig

	// FlightRecorder captures a runtime/trace snapshot when a projection
	// worker exhausts its restart budget and transitions to WorkerFailed.
	// The type is github.com/larsartmann/go-flightrecorder — the same
	// recorder the appkit/flightrecorder middleware module uses, so ONE
	// shared recorder instance can serve both HTTP-level and
	// projection-level captures. Go still allows only ONE active flight
	// recorder per process; start it once, typically at application
	// startup — snapshots go to the recorder's configured writer.
	// Default trigger: capture on every terminal failure (rare and
	// high-signal); customize via FlightRecorderTrigger.
	FlightRecorder *fr.Recorder

	// FlightRecorderTrigger decides whether a terminal projection-worker
	// failure captures a trace snapshot. It receives an fr.TriggerContext
	// (Kind "projection", Type = projection name, Err = terminal error)
	// and is evaluated synchronously on the worker goroutine — keep it
	// fast. Nil (default) captures every terminal failure (fr.OnAlways).
	// Only consulted when FlightRecorder is set.
	FlightRecorderTrigger fr.TriggerFunc

	// Metrics observes projection host lifecycle events: processed and
	// errored events, dead-letter captures, worker restarts and terminal
	// failures, and checkpoint advance with lag. Implementations must be
	// safe for concurrent use and must not block (the host records
	// fire-and-forget from every worker goroutine). The interface is
	// backend-agnostic — forward the calls to Prometheus, OTel, or any
	// stats sink. Nil (default) disables metrics.
	Metrics projectionhost.MetricsRecorder

	// CheckpointStore overrides the projection checkpoint store. When nil
	// (default), checkpoints persist via system's engine-backed checkpoint
	// store (ADR-0142: the system_checkpoints collection on the projection
	// engine) where the engine supports it — sqlite and postgres deployments
	// persist across restarts; memory deployments do not. Use this to force a
	// custom store for any driver (e.g. the legacy SQL checkpoint table via
	// eventstore.NewSQLiteCheckpointStore — see the README upgrade note).
	CheckpointStore event.CheckpointStore

	// CommandMiddleware wraps every command dispatched through the service
	// (see RegisterCommand). The in-flight drain tracker is installed
	// outermost automatically. Nil (default) installs no middleware —
	// compose a chain via DefaultCommandMiddleware and append your own.
	CommandMiddleware []command.Middleware

	// QueryMiddleware wraps every query dispatched through the service
	// (see RegisterQuery). Nil (default) installs no middleware.
	QueryMiddleware []query.Middleware

	// Audit turns the default command/query audit trail off. The audit
	// recorders persist every dispatched command and query into the
	// system's audit stores (with tracing metadata stamped into each
	// record), which is what feeds the cqrs-htmx /cqrs/commands and
	// /cqrs/queries panels: go-cqrs-lite leaves those stores unwritten by
	// default, so without this the panels stay empty forever. Nil or
	// &true (default) audits; &false opts out. Audit is best-effort:
	// persistence failures log and never fail the operation.
	Audit *bool

	// AuditPayload records each audited query's payload beside its type.
	// Nil or &false (default) records type, request ID and timing only, so a
	// read-side record stays small and never holds what a user typed. &true
	// records the payload too (go-cqrs-lite's query.AuditFull level), which is
	// what a recommendation or a usage analysis needs in order to know WHAT
	// was asked. A query exposes its payload to the audit only by
	// implementing query.PayloadCarrier; every other query is recorded without
	// it. No effect when Audit is off.
	AuditPayload *bool

	// HostOptions are passed through to the projection host for advanced
	// tuning (WithMaxRestarts, WithBackoff, WithBatchSize,
	// WithShutdownTimeout, ...). Options derived from Logger, Metrics,
	// FlightRecorder, and DLQ are appended after these, so derived wiring
	// wins conflicts.
	HostOptions []projectionhost.HostOption

	// Domain passes a system.DomainConfig through to the composition root,
	// unlocking the metaengine read-model surface that raw host projections
	// cannot express: Lookup/QuerySet/Count declarations (typed reads via
	// the System accessor), Evolve folds, the Events coeffect typo gate,
	// Timers, command-domain middleware, and shutdown ordering. Nil (default)
	// keeps the wrapper's raw-projection behavior unchanged.
	//
	// Timers (updated 2026-10-09): schedulers registered inside
	// Domain.Timers start with StartProjections and ARE stopped by Shutdown
	// — upstream system stops managed timers in Close phase 0 (ADR-0142
	// lifecycle; tripwire flipped 2026-10-09).
	//
	// Merge contract: the wrapper's in-flight drain tracker stays outermost;
	// its host-bootstrap projection is appended only when Domain declares no
	// projections of its own; derived host-option wiring wins conflicts;
	// CheckpointStore on THIS config wins over Domain.CheckpointStore. See
	// the README "Domain declarations" section for examples.
	Domain *system.DomainConfig
}

// DLQConfig configures the projection dead-letter queue.
type DLQConfig struct {
	// Threshold is the number of handler failures before an event is
	// quarantined. Values <= 0 keep the projectionhost default (3).
	Threshold int

	// Store persists dead-letter entries. When nil (default), a SQLite-backed
	// store is created in the service's own SQLite database (table
	// projection_dead_letters), so entries survive restarts. Required when
	// the resolved driver is not "sqlite". Provide
	// projectionhost.NewMemoryDeadLetterStore for ephemeral tests.
	Store projectionhost.DeadLetterStore
}

// defaultSQLitePragmas returns the pragmas applied when the resolved
// driver is sqlite and the consumer supplied none. WAL enables concurrent
// readers next to the projection host's checkpoint/DLQ writes; busy_timeout
// absorbs transient lock contention. v0.4.0 (stack/sqlite) shipped the
// same defaults.
func defaultSQLitePragmas() []string {
	return []string{"journal_mode=WAL", "busy_timeout=5000"}
}
