package cqrs

import (
	"context"
	// aux *sql.DB backs the default DLQ and checkpoint store
	// (projectionhost.DeadLetterStore — host plumbing, not a CQRS table;
	// the rule itself dismisses non-CQRS tables). CQRS state rides the
	// metaengine engines via system.New.
	//cqrs-lint:ignore(E023)
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// resolveDeployment maps EventConfig onto a system.DeploymentConfig using
// the documented precedence: Deployment > ConfigPath > Driver/DSN/Pragmas.
func resolveDeployment(cfg EventConfig) (system.DeploymentConfig, error) {
	if cfg.Deployment != nil {
		return *cfg.Deployment, nil
	}

	if cfg.ConfigPath != "" {
		loaded, err := system.LoadConfig(cfg.ConfigPath)
		if err != nil {
			return system.DeploymentConfig{}, errorfamily.WrapInfrastructuref(
				err, "cqrs.config_load_failed", "failed to load config %q", cfg.ConfigPath,
			)
		}

		return loaded, nil
	}

	driver, dsn, pragmas, err := resolveStorage(cfg)
	if err != nil {
		return system.DeploymentConfig{}, err
	}

	return defaultDeployment(driver, dsn, pragmas), nil
}

// resolveStorage resolves the Driver/DSN/Pragmas triple. A missing DSN is a
// Rejection unless the driver is explicitly "memory" (in-process store for
// tests).
func resolveStorage(cfg EventConfig) (string, string, []string, error) {
	driver := cfg.Driver
	dsn := cfg.DSN

	if driver == "" {
		driver = defaultSQLiteDriver
	}

	if dsn == "" && driver != memoryDriver {
		return "", "", nil, errorfamily.NewRejection(
			"cqrs.path_required",
			"DSN is required (use Driver \"memory\" for an in-process store)",
		)
	}

	pragmas := cfg.Pragmas

	if driver == defaultSQLiteDriver && len(pragmas) == 0 {
		pragmas = defaultSQLitePragmas()
	}

	return driver, dsn, pragmas, nil
}

// defaultDeployment fills the canonical three-tier topology (ADR-0165) via
// system.Standard: a source-of-truth instance and a dedicated query-audit
// instance on the declared engine, projections pooled over every declared
// engine (one here, so the pool is that engine). The engine itself — driver,
// DSN, pragmas — stays operator-owned; Standard only fills instances.
func defaultDeployment(driver, dsn string, pragmas []string) system.DeploymentConfig {
	return system.Standard(
		system.DeploymentConfig{ //nolint:exhaustruct_v5 // optional operator fields intentionally zero
			Engines: map[string]system.EngineConfig{
				defaultEngineName: { //nolint:exhaustruct_v5 // priority and views intentionally default
					Driver: driver, DSN: dsn, Pragmas: pragmas,
				},
			},
		},
	)
}

// openAuxResources opens the auxiliary *sql.DB backing the default DLQ
// store (the only remaining aux consumer since checkpoints moved to
// system's engine-backed default, ADR-0142). It returns no aux handle when
// the deployment is not sqlite-with-file or the DLQ is disabled or
// consumer-supplied.
func openAuxResources( //nolint:ireturn // upstream interface
	cfg EventConfig,
	deployment system.DeploymentConfig,
) (*sql.DB, projectionhost.DeadLetterStore, error) {
	wantDefaultDLQ := wantsDefaultDLQ(cfg)
	sqliteFile := deploymentUsesSQLiteFile(deployment)

	if !wantDefaultDLQ || !sqliteFile {
		if wantDefaultDLQ && !sqliteFile {
			return nil, nil, errorfamily.NewRejection(
				"cqrs.dlq_store_required",
				`DLQConfig.Store is required when the driver is not "sqlite"`,
			)
		}

		return nil, dlqStoreOrNil(cfg), nil
	}

	aux, openErr := sql.Open(defaultSQLiteDriver, auxDSN(cfg, deployment))
	if openErr != nil {
		return nil, nil, errorfamily.WrapInfrastructuref(
			openErr,
			"cqrs.open_failed",
			"failed to open auxiliary database at %s",
			auxDSN(cfg, deployment),
		)
	}

	dlqStore, storeErr := buildAuxStores(context.Background(), cfg, aux)
	if storeErr != nil {
		// cqrs-lint:ignore(C023) error-path cleanup: storeErr is the reported error; the close outcome cannot change the outcome
		_ = aux.Close()

		return nil, nil, storeErr
	}

	return aux, dlqStore, nil
}

// deploymentUsesSQLiteFile reports whether the deployment resolves to a
// sqlite driver with a file DSN (the only shape the aux handle supports).
func deploymentUsesSQLiteFile(deployment system.DeploymentConfig) bool {
	for _, eng := range deployment.Engines {
		if eng.Driver == defaultSQLiteDriver && eng.DSN != "" {
			return true
		}
	}

	return false
}

// wantsDefaultDLQ reports whether the config needs a default (SQL-backed)
// dead-letter store.
func wantsDefaultDLQ(cfg EventConfig) bool {
	return cfg.DLQ != nil && cfg.DLQ.Store == nil
}

// dlqStoreOrNil returns the consumer-supplied dead-letter store, if any.
func dlqStoreOrNil(cfg EventConfig) projectionhost.DeadLetterStore { //nolint:ireturn // upstream interface
	if cfg.DLQ == nil {
		return nil
	}

	return cfg.DLQ.Store
}

// auxDSN picks the file DSN the aux handle opens: the first sqlite file
// engine in the deployment, falling back to the config-level DSN. A busy
// timeout is injected so DLQ writes wait out engine-side lock contention
// instead of failing with SQLITE_BUSY.
func auxDSN(cfg EventConfig, deployment system.DeploymentConfig) string {
	dsn := ""

	for _, name := range sortedEngineNames(deployment) {
		eng := deployment.Engines[name]

		if eng.Driver == defaultSQLiteDriver && eng.DSN != "" {
			dsn = eng.DSN

			break
		}
	}

	if dsn == "" {
		dsn = cfg.DSN
	}

	const busyParam = "_pragma=busy_timeout(5000)"

	if strings.Contains(dsn, "?") {
		return dsn + "&" + busyParam
	}

	return dsn + "?" + busyParam
}

// sortedEngineNames returns the deployment's engine names in deterministic
// order.
func sortedEngineNames(deployment system.DeploymentConfig) []string {
	return slices.Sorted(maps.Keys(deployment.Engines))
}

// buildAuxStores creates the default DLQ store on the aux handle, honoring
// consumer overrides.
func buildAuxStores( //nolint:ireturn // upstream interface
	ctx context.Context,
	cfg EventConfig,
	handle *sql.DB,
) (projectionhost.DeadLetterStore, error) {
	dlqStore := dlqStoreOrNil(cfg)

	if wantsDefaultDLQ(cfg) {
		store, err := projectionhost.NewSQLiteDeadLetterStore(ctx, handle)
		if err != nil {
			return nil, errorfamily.WrapInfrastructure(
				err, "cqrs.dlq_provision_failed", "failed to create dead-letter store",
			)
		}

		dlqStore = store
	}

	return dlqStore, nil
}

// buildSystem constructs the system.System with derived host options and
// middleware wiring for the C/Q facade. The in-flight drain tracker is
// installed outermost and registered as a system.Drainer so sys.Drain (and
// GracefulClose) waits for entire command chains. dlqStore is the resolved
// default dead-letter store (nil when DLQ is disabled or consumer-supplied).
func buildSystem(
	cfg EventConfig,
	deployment system.DeploymentConfig,
	dlqStore projectionhost.DeadLetterStore,
) (*system.System, error) {
	inFile := newInFlightTracker()

	// Default-ON audit trail (EventConfig.Audit opts out): both recorders are
	// installed only after system.New has built the stores they write to, so
	// they are assembled first and wired below.
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	auditOn := cfg.Audit == nil || *cfg.Audit

	var cmdAudit *commandAuditor

	if auditOn {
		cmdAudit = newCommandAuditor(logger)
	}

	sys, err := system.New(context.Background(), mergeDomain(cfg, inFile, dlqStore, cmdAudit), deployment)
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(
			err, "cqrs.system_failed", "failed to create CQRS system",
		)
	}

	sys.RegisterDrainer(inFile)

	if cmdAudit != nil {
		cmdAudit.bind(sys.CommandStore())
	}

	// Query correlation runs first, directly inside the native recorder that
	// system.New installed (DomainConfig.QueryAudit), so every audited record
	// correlates with its request. Consumer middleware is added after it.
	if auditOn {
		installQueryCorrelation(sys)
	}

	if len(cfg.QueryMiddleware) > 0 {
		// Idempotency is deliberately not a framework default
		// (DefaultCommandMiddleware policy): duplicate-command semantics belong
		// to the consumer, who appends middleware.CommandIdempotency over their
		// own durable store. This line wires the QUERY dispatcher — no side
		// effects to dedupe.
		sys.QueryDispatcher().Use(cfg.QueryMiddleware...)
	}

	return sys, nil
}

// logScreamFindings surfaces the system's construction-time safety report
// through the config's logger so volatile-driver and durability-downgrade
// deployments are visible at boot instead of only via ScreamReport().
// WARN+OVERRIDE findings log at WARN (the operator can silence them via the
// deployment's acknowledge_warnings), ADVISORY at INFO, and SCREAM at ERROR
// (unreachable after a successful system.New, kept defensive). A clean
// report logs nothing.
func logScreamFindings(cfg EventConfig, sys *system.System) {
	report := sys.ScreamReport()
	if report == nil || len(report.Diagnostics) == 0 {
		return
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	for _, diag := range report.Diagnostics {
		switch diag.Tier {
		case system.TierWarnOverride:
			logger.Warn("cqrs: deployment safety finding — acknowledge via acknowledge_warnings if intended",
				"rule", diag.Rule, "detail", diag.Detail, "tier", string(diag.Tier))
		case system.TierAdvisory:
			logger.Info("cqrs: deployment advisory", "rule", diag.Rule, "detail", diag.Detail)
		case system.TierScream:
			logger.Error("cqrs: deployment safety violation", "rule", diag.Rule, "detail", diag.Detail)
		}
	}
}

// closeOnConstructionFailure tears down the half-built aux handle when
// NewEventService aborts. The primary error is returned untouched when the
// close succeeds; a close failure is appended with errors.Join so a double
// failure is never silently discarded.
func closeOnConstructionFailure(aux io.Closer, err error) error {
	if aux == nil {
		return err
	}

	if db, ok := aux.(*sql.DB); ok && db == nil {
		return err
	}

	closeErr := aux.Close()
	if closeErr != nil {
		return errors.Join(err, closeErr)
	}

	return err
}
