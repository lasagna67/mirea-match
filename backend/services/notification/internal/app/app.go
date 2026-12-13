package app

import (
	"context"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/logger"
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
		delivery: NewDelivery(infra, log.Named("inbox").Logger, cfg),
	}, nil
}

func (app *App) Close() error {
	return app.infra.Close()
}

func (app *App) Healthy(ctx context.Context) error {
	return app.infra.Healthy(ctx)
}

func (app *App) Run(ctx context.Context) error {
	return app.delivery.Run(ctx)
}
