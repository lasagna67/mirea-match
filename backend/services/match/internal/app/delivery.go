package app

import (
	"context"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/match/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra) *Delivery {
	swipes := repo.NewSwipes(infra.postgres.Pool())
	matchv1.RegisterMatchServiceServer(infra.server, handler.New(service.New(infra.auth, infra.profiles, swipes)))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
