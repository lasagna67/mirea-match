package app

import (
	"context"

	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notifications/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notifications/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/notifications/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/notifications/pkg/postgres"
)

type Infra struct {
	server   *grpcserver.Server
	postgres *postgres.Postgres
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}

	return &Infra{
		server:   grpcserver.NewServer(cfg.GRPC, log),
		postgres: db,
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
