package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/webpush"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/postgres"
)

type Infra struct {
	sender   *webpush.Sender
	server   *grpcserver.Server
	postgres *postgres.Postgres
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	enabled, err := cfg.PushEnabled()
	if err != nil {
		return nil, err
	}
	var sender *webpush.Sender
	if enabled {
		sender, err = webpush.New(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
		if err != nil {
			return nil, fmt.Errorf("initialize Web Push: %w", err)
		}
	} else {
		log.Info("Web Push disabled: VAPID settings are empty")
	}

	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}

	return &Infra{
		sender:   sender,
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
