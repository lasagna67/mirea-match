package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/kafka"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/grpcserver"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/postgres"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Infra struct {
	server      *grpcserver.Server
	postgres    *postgres.Postgres
	producer    *kafka.Producer
	profileConn *grpc.ClientConn
}

func NewInfra(cfg config.Config, log *logger.Logger) (*Infra, error) {
	db, err := postgres.NewPostgres(cfg.Postgres)
	if err != nil {
		return nil, err
	}

	infra := &Infra{
		server:   grpcserver.NewServer(cfg.GRPC, log),
		postgres: db,
	}
	if db != nil {
		infra.profileConn, err = grpc.NewClient(cfg.ProfileGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return nil, errors.Join(fmt.Errorf("create Profile gRPC client: %w", err), db.Close())
		}
	}
	if len(cfg.KafkaBrokers) > 0 {
		infra.producer = kafka.NewProducer(cfg.KafkaBrokers)
	}
	return infra, nil
}

func (infra *Infra) Postgres() *postgres.Postgres {
	return infra.postgres
}

func (infra *Infra) Close() error {
	infra.server.Close()
	if infra.producer != nil {
		infra.producer.Close()
	}
	if infra.postgres == nil {
		return nil
	}
	return errors.Join(infra.postgres.Close(), infra.profileConn.Close())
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
