package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/logger"
)

type Server struct {
	http *http.Server
	mux  *http.ServeMux
	log  *logger.Logger
}

func NewServer(
	addr string,
	readHeaderTimeout, readTimeout, writeTimeout, idleTimeout time.Duration,
	log *logger.Logger,
) *Server {
	mux := http.NewServeMux()
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
	return &Server{http: srv, mux: mux, log: log}
}

func (s *Server) Mux() *http.ServeMux {
	return s.mux
}

func (s *Server) Start() error {
	s.log.Info("starting HTTP server", "addr", s.http.Addr)
	return s.http.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s *Server) Close() error {
	return s.http.Close()
}
