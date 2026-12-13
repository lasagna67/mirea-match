package app

import (
	"context"
	"time"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/kafka"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/match/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/match/pkg/logger"
)

type Delivery struct {
	server   *grpcserver.Server
	swipes   *repo.Swipes
	producer *kafka.Producer
	log      *logger.Logger
}

func NewDelivery(infra *Infra, log *logger.Logger) *Delivery {
	swipes := repo.NewSwipes(infra.postgres.Pool())
	matchv1.RegisterMatchServiceServer(infra.server, handler.New(service.New(infra.auth, infra.profiles, swipes, infra.chats, infra.events)))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server, swipes: swipes, producer: infra.producer, log: log}
}

func (d *Delivery) Run(ctx context.Context) error {
	if d.producer == nil {
		return d.server.Run(ctx)
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.publishMatches(ctx)
	}()
	err := d.server.Run(ctx)
	cancel()
	<-done
	return err
}

func (d *Delivery) publishMatches(ctx context.Context) {
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		published, err := d.swipes.PublishNext(attempt, d.producer.Publish)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			d.log.ErrorContext(ctx, "publish match event", "error", err)
		}
		if published {
			continue
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return
		}
	}
}
