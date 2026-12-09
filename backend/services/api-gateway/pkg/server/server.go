package server

import (
	"net"

	shared "github.com/lasagna67/mirea-match/backend/pkg/server"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/logger"
)

type Server = shared.Server

func NewServer(cfg config.HTTPConfig, log *logger.Logger) *Server {
	return shared.NewServer(
		net.JoinHostPort(cfg.Host, cfg.Port),
		cfg.ReadHeaderTimeout,
		cfg.ReadTimeout,
		cfg.WriteTimeout,
		cfg.IdleTimeout,
		log,
	)
}
