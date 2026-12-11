package app

import (
	"context"

	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/postgres"
)

type Infra struct {
	server   *grpcserver.Server
	postgres *postgres.Postgres
	minio    *minio.MinIO
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	var storage *minio.MinIO
	if cfg.MinIO.BucketName != "" {
		var err error
		storage, err = minio.NewMinIO(cfg.MinIO)
		if err != nil {
			return nil, err
		}
	}

	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}

	return &Infra{
		server:   grpcserver.NewServer(cfg.GRPC, log),
		postgres: db,
		minio:    storage,
	}, nil
}

func (infra *Infra) Postgres() *postgres.Postgres {
	return infra.postgres
}

func (infra *Infra) Close() error {
	infra.server.Close()
	if infra.postgres == nil {
		return nil
	}
	return infra.postgres.Close()
}

func (infra *Infra) Healthy(ctx context.Context) error {
	if infra.postgres == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := infra.postgres.Healthy(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return nil
}
