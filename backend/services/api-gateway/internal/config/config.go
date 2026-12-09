package config

import (
	shared "github.com/lasagna67/mirea-match/backend/pkg/config"
	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type HTTPConfig = shared.HTTPConfig
type LoggingConfig = shared.LoggingConfig
type PostgresConfig = shared.PostgresConfig

type Config struct {
	AppName     string
	Environment string
	HTTP        HTTPConfig
	Logging     LoggingConfig
	Postgres    PostgresConfig
}

func ParseEnvConfig() (*Config, error) {
	const service = "api-gateway"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadHTTP(values, "8080")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "api_gateway")
	if err != nil {
		return nil, err
	}

	return &Config{
		AppName:     service,
		Environment: values.Get("ENVIRONMENT", "development"),
		HTTP:        transport,
		Logging:     shared.ReadLogging(values),
		Postgres:    postgres,
	}, nil
}
