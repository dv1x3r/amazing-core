package webserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/dv1x3r/amazing-core/internal/lib/webserver/middleware"
)

type Server struct {
	name   string
	logger *slog.Logger
	server *http.Server
}

func New(logger *slog.Logger, name string, handler http.Handler) *Server {
	stack := middleware.CreateStack(
		middleware.Secure(),
		middleware.IPExtractor(),
		middleware.Logger(logger),
		middleware.Recover(),
		middleware.RateLimiter(200, 300, 3*time.Minute),
	)
	return &Server{
		name:   name,
		logger: logger,
		server: &http.Server{
			Handler:           stack(handler),
			ReadHeaderTimeout: 15 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       120 * time.Second,
		},
	}
}

func (s *Server) ListenAndServe(address string) error {
	s.server.Addr = address
	s.logger.Info("starting the " + s.name + " server on " + address)
	if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) {
	s.logger.Info("shutting down the " + s.name + " server")
	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Error(err.Error())
	}
}
