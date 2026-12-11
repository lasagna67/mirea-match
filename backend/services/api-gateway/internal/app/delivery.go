package app

import (
	"context"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/server"
)

type Delivery struct {
	server *server.Server
}

func NewDelivery(infra *Infra) *Delivery {
	registerRoutes(infra.server.Mux(), routeDependencies{
		auth:       infra.auth,
		events:     event.NewGRPCHandler(infra.events, nil),
		profiles:   profile.NewGRPCHandler(infra.profiles),
		moderation: moderation.NewGRPCHandler(infra.moderation),
		checkReady: infra.checkEventReady,
	})
	return &Delivery{server: infra.server}
}

func (d *Delivery) Start() error {
	return d.server.Start()
}

func (d *Delivery) Stop(ctx context.Context) error {
	return d.server.Stop(ctx)
}
