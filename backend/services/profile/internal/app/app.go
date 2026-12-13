package app

import (
	"context"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/logger"
)

type App struct {
	infra    *Infra
	delivery *Delivery
}

func NewApp(cfg config.Config, log *logger.Logger) (*App, error) {
	infra, err := NewInfra(cfg, log.Named("infra"))
	if err != nil {
		return nil, err
	}

	return &App{
		infra:    infra,
		delivery: NewDelivery(infra),
	}, nil
}

func (app *App) Close() error {
	return app.infra.Close()
}

func (app *App) Healthy(ctx context.Context) error {
	return app.infra.Healthy(ctx)
}

func (app *App) Run(ctx context.Context) error {
	seedCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	err := repo.NewRepository(app.infra.Postgres()).SeedCatalog(seedCtx)
	cancel()
	if err != nil {
		return err
	}
	return app.delivery.Run(ctx)
}
