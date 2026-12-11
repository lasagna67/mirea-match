package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/postgres"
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

func (infra *Infra) Close() error {
	infra.server.Close()
	return infra.postgres.Close()
}

func (infra *Infra) Healthy(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := infra.postgres.Healthy(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return nil
}
