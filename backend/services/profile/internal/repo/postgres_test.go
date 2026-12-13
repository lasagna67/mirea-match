package repo

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/postgres"
)

func newProfileTestDB(t *testing.T) *postgres.Postgres {
	t.Helper()
	dsn := os.Getenv("PROFILE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set PROFILE_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	baseURL, err := url.Parse(dsn)
	if err != nil || baseURL.Host == "" {
		t.Fatal("expected a PostgreSQL URL")
	}
	admin, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal("cannot create PostgreSQL pool")
	}
	t.Cleanup(admin.Close)

	schema := "profile_test_" + strings.ToLower(rand.Text())
	schemaIdentifier := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(t.Context(), "CREATE SCHEMA "+schemaIdentifier); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schemaIdentifier+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	params := baseURL.Query()
	params.Set("search_path", schema)
	baseURL.RawQuery = params.Encode()
	db, err := postgres.NewPostgres(config.PostgresConfig{DSN: baseURL.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func applyProfileTestMigration(t *testing.T, db *postgres.Postgres, filename string) {
	t.Helper()
	data, err := os.ReadFile("../../migrations/" + filename)
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(data), "-- +goose Down")
	if _, err := db.Pool().Exec(t.Context(), up, pgx.QueryExecModeSimpleProtocol); err != nil {
		t.Fatalf("apply %s: %v", filename, err)
	}
}
