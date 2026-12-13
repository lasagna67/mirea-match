package app

import (
	"context"
	"errors"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/auth"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/notification"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/server"
)

type Delivery struct {
	server *server.Server
}

func NewDelivery(infra *Infra, authAllowedOrigins []string) *Delivery {
	profiles := profile.NewGRPCHandler(infra.profiles)
	chats := chat.NewGRPCHandler(infra.chats, profiles.Profile)
	events := event.NewGRPCHandler(infra.events, chats.OpenEventChat)
	profiles.CheckCatalogEvent = func(ctx context.Context, userID, eventID string) error {
		_, err := events.Backend.GetEvent(ctx, userID, eventID)
		return err
	}
	authHandler := auth.NewGRPCHandler(infra.auth, authAllowedOrigins, func(ctx context.Context, userID string) (string, error) {
		account, err := profiles.Profile.GetOwnProfile(ctx, userID)
		if err != nil {
			return "", err
		}
		if !strings.EqualFold(account.UserID, userID) {
			return "", errors.New("Profile returned data for a different account")
		}
		return account.State, nil
	})
	chats.AllowedOrigins = authAllowedOrigins
	registerRoutes(infra.server.Mux(), routeDependencies{
		auth:          authHandler,
		chats:         chats,
		events:        events,
		matches:       match.NewGRPCHandler(infra.matches),
		profiles:      profiles,
		moderation:    moderation.NewGRPCHandler(infra.moderation),
		notifications: notification.NewGRPCHandler(infra.notifications),
		checkReady:    infra.checkReady,
	})
	return &Delivery{server: infra.server}
}

func (d *Delivery) Start() error {
	return d.server.Start()
}

func (d *Delivery) Stop(ctx context.Context) error {
	return d.server.Stop(ctx)
}
