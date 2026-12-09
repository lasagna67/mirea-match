package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

func TestReadConfigBlocksUseServiceValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := "GRPC_HOST=127.0.0.1\nGRPC_PORT=51000\nLOGGING_ENCODING=console\nPOSTGRES_CONN_MAX_IDLE_TIME=30s\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_TEST_ENV_FILE", path)
	t.Setenv("CONFIG_TEST_GRPC_PORT", "51001")

	values, err := envfile.Load("config-test")
	if err != nil {
		t.Fatal(err)
	}
	transport, err := ReadGRPC(values, "50052")
	if err != nil {
		t.Fatal(err)
	}
	if transport.Host != "127.0.0.1" || transport.Port != "51001" {
		t.Fatalf("unexpected gRPC address: %s:%s", transport.Host, transport.Port)
	}
	if logging := ReadLogging(values); logging.Encoding != "console" {
		t.Fatal("logging configuration was not applied")
	}
	db, err := ReadPostgres(values, "test_db")
	if err != nil {
		t.Fatal(err)
	}
	if db.DB != "test_db" || db.ConnMaxIdleTime != 30*time.Second {
		t.Fatal("PostgreSQL defaults or overrides were not applied")
	}
}

func TestReadHTTPValidatesTimeout(t *testing.T) {
	t.Setenv("CONFIG_TEST_ENV_FILE", "")
	t.Setenv("CONFIG_TEST_HTTP_READ_TIMEOUT", "0s")

	values, err := envfile.Load("config-test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = ReadHTTP(values, "8080")
	if err == nil || !strings.Contains(err.Error(), "HTTP_READ_TIMEOUT") {
		t.Fatalf("expected HTTP_READ_TIMEOUT validation error, got %v", err)
	}
}

func TestReadGRPCDoesNotValidatePostgres(t *testing.T) {
	t.Setenv("CONFIG_TEST_ENV_FILE", "")
	t.Setenv("CONFIG_TEST_GRPC_PORT", "50052")
	t.Setenv("CONFIG_TEST_POSTGRES_MAX_OPEN_CONNS", "0")

	values, err := envfile.Load("config-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadGRPC(values, "50051"); err != nil {
		t.Fatalf("gRPC config depends on PostgreSQL settings: %v", err)
	}
	if _, err := ReadPostgres(values, "test_db"); err == nil {
		t.Fatal("expected invalid PostgreSQL pool size to be rejected")
	}
}
