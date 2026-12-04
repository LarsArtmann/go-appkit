package appkit

import (
	"context"
	"os/signal"
	"syscall"
)

// Run starts the service and blocks until a signal is received, ctx is cancelled,
// or the server encounters an error. Handles graceful drain + shutdown internally.
func (s *Service) Run(ctx context.Context) error {
	errCh, err := s.Start() //nolint:contextcheck // Start is context-free by API design; Run owns the lifecycle ctx
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		s.Logger.Info("context cancelled, shutting down")
	case serveErr := <-errCh:
		return serveErr
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.cfg.ShutdownTimeout)
	defer cancel()

	return s.Shutdown(shutdownCtx)
}
