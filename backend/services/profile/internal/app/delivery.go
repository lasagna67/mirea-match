package app

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra) *Delivery {
	profiles := service.NewService(repo.NewRepository(infra.Postgres()))
	pb.RegisterProfileServiceServer(infra.server, handler.NewHandler(profiles))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
