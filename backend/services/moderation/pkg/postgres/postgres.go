package postgres

import (
	"errors"

	shared "github.com/lasagna67/mirea-match/backend/pkg/postgres"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/config"
)

type Postgres = shared.Postgres

func NewPostgres(cfg config.PostgresConfig) (*Postgres, error) {
	dsn := cfg.DSN

	if dsn == "" {
		if cfg.Host == "" {
			return nil, errors.New("postgres host is required")
		}

		dsn = shared.ConnectionURL(
			cfg.Host,
			cfg.Port,
			cfg.User,
			cfg.Password,
			cfg.DB,
			cfg.SSLMode,
		)
	}

	return shared.NewPostgres(
		dsn,
		cfg.MaxOpenConns,
		cfg.ConnMaxLifetime,
		cfg.ConnMaxIdleTime,
	)
}
