package cqrs

import (
	"slices"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"github.com/samber/lo"
)

// hostBootstrapDeclaration names the zero-entry count projection that
// guarantees system.New creates the projection host even when consumers only
// register raw host projections (the host is built exclusively when
// DomainConfig.Projections is non-empty). It counters no event types and has
// no read-model cost.
const hostBootstrapDeclaration = "appkit-host"

// bootstrapSample is the decoder sample for the never-emitted bootstrap
// event type.
type bootstrapSample struct {
	ID string
}

// bootstrapProjections returns the host-guaranteeing declaration used when no
// consumer Domain declares projections of its own.
func bootstrapProjections() []system.ProjectionDeclaration {
	return []system.ProjectionDeclaration{
		system.Count(hostBootstrapDeclaration).
			On("appkit.internal.never", bootstrapSample{ID: ""}, 1, "ID").
			Done(),
	}
}

// mergeDomain folds the consumer's EventConfig.Domain into the
// wrapper-derived system.DomainConfig handed to system.New.
//
// Merge contract (pinned by domain_merge_test.go):
//
//   - Middleware: [in-flight drain tracker] + [command auditor, default-ON]
//   - Domain.Middleware + CommandMiddleware — the tracker stays outermost
//     so drain times the whole chain; the auditor sits directly beneath it
//     so even downstream-rejected commands are audited.
//   - QueryAudit: set from EventConfig.Audit and AuditPayload (default ON:
//     the native recorder is the one writer of the query log). With Audit
//     off, the consumer's own Domain.QueryAudit passes through untouched.
//   - Projections: the wrapper's host-bootstrap declaration is appended ONLY
//     when the consumer declares none (system.New builds the projection host
//     exclusively when DomainConfig.Projections is non-empty).
//   - ProjectionHostOptions: Domain.ProjectionHostOptions, then
//     EventConfig.HostOptions, then the wrapper's derived wiring — derived
//     wiring wins conflicts.
//   - CheckpointStore: EventConfig.CheckpointStore (the wrapper's knob) wins;
//     otherwise Domain.CheckpointStore applies; nil means system's
//     engine-backed default (ADR-0142).
//   - Everything else (Commands, Queries, Timers, Events,
//     DisableCoeffectValidation, Evolutions, ProjectionDecoder,
//     ProjectionTypeDecoder, ProjectionEventDecoder, ShutdownDependencies)
//     passes through verbatim.
//
// A nil Domain yields the pre-seam wrapper behavior byte-for-byte.
func mergeDomain(
	cfg EventConfig,
	inFile *inFlightTracker,
	dlqStore projectionhost.DeadLetterStore,
	cmdAudit *commandAuditor,
) system.DomainConfig {
	derivedHostOptions := cfg.hostOptions(dlqStore)

	// Head of every chain: the drain tracker outermost, then the default-ON
	// command auditor (inert until its store binds) so even downstream-
	// rejected commands are audited.
	head := []command.Middleware{inFile.commandMiddleware()}
	if cmdAudit != nil {
		head = append(head, cmdAudit.middleware())
	}

	level := queryAuditLevel(cfg)

	if cfg.Domain == nil {
		return system.DomainConfig{ //nolint:exhaustruct_v5 // domain registration is the consumer's job
			Middleware:            append(head, cfg.CommandMiddleware...),
			Projections:           bootstrapProjections(),
			ProjectionHostOptions: derivedHostOptions,
			CheckpointStore:       cfg.CheckpointStore,
			QueryAudit:            level,
		}
	}

	domain := *cfg.Domain // shallow copy: declarations are immutable once built

	if cfg.Audit == nil || *cfg.Audit {
		domain.QueryAudit = level
	}

	domain.Middleware = concatCommandMiddleware(head, domain.Middleware, cfg.CommandMiddleware)
	domain.ProjectionHostOptions = append(
		slices.Clone(domain.ProjectionHostOptions), derivedHostOptions...)

	if len(domain.Projections) == 0 {
		domain.Projections = bootstrapProjections()
	}

	if cfg.CheckpointStore != nil {
		domain.CheckpointStore = cfg.CheckpointStore
	}

	return domain
}

// concatCommandMiddleware concatenates middleware groups into a fresh slice,
// so no caller-owned backing array is ever written through (mirrors the
// lifecycle module's concatMiddlewares invariant; lo.Flatten allocates a fresh slice).
func concatCommandMiddleware(groups ...[]command.Middleware) []command.Middleware {
	return lo.Flatten(groups)
}
