package app

import (
	"context"
	"errors"
	"fmt"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/grpcclient"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/auth"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Infra struct {
	server    *server.Server
	eventConn *grpc.ClientConn
	events    eventv1.EventServiceClient
	auth      auth.Handler
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	// Event listens over plaintext gRPC on the internal Compose network.
	conn, err := grpcclient.New(cfg.EventGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create Event gRPC client: %w", err)
	}
	return &Infra{
		server:    server.NewServer(cfg.HTTP, log),
		eventConn: conn,
		events:    eventv1.NewEventServiceClient(conn),
		auth:      auth.Handler{AllowedOrigins: cfg.AuthAllowedOrigins},
	}, nil
}

func (infra *Infra) Close() error {
	return errors.Join(infra.server.Close(), infra.eventConn.Close())
}

func (infra *Infra) checkEventReady(ctx context.Context) error {
	reply, err := healthpb.NewHealthClient(infra.eventConn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if reply.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return errors.New("Event gRPC server is not serving")
	}
	return nil
}
