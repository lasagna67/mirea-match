package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/config"
)

func newTestApp(t *testing.T, host, port string) *App {
	t.Helper()

	cfg, err := config.ParseEnvConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.HTTP.Host, cfg.HTTP.Port = host, port

	log, err := logger.NewLogger(cfg.AppName, "info", "json", false)
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(*cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestHealthRoute(t *testing.T) {
	app := newTestApp(t, "127.0.0.1", "0")
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	app.infra.server.Mux().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /health returned %d, want %d", response.Code, http.StatusOK)
	}

	var body struct{ Status string }
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" {
		t.Fatalf("health status %q, want ok", body.Status)
	}
}

func TestRunStopsOnCancellation(t *testing.T) {
	app := newTestApp(t, "127.0.0.1", "0")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("app did not stop after cancellation")
	}
}

func TestRunReturnsBindError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	app := newTestApp(t, host, port)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.Run(ctx); err == nil {
		t.Fatal("expected a bind error for an occupied port")
	}
}
