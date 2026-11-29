package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/dokod-fr/quadboard/internal/config"
)

type Server struct {
	server *http.Server
}

func NewServer(cfg config.Config, handler http.Handler) *Server {
	return &Server{
		server: &http.Server{
			Addr:         cfg.Server.Address,
			Handler:      handler,
			ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
			WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		},
	}
}

// Run serves HTTP until ctx is cancelled, then shuts down gracefully,
// letting in-flight requests finish for up to 5 seconds.
func (s *Server) Run(ctx context.Context) error {
	slog.Info("Starting HTTP server", slog.String("address", s.server.Addr))

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		// The server stopped by itself, e.g. the address is already in use.
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	slog.Info("Stopping HTTP server")

	// ctx is already cancelled: the shutdown needs its own deadline.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
