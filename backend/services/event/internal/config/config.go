package config

import (
	"errors"
	"strings"

	shared "github.com/lasagna67/mirea-match/backend/pkg/config"
	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type GRPCConfig = shared.GRPCConfig
type LoggingConfig = shared.LoggingConfig
type PostgresConfig = shared.PostgresConfig

type Config struct {
	AppName         string
	Environment     string
	GRPC            GRPCConfig
	Logging         LoggingConfig
	Postgres        PostgresConfig
	ProfileGRPCAddr string
}

func ParseEnvConfig() (*Config, error) {
	const service = "event"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadGRPC(values, "50051")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "event_db")
	if err != nil {
		return nil, err
	}
	profileAddr := strings.TrimSpace(values.Get("PROFILE_GRPC_ADDR", "profile:50051"))
	if profileAddr == "" {
		return nil, errors.New("EVENT_PROFILE_GRPC_ADDR must not be empty")
	}

	return &Config{
		AppName:         service,
		Environment:     values.Get("ENVIRONMENT", "development"),
		GRPC:            transport,
		Logging:         shared.ReadLogging(values),
		Postgres:        postgres,
		ProfileGRPCAddr: profileAddr,
	}, nil
}
