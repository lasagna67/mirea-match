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
	AppName              string
	Environment          string
	HTTP                 HTTPConfig
	Logging              LoggingConfig
	AuthGRPCAddr         string
	EventGRPCAddr        string
	MatchGRPCAddr        string
	ProfileGRPCAddr      string
	ModerationGRPCAddr   string
	ChatGRPCAddr         string
	NotificationGRPCAddr string
	AuthAllowedOrigins   []string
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
	authAddr := strings.TrimSpace(values.Get("AUTH_GRPC_ADDR", "auth:50051"))
	if authAddr == "" {
		return nil, errors.New("API_GATEWAY_AUTH_GRPC_ADDR must not be empty")
	}
	chatAddr := strings.TrimSpace(values.Get("CHAT_GRPC_ADDR", "chat:50051"))
	if chatAddr == "" {
		return nil, errors.New("API_GATEWAY_CHAT_GRPC_ADDR must not be empty")
	}
	eventAddr := strings.TrimSpace(values.Get("EVENT_GRPC_ADDR", "event:50051"))
	if eventAddr == "" {
		return nil, errors.New("API_GATEWAY_EVENT_GRPC_ADDR must not be empty")
	}
	matchAddr := strings.TrimSpace(values.Get("MATCH_GRPC_ADDR", "match:50051"))
	if matchAddr == "" {
		return nil, errors.New("API_GATEWAY_MATCH_GRPC_ADDR must not be empty")
	}
	profileAddr := strings.TrimSpace(values.Get("PROFILE_GRPC_ADDR", "profile:50051"))
	if profileAddr == "" {
		return nil, errors.New("API_GATEWAY_PROFILE_GRPC_ADDR must not be empty")
	}
	moderationAddr := strings.TrimSpace(values.Get("MODERATION_GRPC_ADDR", "moderation:50051"))
	if moderationAddr == "" {
		return nil, errors.New("API_GATEWAY_MODERATION_GRPC_ADDR must not be empty")
	}
	notificationAddr := strings.TrimSpace(values.Get("NOTIFICATION_GRPC_ADDR", "notification:50051"))
	if notificationAddr == "" {
		return nil, errors.New("API_GATEWAY_NOTIFICATION_GRPC_ADDR must not be empty")
	}
	var origins []string
	for _, origin := range strings.Split(values.Get("AUTH_ALLOWED_ORIGINS", ""), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	return &Config{
		AppName:              service,
		Environment:          values.Get("ENVIRONMENT", "development"),
		HTTP:                 transport,
		Logging:              shared.ReadLogging(values),
		AuthGRPCAddr:         authAddr,
		EventGRPCAddr:        eventAddr,
		MatchGRPCAddr:        matchAddr,
		ChatGRPCAddr:         chatAddr,
		ProfileGRPCAddr:      profileAddr,
		ModerationGRPCAddr:   moderationAddr,
		NotificationGRPCAddr: notificationAddr,
		AuthAllowedOrigins:   origins,
	}, nil
}
