package app

import (
	"context"
	"errors"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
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
	matches := matchv1.NewMatchServiceClient(infra.matchConn)
	profiles := service.NewServiceWithStorageAndMatchChecker(repo.NewRepository(infra.Postgres()), storage,
		func(ctx context.Context, viewerID, profileUserID string) (bool, error) {
			response, err := matches.HasActiveMatch(ctx, &matchv1.HasActiveMatchRequest{ViewerId: viewerID, ProfileUserId: profileUserID})
			if err != nil {
				return false, err
			}
			if response == nil {
				return false, errors.New("Match returned no access check")
			}
			return response.GetMatched(), nil
		})
	pb.RegisterProfileServiceServer(infra.server, handler.NewHandler(profiles))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
