package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/logger"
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
		delivery: NewDelivery(infra),
	}, nil
}

func (app *App) Close() error {
	return app.infra.Close()
}

func (app *App) Healthy(ctx context.Context) error {
	return app.infra.Healthy(ctx)
}

// Run serves HTTP until the server fails or the context is cancelled.
func (app *App) Run(ctx context.Context) error {
	done := make(chan error, 1)
	go func() {
		err := app.delivery.Start()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		err := app.delivery.Stop(shutdownCtx)
		if err != nil {
			err = errors.Join(err, app.infra.server.Close())
		}
		return errors.Join(err, <-done)
	}
}
