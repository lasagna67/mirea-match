package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/kafka"
	"github.com/lasagna67/mirea-match/backend/services/match/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/match/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/match/pkg/postgres"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Infra struct {
	server      *grpcserver.Server
	postgres    *postgres.Postgres
	profileConn *grpc.ClientConn
	profiles    profilev1.ProfileServiceClient
	authConn    *grpc.ClientConn
	auth        authv1.AuthServiceClient
	chatConn    *grpc.ClientConn
	chats       chatv1.ChatServiceClient
	eventConn   *grpc.ClientConn
	events      eventv1.EventServiceClient
	producer    *kafka.Producer
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}
	if db == nil {
		return nil, errors.New("set MATCH_POSTGRES_HOST or MATCH_POSTGRES_DSN")
	}
	profileConn, err := grpc.NewClient(cfg.ProfileGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Profile gRPC client: %w", err), db.Close())
	}
	authConn, err := grpc.NewClient(cfg.AuthGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Auth gRPC client: %w", err), profileConn.Close(), db.Close())
	}
	chatConn, err := grpc.NewClient(cfg.ChatGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Chat gRPC client: %w", err), authConn.Close(), profileConn.Close(), db.Close())
	}
	eventConn, err := grpc.NewClient(cfg.EventGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Event gRPC client: %w", err), chatConn.Close(), authConn.Close(), profileConn.Close(), db.Close())
	}
	var producer *kafka.Producer
	if len(cfg.KafkaBrokers) > 0 {
		producer, err = kafka.NewProducer(cfg.KafkaBrokers)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("create Match Kafka producer: %w", err), eventConn.Close(), chatConn.Close(), authConn.Close(), profileConn.Close(), db.Close())
		}
	}

	return &Infra{
		server:      grpcserver.NewServer(cfg.GRPC, log),
		postgres:    db,
		profileConn: profileConn,
		profiles:    profilev1.NewProfileServiceClient(profileConn),
		authConn:    authConn,
		auth:        authv1.NewAuthServiceClient(authConn),
		chatConn:    chatConn,
		chats:       chatv1.NewChatServiceClient(chatConn),
		eventConn:   eventConn,
		events:      eventv1.NewEventServiceClient(eventConn),
		producer:    producer,
	}, nil
}

func (infra *Infra) Postgres() *postgres.Postgres {
	return infra.postgres
}

func (infra *Infra) Close() error {
	infra.server.Close()
	if infra.producer != nil {
		infra.producer.Close()
	}
	return errors.Join(infra.profileConn.Close(), infra.authConn.Close(), infra.chatConn.Close(), infra.eventConn.Close(), infra.postgres.Close())
}

func (infra *Infra) Healthy(ctx context.Context) error {
	if infra.postgres == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := infra.postgres.Healthy(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return nil
}
