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
	AuthGRPCAddr    string
	ChatGRPCAddr    string
	EventGRPCAddr   string
	KafkaBrokers    []string
}

func ParseEnvConfig() (*Config, error) {
	const service = "match"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadGRPC(values, "50051")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "match_db")
	if err != nil {
		return nil, err
	}
	profileAddr := strings.TrimSpace(values.Get("PROFILE_GRPC_ADDR", "profile:50051"))
	if profileAddr == "" {
		return nil, errors.New("MATCH_PROFILE_GRPC_ADDR must not be empty")
	}
	authAddr := strings.TrimSpace(values.Get("AUTH_GRPC_ADDR", "auth:50051"))
	if authAddr == "" {
		return nil, errors.New("MATCH_AUTH_GRPC_ADDR must not be empty")
	}
	chatAddr := strings.TrimSpace(values.Get("CHAT_GRPC_ADDR", "chat:50051"))
	if chatAddr == "" {
		return nil, errors.New("MATCH_CHAT_GRPC_ADDR must not be empty")
	}
	eventAddr := strings.TrimSpace(values.Get("EVENT_GRPC_ADDR", "event:50051"))
	if eventAddr == "" {
		return nil, errors.New("MATCH_EVENT_GRPC_ADDR must not be empty")
	}
	var brokers []string
	for broker := range strings.SplitSeq(values.Get("KAFKA_BROKERS", "kafka:19092"), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}

	return &Config{
		AppName:         service,
		Environment:     values.Get("ENVIRONMENT", "development"),
		GRPC:            transport,
		Logging:         shared.ReadLogging(values),
		Postgres:        postgres,
		ProfileGRPCAddr: profileAddr,
		AuthGRPCAddr:    authAddr,
		ChatGRPCAddr:    chatAddr,
		EventGRPCAddr:   eventAddr,
		KafkaBrokers:    brokers,
	}, nil
}
