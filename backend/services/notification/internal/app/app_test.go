package app

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/logger"
)

func TestPushWiring(t *testing.T) {
	cfg := config.Config{
		AppName:  "notification-test",
		Logging:  config.LoggingConfig{Level: "info", Encoding: "json"},
		Postgres: config.PostgresConfig{DSN: "postgres://localhost/notification_test", MaxOpenConns: 1},
	}
	log, err := logger.NewLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := NewApp(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	defer disabled.Close()
	if disabled.infra.sender != nil || disabled.delivery.push != nil {
		t.Fatal("empty configuration enabled Web Push")
	}

	cfg.VAPIDSubject = "mailto:test@example.org"
	if partial, err := NewApp(cfg, log); err == nil {
		partial.Close()
		t.Fatal("accepted incomplete VAPID settings")
	}
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cfg.VAPIDPublicKey = base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	cfg.VAPIDPrivateKey = base64.RawURLEncoding.EncodeToString(key.Bytes())
	enabled, err := NewApp(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	defer enabled.Close()
	if enabled.infra.sender == nil || enabled.delivery.push == nil {
		t.Fatal("push worker missing infrastructure dependencies")
	}
}
