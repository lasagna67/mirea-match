package config

import (
	"errors"
	"strings"

	shared "github.com/lasagna67/mirea-match/backend/pkg/config"
	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type HTTPConfig = shared.HTTPConfig
type LoggingConfig = shared.LoggingConfig

type Config struct {
	AppName            string
	Environment        string
	HTTP               HTTPConfig
	Logging            LoggingConfig
	EventGRPCAddr      string
	AuthAllowedOrigins []string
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
	eventAddr := strings.TrimSpace(values.Get("EVENT_GRPC_ADDR", "event:50051"))
	if eventAddr == "" {
		return nil, errors.New("API_GATEWAY_EVENT_GRPC_ADDR must not be empty")
	}
	var origins []string
	for _, origin := range strings.Split(values.Get("AUTH_ALLOWED_ORIGINS", ""), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	return &Config{
		AppName:            service,
		Environment:        values.Get("ENVIRONMENT", "development"),
		HTTP:               transport,
		Logging:            shared.ReadLogging(values),
		EventGRPCAddr:      eventAddr,
		AuthAllowedOrigins: origins,
	}, nil
}
