package app

import (
	"context"
	"errors"
	"fmt"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/grpcclient"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/pkg/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Infra struct {
	server           *server.Server
	eventConn        *grpc.ClientConn
	events           eventv1.EventServiceClient
	profileConn      *grpc.ClientConn
	profiles         profilev1.ProfileServiceClient
	moderationConn   *grpc.ClientConn
	moderation       moderationv1.ModerationServiceClient
	authConn         *grpc.ClientConn
	auth             authv1.AuthServiceClient
	notificationConn *grpc.ClientConn
	notifications    notificationv1.NotificationServiceClient
  chatConn       *grpc.ClientConn
	chats          chatv1.ChatServiceClient
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	// Event listens over plaintext gRPC on the internal Compose network.
	conn, err := grpcclient.New(cfg.EventGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create Event gRPC client: %w", err)
	}
	profileConn, err := grpcclient.New(cfg.ProfileGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Profile gRPC client: %w", err), conn.Close())
	}
	moderationConn, err := grpcclient.New(cfg.ModerationGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Moderation gRPC client: %w", err), profileConn.Close(), conn.Close())
	}
	authConn, err := grpcclient.New(cfg.AuthGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Auth gRPC client: %w", err), moderationConn.Close(), profileConn.Close(), conn.Close())
	}
	chatConn, err := grpcclient.New(cfg.ChatGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Chat gRPC client: %w", err), authConn.Close(), moderationConn.Close(), profileConn.Close(), conn.Close())
	}
	return &Infra{
		server:         server.NewServer(cfg.HTTP, log),
		eventConn:      conn,
		events:         eventv1.NewEventServiceClient(conn),
		profileConn:    profileConn,
		profiles:       profilev1.NewProfileServiceClient(profileConn),
		moderationConn: moderationConn,
		moderation:     moderationv1.NewModerationServiceClient(moderationConn),
		authConn:       authConn,
		auth:           authv1.NewAuthServiceClient(authConn),
		chatConn:       chatConn,
		chats:          chatv1.NewChatServiceClient(chatConn),
	notificationConn, err := grpcclient.New(cfg.NotificationGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Notification gRPC client: %w", err),
			authConn.Close(), moderationConn.Close(), profileConn.Close(), conn.Close())
	}
	return &Infra{
		server:           server.NewServer(cfg.HTTP, log),
		eventConn:        conn,
		events:           eventv1.NewEventServiceClient(conn),
		profileConn:      profileConn,
		profiles:         profilev1.NewProfileServiceClient(profileConn),
		moderationConn:   moderationConn,
		moderation:       moderationv1.NewModerationServiceClient(moderationConn),
		authConn:         authConn,
		auth:             authv1.NewAuthServiceClient(authConn),
		notificationConn: notificationConn,
		notifications:    notificationv1.NewNotificationServiceClient(notificationConn),
	}, nil
}

func (infra *Infra) Close() error {
	return errors.Join(infra.server.Close(), infra.eventConn.Close(), infra.profileConn.Close(), infra.moderationConn.Close(), infra.authConn.Close(), infra.chatConn.Close(), infra.moderationConn.Close())
}

func (infra *Infra) checkEventReady(ctx context.Context) error {
	reply, err := healthpb.NewHealthClient(infra.eventConn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if reply.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return errors.New("Event gRPC server is not serving")
	}
	return nil
}
