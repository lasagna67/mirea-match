package app

import (
	"context"
	"sync"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/kafka"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/logger"
)

type Delivery struct {
	push     *service.PushWorker
	consumer *kafka.Consumer
	worker   *service.InboxWorker
	server   *grpcserver.Server
}

func NewDelivery(infra *Infra, log *logger.Logger, cfg config.Config) *Delivery {
	store := repo.NewNotifications(infra.Postgres().Pool(), infra.sender != nil)
	notifications := service.New(store)
	notificationv1.RegisterNotificationServiceServer(infra.server, grpc.New(notifications))
	infra.server.RegisterHealth()
	handlers := map[string]service.InboxHandler{
		domain.EventCreated:   notifications.EventCreated,
		domain.MatchConfirmed: notifications.MatchConfirmed,
	}
	delivery := &Delivery{
		server: infra.server,
		worker: service.NewInboxWorker(store, handlers, log.Named("inbox").Logger),
	}
	if infra.sender != nil {
		delivery.push = service.NewPushWorker(store, infra.sender, log.Named("push").Logger)
	}
	if len(cfg.KafkaBrokers) > 0 {
		delivery.consumer = &kafka.Consumer{Brokers: cfg.KafkaBrokers, GroupID: cfg.KafkaGroupID, Inbox: notifications, Log: log.Named("kafka").Logger}
	}
	return delivery
}

func (d *Delivery) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	var tasks sync.WaitGroup
	tasks.Go(func() { d.worker.Run(ctx) })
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
