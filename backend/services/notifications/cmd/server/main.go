package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/lasagna67/mirea-match/backend/services/notifications/internal/app"
	"github.com/lasagna67/mirea-match/backend/services/notifications/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notifications/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.ParseEnvConfig()
	if err != nil {
		return err
	}

	log, err := logger.NewLogger(*cfg)
	if err != nil {
		return err
	}

	app, err := app.NewApp(*cfg, log)
	if err != nil {
		return fmt.Errorf("create app: %w", err)
	}
	defer func() { err = errors.Join(err, app.Close()) }()

	if err := app.Healthy(ctx); err != nil {
		return fmt.Errorf("check infrastructure: %w", err)
	}

	return app.Run(ctx)
}
