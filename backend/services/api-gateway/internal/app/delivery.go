package app

import (
	"context"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/server"
)

type Delivery struct {
	server *server.Server
}

func NewDelivery(infra *Infra) *Delivery {
	infra.server.Mux().HandleFunc("GET /health", handler.Health)
	return &Delivery{server: infra.server}
}

func (d *Delivery) Start() error {
	return d.server.Start()
}

func (d *Delivery) Stop(ctx context.Context) error {
	return d.server.Stop(ctx)
}
