package app

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/logger"
)

type Delivery struct {
	worker service.OutboxWorker
	server *grpcserver.Server
}

func NewDelivery(infra *Infra, log *logger.Logger) *Delivery {
	store := repo.NewEvents(infra.postgres.Pool())
	events := newEventService(store, infra.profiles)
	eventv1.RegisterEventServiceServer(infra.server, grpc.New(events, log.Logger))
	infra.server.RegisterHealth()
	return &Delivery{
		server: infra.server,
		worker: service.OutboxWorker{Store: store, Publisher: infra.producer, Log: log.Logger},
	}
}

func newEventService(store service.Repository, client profilev1.ProfileServiceClient) *service.Service {
	return service.New(store, profileClient{client: client})
}

func (d *Delivery) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.worker.Run(ctx)
	}()
	err := d.server.Run(ctx)
	cancel()
	<-done
	return err
}
