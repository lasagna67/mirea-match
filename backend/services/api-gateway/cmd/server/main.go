package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/app"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/logger"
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

	gateway, err := app.NewApp(*cfg, log)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, gateway.Close()) }()

	return gateway.Run(ctx)
}
