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
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string
	KafkaBrokers    []string
	KafkaGroupID    string
	AppName         string
	Environment     string
	GRPC            GRPCConfig
	Logging         LoggingConfig
	Postgres        PostgresConfig
}

func ParseEnvConfig() (*Config, error) {
	const service = "notification"
	values, err := envfile.Load(service)
	if err != nil {
		return nil, err
	}

	transport, err := shared.ReadGRPC(values, "50051")
	if err != nil {
		return nil, err
	}
	postgres, err := shared.ReadPostgres(values, "notification_db")
	if err != nil {
		return nil, err
	}

	var brokers []string
	for broker := range strings.SplitSeq(values.Get("KAFKA_BROKERS", "kafka:19092"), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	groupID := strings.TrimSpace(values.Get("KAFKA_GROUP_ID", "notification-events"))
	if len(brokers) == 0 || groupID == "" {
		return nil, errors.New("NOTIFICATION_KAFKA_BROKERS and NOTIFICATION_KAFKA_GROUP_ID must not be empty")
	}
	return &Config{
		VAPIDPublicKey:  strings.TrimSpace(values.Get("VAPID_PUBLIC_KEY", "")),
		VAPIDPrivateKey: strings.TrimSpace(values.Get("VAPID_PRIVATE_KEY", "")),
		VAPIDSubject:    strings.TrimSpace(values.Get("VAPID_SUBJECT", "")),
		KafkaBrokers:    brokers, KafkaGroupID: groupID,
		AppName:     service,
		Environment: values.Get("ENVIRONMENT", "development"),
		GRPC:        transport,
		Logging:     shared.ReadLogging(values),
		Postgres:    postgres,
	}, nil
}

// Web Push is optional, but incomplete credentials are a configuration error.
func (c Config) PushEnabled() (bool, error) {
	if c.VAPIDPublicKey == "" && c.VAPIDPrivateKey == "" && c.VAPIDSubject == "" {
		return false, nil
	}
	if c.VAPIDPublicKey == "" || c.VAPIDPrivateKey == "" || c.VAPIDSubject == "" {
		return false, errors.New("Web Push requires VAPID public key, private key and subject")
	}
	return true, nil
}
