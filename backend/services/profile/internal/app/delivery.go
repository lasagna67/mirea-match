package app

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra) *Delivery {
	var storage minio.Storage
	if infra.minio != nil {
		storage = infra.minio
	}
	profiles := service.NewServiceWithStorage(repo.NewRepository(infra.Postgres()), storage)
	pb.RegisterProfileServiceServer(infra.server, handler.NewHandler(profiles))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
