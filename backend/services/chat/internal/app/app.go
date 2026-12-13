package app

import (
	"context"
	"errors"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/hub"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/kafka"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type App struct {
	infra    *Infra
	delivery *Delivery
	consumer kafka.MatchConsumer
}

func NewApp(cfg config.Config, log *logger.Logger) (*App, error) {
	if len(cfg.KafkaBrokers) > 0 && cfg.Postgres.Host == "" && cfg.Postgres.DSN == "" {
		return nil, errors.New("the Kafka match consumer requires PostgreSQL")
	}
	infra, err := NewInfra(cfg, log.Named("infra"))
	if err != nil {
		return nil, err
	}

	var messages *service.Messages
	var dialogs *service.Dialogs
	sessions := hub.New()
	if db := infra.Postgres(); db != nil {
		repository := repo.NewRepository(db.Pool())
		if infra.producer != nil {
			messages = service.NewMessagesWithPublisher(repository, infra.producer, log.Named("messages"))
		} else {
			messages = service.NewMessages(repository)
		}
		profiles := profileClient{client: profilev1.NewProfileServiceClient(infra.profileConn)}
		dialogs = service.NewDialogs(repository, sessions, profiles)
	}
	app := &App{
		infra:    infra,
		delivery: NewDelivery(infra, sessions, messages, dialogs),
	}
	if len(cfg.KafkaBrokers) > 0 {
		app.consumer = kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaGroupID, dialogs)
	}
	return app, nil
}

func (app *App) Close() error {
	return app.infra.Close()
}

func (app *App) Healthy(ctx context.Context) error {
	return app.infra.Healthy(ctx)
}

func (app *App) Run(ctx context.Context) error {
	if app.consumer == nil {
		return app.delivery.Run(ctx)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	group, runCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		defer cancel()
		return app.delivery.Run(runCtx)
	})
	group.Go(func() error {
		err := app.consumer.Run(runCtx)
		if runCtx.Err() != nil && errors.Is(err, runCtx.Err()) {
			return nil
		}
		return err
	})
	return group.Wait()
}
