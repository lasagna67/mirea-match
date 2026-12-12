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
	AppName      string
	Environment  string
	GRPC         GRPCConfig
	Logging      LoggingConfig
	Postgres     PostgresConfig
	KafkaBrokers []string
	KafkaGroupID string
}

func ParseEnvConfig() (*Config, error) {
	const service = "chat"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadGRPC(values, "50051")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "chat_db")
	if err != nil {
		return nil, err
	}
	var brokers []string
	for broker := range strings.SplitSeq(values.Get("KAFKA_BROKERS", ""), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	groupID := strings.TrimSpace(values.Get("KAFKA_GROUP_ID", "chat-matches"))
	if len(brokers) > 0 && groupID == "" {
		return nil, errors.New("CHAT_KAFKA_GROUP_ID must be set when Kafka is enabled")
	}

	return &Config{
		AppName:      service,
		Environment:  values.Get("ENVIRONMENT", "development"),
		GRPC:         transport,
		Logging:      shared.ReadLogging(values),
		Postgres:     postgres,
		KafkaBrokers: brokers,
		KafkaGroupID: groupID,
	}, nil
}
