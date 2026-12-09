package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConnectionURLPreservesConnectionParameters(t *testing.T) {
	dsn := ConnectionURL("::1", "5433", "user@example", "pass:/#?", "app/name", "require")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("could not parse generated DSN")
	}
	got := cfg.ConnConfig
	if got.Host != "::1" || got.Port != 5433 || got.User != "user@example" ||
		got.Password != "pass:/#?" || got.Database != "app/name" || got.TLSConfig == nil {
		t.Fatal("generated DSN did not preserve the connection parameters")
	}
}
