package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/config"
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
		if db != nil {
			_ = db.Close()
		}
		return nil, fmt.Errorf("create Profile gRPC client: %w", err)
	}
	authConn, err := grpc.NewClient(cfg.AuthGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, errors.Join(fmt.Errorf("create Auth gRPC client: %w", err), profileConn.Close())
	}

	return &Infra{
		server:      grpcserver.NewServer(cfg.GRPC, log),
		postgres:    db,
		profileConn: profileConn,
		profiles:    profilev1.NewProfileServiceClient(profileConn),
		authConn:    authConn,
		auth:        authv1.NewAuthServiceClient(authConn),
	}, nil
}

func (infra *Infra) Postgres() *postgres.Postgres {
	return infra.postgres
}

func (infra *Infra) Close() error {
	infra.server.Close()
	err := errors.Join(infra.profileConn.Close(), infra.authConn.Close())
	if infra.postgres == nil {
		return err
	}
	return errors.Join(err, infra.postgres.Close())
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
