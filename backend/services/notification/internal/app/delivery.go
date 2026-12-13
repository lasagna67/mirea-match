package app

import (
	"context"
	"log/slog"
	"sync"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/kafka"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/grpcserver"
)

type Delivery struct {
	push     *service.PushWorker
	consumer *kafka.Consumer
	worker   *service.InboxWorker
	log      *slog.Logger
	server   *grpcserver.Server
}

func NewDelivery(infra *Infra, log *slog.Logger, cfg config.Config) *Delivery {
	notifications := service.New(repo.NewNotifications(infra.Postgres().Pool()))
	notificationv1.RegisterNotificationServiceServer(infra.server, grpc.New(notifications))
	infra.server.RegisterHealth()
	handlers := map[string]service.InboxHandler{
		"event.created":       notifications.EventCreated,
		domain.MatchConfirmed: service.MatchNotification,
	}
	delivery := &Delivery{server: infra.server, worker: service.NewInboxWorker(notifications, handlers), log: log}
	if len(cfg.KafkaBrokers) > 0 {
		delivery.consumer = &kafka.Consumer{Brokers: cfg.KafkaBrokers, GroupID: cfg.KafkaGroupID, Inbox: notifications, Log: log}
	}
	return delivery
}

func (d *Delivery) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	var tasks sync.WaitGroup
	tasks.Go(func() { d.worker.Run(ctx, d.log) })
	if d.push != nil {
		tasks.Go(func() { d.push.Run(ctx) })
	}
	if d.consumer != nil {
		tasks.Go(func() { d.consumer.Run(ctx) })
	}
	err := d.server.Run(ctx)
	cancel()
	tasks.Wait()
	return err
}
