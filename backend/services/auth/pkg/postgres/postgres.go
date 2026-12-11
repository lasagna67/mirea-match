package postgres

import (
	"errors"

	shared "github.com/lasagna67/mirea-match/backend/pkg/postgres"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/config"
)

type Postgres = shared.Postgres

// NewPostgres applies this service's settings to the shared PostgreSQL pool.
func NewPostgres(cfg config.PostgresConfig) (*Postgres, error) {
	dsn := cfg.DSN
	if dsn == "" {
		if cfg.Host == "" {
			return nil, errors.New("set AUTH_POSTGRES_HOST or AUTH_POSTGRES_DSN")
		}
		dsn = shared.ConnectionURL(cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DB, cfg.SSLMode)
	}
	return shared.NewPostgres(dsn, cfg.MaxOpenConns, cfg.ConnMaxLifetime, cfg.ConnMaxIdleTime)
}
