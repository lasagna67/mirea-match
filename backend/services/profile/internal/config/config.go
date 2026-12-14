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
type MinIOConfig = shared.MinIOConfig

type Config struct {
	MatchGRPCAddr string
	AppName       string
	Environment   string
	GRPC          GRPCConfig
	Logging       LoggingConfig
	Postgres      PostgresConfig
	MinIO         MinIOConfig
}

func ParseEnvConfig() (*Config, error) {
	const service = "profile"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadGRPC(values, "50051")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "profile_db")
	if err != nil {
		return nil, err
	}
	minio, err := shared.ReadMinIO(values)
	if err != nil {
		return nil, err
	}

	matchAddr := strings.TrimSpace(values.Get("MATCH_GRPC_ADDR", "match:50051"))
	if matchAddr == "" {
		return nil, errors.New("PROFILE_MATCH_GRPC_ADDR must not be empty")
	}
	return &Config{
		MatchGRPCAddr: matchAddr,
		AppName:       service,
		Environment:   values.Get("ENVIRONMENT", "development"),
		GRPC:          transport,
		Logging:       shared.ReadLogging(values),
		Postgres:      postgres,
		MinIO:         minio,
	}, nil
}
