package postgres

import (
	"strings"
	"testing"
	"time"
)

func TestNewPostgresUsesPoolParameters(t *testing.T) {
	db, err := NewPostgres("postgres://localhost:5432/users?sslmode=disable", 12, 3*time.Minute, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cfg := db.Pool().Config()
	if cfg.MaxConns != 12 || cfg.MaxConnLifetime != 3*time.Minute || cfg.MaxConnIdleTime != time.Minute {
		t.Fatalf("unexpected pool settings: max conns %d, lifetime %s, idle time %s",
			cfg.MaxConns, cfg.MaxConnLifetime, cfg.MaxConnIdleTime)
	}
}

func TestNewPostgresDoesNotExposePasswordInParseError(t *testing.T) {
	const password = "test-dsn-secret"
	_, err := NewPostgres("postgres://users:"+password+"@localhost:invalid/users", 12, 3*time.Minute, time.Minute)
	if err == nil {
		t.Fatal("expected invalid DSN error")
	}
	if strings.Contains(err.Error(), password) {
		t.Fatal("DSN parse error exposes the password")
	}
}
