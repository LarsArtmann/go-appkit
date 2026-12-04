package appkit

import (
	"context"
	"errors"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// logPhase emits the per-phase shutdown line: a stable message carrying the
// phase name and its duration.
func (s *Service) logPhase(phase string, start time.Time) {
	s.Logger.Info("shutdown phase complete", "phase", phase, "duration", time.Since(start))
}

// logStartupPhase emits the startup phase line, mirroring logPhase so a
// boot can be diagnosed from logs alone. Emitted only when the phase
// succeeded — a failed startup surfaces through Start's classified error
// instead, and a service that never serves must not log completion lines.
func (s *Service) logStartupPhase(phase string, start time.Time) {
	s.Logger.Info("startup phase complete", "phase", phase, "duration", time.Since(start))
}

// runStartHooks invokes each configured StartHook in order and joins the
// errors; Start aborts on any failure, closing the listener again.
func (s *Service) runStartHooks(ctx context.Context) error {
	return s.runHooks(ctx, s.cfg.StartHooks, "server.start_hook_failed", "start hook failed")
}

// runDrainHooks invokes each configured DrainHook in order with the shutdown
// context and joins the errors. Hooks run at most once per service: Shutdown
// is a no-op after the first call.
func (s *Service) runDrainHooks(ctx context.Context) error {
	return s.runHooks(ctx, s.cfg.DrainHooks, "server.drain_hook_failed", "drain hook failed")
}

// runShutdownHooks invokes each configured ShutdownHook in order with the
// shutdown context and joins the errors. Hooks run at most once per service:
// Shutdown is a no-op after the first call.
func (s *Service) runShutdownHooks(ctx context.Context) error {
	return s.runHooks(ctx, s.cfg.ShutdownHooks, "server.shutdown_hook_failed", "shutdown hook failed")
}

// runHooks invokes each hook in order, letting every hook run even when an
// earlier one fails, and joins each failure as an Infrastructure error under
// the phase-specific code consumers match on. A hook that already returns an
// errorfamily error keeps its own classification (WrapOnce — no re-wrap
// nesting); foreign errors gain the phase code, and every failure carries
// its hook position in the error context.
func (s *Service) runHooks(ctx context.Context, hooks []Hook, code, message string) error {
	var errs []error

	for i, hook := range hooks {
		err := hook(ctx)
		if err != nil {
			errs = append(errs, errorfamily.WrapOnce(err, errorfamily.Infrastructure, code, message).
				WithContextf("hook_index", "%d", i))
		}
	}

	return errors.Join(errs...)
}
