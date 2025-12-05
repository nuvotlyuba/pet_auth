package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type Server interface {
	Start() error
	Shutdown(ctx context.Context) error
}

type HTTPServer struct {
	server *http.Server
	logger *slog.Logger
}

func New(cfg serverCfg) *HTTPServer {
	return &HTTPServer{
		server: &http.Server{
			Addr:         cfg.Addr,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		logger: slog.Default(),
	}
}

func (s *HTTPServer) Start() error {
	s.logger.Info("Starting HTTP server on " + s.server.Addr)

	lis, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return err
	}

	err = s.server.Serve(lis)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return nil
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	err := s.server.Shutdown(ctx)
	if err != nil {
		return err
	}

	s.logger.Info("HTTP server successfully stopped")

	return nil
}
