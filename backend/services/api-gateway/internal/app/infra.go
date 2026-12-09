package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/postgres"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/server"
)

type Infra struct {
	server   *server.Server
	postgres *postgres.Postgres
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}

	return &Infra{
		server:   server.NewServer(cfg.HTTP, log),
		postgres: db,
	}, nil
}

func (infra *Infra) Postgres() *postgres.Postgres {
	return infra.postgres
}

func (infra *Infra) Close() error {
	err := infra.server.Close()
	if infra.postgres == nil {
		return err
	}
	return errors.Join(err, infra.postgres.Close())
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
