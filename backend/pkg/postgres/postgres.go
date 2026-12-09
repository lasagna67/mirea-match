package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(dsn string, maxOpenConns int32, connMaxLifetime, connMaxIdleTime time.Duration) (*Postgres, error) {
	if maxOpenConns < 1 {
		return nil, errors.New("PostgreSQL max open connections must be positive")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		// The driver may include the connection string in the parse error.
		return nil, errors.New("invalid PostgreSQL connection configuration")
	}
	cfg.MaxConns = maxOpenConns
	cfg.MaxConnLifetime = connMaxLifetime
	cfg.MaxConnIdleTime = connMaxIdleTime

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Pool() *pgxpool.Pool {
	return p.pool
}

func (p *Postgres) Healthy(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

func (p *Postgres) Close() error {
	p.pool.Close()
	return nil
}
