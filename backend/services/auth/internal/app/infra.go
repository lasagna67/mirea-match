package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/auth/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/auth/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/auth/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/auth/pkg/postgres"
	"github.com/lasagna67/mirea-match/backend/services/auth/pkg/redis"
)

type Infra struct {
	server   *grpcserver.Server
	postgres *postgres.Postgres
	redis    *redis.Redis
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	cache, err := redis.NewRedis(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, errors.Join(err, cache.Close())
	}

	return &Infra{
		server:   grpcserver.NewServer(cfg.GRPC, log),
		postgres: db,
		redis:    cache,
	}, nil
}

func (infra *Infra) Postgres() *postgres.Postgres {
	return infra.postgres
}

func (infra *Infra) Close() error {
	infra.server.Close()
	return errors.Join(infra.redis.Close(), infra.postgres.Close())
}

func (infra *Infra) Healthy(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := infra.postgres.Healthy(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	if err := infra.redis.Healthy(ctx); err != nil {
		return fmt.Errorf("ping Redis: %w", err)
	}
	return nil
}
