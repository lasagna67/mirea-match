package grpcserver

import (
	"net"

	shared "github.com/lasagna67/mirea-match/backend/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/notifications/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notifications/pkg/logger"
)

type Server = shared.Server

func NewServer(cfg config.GRPCConfig, log *logger.Logger) *Server {
	return shared.NewServer(net.JoinHostPort(cfg.Host, cfg.Port), log)
}
