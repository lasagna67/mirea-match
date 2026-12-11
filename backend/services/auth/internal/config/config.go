package config

import (
	shared "github.com/lasagna67/mirea-match/backend/pkg/config"
	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type GRPCConfig = shared.GRPCConfig
type LoggingConfig = shared.LoggingConfig
type PostgresConfig = shared.PostgresConfig

type Config struct {
	AppName     string
	Environment string
	GRPC        GRPCConfig
	Logging     LoggingConfig
	Postgres    PostgresConfig
	RedisURL    string
}

func ParseEnvConfig() (*Config, error) {
	const service = "auth"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadGRPC(values, "50051")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "auth_db")
	if err != nil {
		return nil, err
	}

	return &Config{
		AppName:     service,
		Environment: values.Get("ENVIRONMENT", "development"),
		GRPC:        transport,
		Logging:     shared.ReadLogging(values),
		Postgres:    postgres,
		RedisURL:    values.Get("REDIS_URL", "redis://auth-redis:6379/0"),
	}, nil
}
