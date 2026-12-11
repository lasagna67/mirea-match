package app

import (
	"context"

	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/moderation/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra) *Delivery {

	repository := repo.NewPostgresRepository(infra.Postgres())
	service := service.New(repository)
	moderationv1.RegisterModerationServiceServer(infra.server, grpc.New(service))

	infra.server.RegisterHealth()
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
