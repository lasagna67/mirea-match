package app

import (
	"context"
	"time"
	_ "time/tzdata"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/logger"
)

type Delivery struct {
	server *grpcserver.Server
	events *repo.Events
	log    *logger.Logger
}

func NewDelivery(infra *Infra, log *logger.Logger) *Delivery {
	store := repo.NewEvents(infra.postgres.Pool())
	events := newEventService(store, infra.profiles)
	eventv1.RegisterEventServiceServer(infra.server, grpc.New(events, log.Logger))
	infra.server.RegisterHealth()
	return &Delivery{server: infra.server, events: store, log: log}
}

func newEventService(store service.Repository, client profilev1.ProfileServiceClient) *service.Service {
	return service.New(store, profileClient{client: client})
}

func (d *Delivery) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.deleteExpired(ctx)
	}()
	err := d.server.Run(ctx)
	cancel()
	<-done
	return err
}

func (d *Delivery) deleteExpired(ctx context.Context) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		d.log.ErrorContext(ctx, "load event cleanup timezone", "error", err)
		return
	}
	for ctx.Err() == nil {
		startedAt := time.Now()
		queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := d.events.DeleteExpiredEvents(queryCtx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		wait := time.Until(nextMidnight(startedAt, moscow))
		if err != nil {
			d.log.ErrorContext(ctx, "delete expired events", "error", err)
			wait = min(wait, 15*time.Minute)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func nextMidnight(now time.Time, location *time.Location) time.Time {
	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, location)
}
