//go:build integration

package repo_test

import (
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	containerpg "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/lasagna67/mirea-match/backend/pkg/postgres"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/repo"
)

type testDatabase struct {
	*repo.PostgresRepository
	*postgres.Postgres
	migrations *goose.Provider
}

func openTestDatabase(t *testing.T) *testDatabase {
	t.Helper()
	ctx := t.Context()
	container, err := containerpg.Run(ctx, "postgres:17-alpine",
		containerpg.WithDatabase("moderation_test"),
		containerpg.WithUsername("moderation_test"),
		containerpg.WithPassword("test-only-password"),
		containerpg.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start PostgreSQL container: %v", err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get container DSN: %v", err)
	}
	db, err := postgres.NewPostgres(dsn, 4, time.Minute, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	migrations, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS("../../migrations"))
	if err != nil {
		t.Fatal(err)
	}
	return &testDatabase{PostgresRepository: repo.NewPostgresRepository(db), Postgres: db, migrations: migrations}
}

func TestPostgresIntegration(t *testing.T) {
	db := openTestDatabase(t)
	if _, err := db.migrations.Up(t.Context()); err != nil {
		t.Fatalf("migrate PostgreSQL: %v", err)
	}

	for _, tc := range []struct {
		name string
		run  func(*testing.T, *testDatabase)
	}{
		{"TestRepositoryCreateReport", testRepositoryCreateReport},
		{"TestRepositoryGetReport", testRepositoryGetReport},
		{"TestRepositoryConstraints", testRepositoryConstraints},
		{"TestRepositoryUpdateReportStatus", testRepositoryUpdateReportStatus},
		{"TestRepositoryConcurrentUpdate", testRepositoryConcurrentUpdate},
		{"TestRepositoryListReports", testRepositoryListReports},
		{"TestRepositoryPagination", testRepositoryPagination},
		{"GRPCReportLifecycle", testGRPCReportLifecycle},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := db.Pool().Exec(t.Context(), "TRUNCATE reports"); err != nil {
				t.Fatal(err)
			}
			tc.run(t, db)
		})
	}
}
