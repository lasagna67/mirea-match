package config

import (
	"fmt"
	"strconv"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type PostgresConfig struct {
	DSN             string
	Host            string
	Port            string
	User            string
	Password        string
	DB              string
	SSLMode         string
	MaxOpenConns    int32
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func ReadPostgres(values envfile.Values, defaultDB string) (PostgresConfig, error) {
	maxOpenConns, err := strconv.ParseInt(values.Get("POSTGRES_MAX_OPEN_CONNS", "25"), 10, 32)
	if err != nil || maxOpenConns < 1 {
		return PostgresConfig{}, fmt.Errorf("POSTGRES_MAX_OPEN_CONNS must be a positive 32-bit integer")
	}

	db := PostgresConfig{
		DSN:          values.Get("POSTGRES_DSN", ""),
		Host:         values.Get("POSTGRES_HOST", ""),
		Port:         values.Get("POSTGRES_PORT", "5432"),
		User:         values.Get("POSTGRES_USER", ""),
		Password:     values.Get("POSTGRES_PASSWORD", ""),
		DB:           values.Get("POSTGRES_DB", defaultDB),
		SSLMode:      values.Get("POSTGRES_SSL_MODE", "prefer"),
		MaxOpenConns: int32(maxOpenConns),
	}
	if err := readDurations(values,
		durationSetting{"POSTGRES_CONN_MAX_LIFETIME", "5m", &db.ConnMaxLifetime},
		durationSetting{"POSTGRES_CONN_MAX_IDLE_TIME", "5m", &db.ConnMaxIdleTime},
	); err != nil {
		return PostgresConfig{}, err
	}

	return db, nil
}
