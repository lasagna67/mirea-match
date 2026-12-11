package app

import (
	"context"

	authv1 "github.com/lasagna67/mirea-match/backend/api/proto/auth/v1"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/auth/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra) *Delivery {
	users := repo.NewUsers(infra.postgres.Pool())
	sessions := repo.NewSessions(infra.redis.Client())
	auth := service.NewAuth(users, sessions)
	authv1.RegisterAuthServiceServer(infra.server, handler.NewAuthServer(auth))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
