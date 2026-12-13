package app

import (
	"context"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/webpush"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/logger"
)

type App struct {
	infra    *Infra
	delivery *Delivery
}

func NewApp(cfg config.Config, log *logger.Logger) (*App, error) {
	var sender *webpush.Sender
	if cfg.VAPIDPublicKey != "" || cfg.VAPIDPrivateKey != "" || cfg.VAPIDSubject != "" {
		var err error
		sender, err = webpush.New(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
		if err != nil {
			return nil, err
		}
	}
	infra, err := NewInfra(cfg, log.Named("infra"))
	if err != nil {
		return nil, err
	}

	delivery := NewDelivery(infra, log.Named("inbox").Logger, cfg)
	if sender != nil {
		delivery.push = &service.PushWorker{Store: repo.NewNotifications(infra.Postgres().Pool()), Sender: sender, Log: log.Named("push").Logger}
	} else {
		log.Info("Web Push disabled: VAPID settings are empty")
	}
	return &App{
		infra:    infra,
		delivery: delivery,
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
