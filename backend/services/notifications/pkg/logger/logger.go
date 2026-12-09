package logger

import (
	shared "github.com/lasagna67/mirea-match/backend/pkg/logger"
	"github.com/lasagna67/mirea-match/backend/services/notifications/internal/config"
)

type Logger = shared.Logger

func NewLogger(cfg config.Config) (*Logger, error) {
	return shared.NewLogger(cfg.AppName, cfg.Logging.Level, cfg.Logging.Encoding, cfg.Environment != "production")
}
