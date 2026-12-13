package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/kafka"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/event/pkg/postgres"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Infra struct {
	producer    *kafka.Producer
	server      *grpcserver.Server
	postgres    *postgres.Postgres
	profileConn *grpc.ClientConn
	profiles    profilev1.ProfileServiceClient
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}
	profileConn, err := grpc.NewClient(cfg.ProfileGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Profile gRPC client: %w", err), db.Close())
	}

	producer, err := kafka.NewProducer(cfg.KafkaBrokers)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create Kafka producer: %w", err), profileConn.Close(), db.Close())
	}
	return &Infra{
		producer:    producer,
		server:      grpcserver.NewServer(cfg.GRPC, log),
		postgres:    db,
		profileConn: profileConn,
		profiles:    profilev1.NewProfileServiceClient(profileConn),
	}, nil
}

func (infra *Infra) Close() error {
	infra.server.Close()
	infra.producer.Close()
	return errors.Join(infra.postgres.Close(), infra.profileConn.Close())
}

func (infra *Infra) Healthy(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := infra.postgres.Healthy(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return nil
}
