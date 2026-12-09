package logger

import (
	"fmt"
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func NewLogger(appName, level, encoding string, addSource bool) (*Logger, error) {
	logLevel, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	opts := &slog.HandlerOptions{Level: logLevel, AddSource: addSource}
	var handler slog.Handler
	switch encoding {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	case "console":
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		return nil, fmt.Errorf("unknown logging encoding: %q", encoding)
	}

	log := slog.New(handler).With("app", appName)
	slog.SetDefault(log)
	return &Logger{Logger: log}, nil
}

func (l *Logger) Named(name string) *Logger {
	return &Logger{Logger: l.With("module", name)}
}

// ErrOnly logs a non-nil error without additional fields.
func (l *Logger) ErrOnly(err error) {
	if err != nil {
		l.Error(err.Error())
	}
}

func (l *Logger) Close() error {
	return nil
}

func parseLevel(level string) (slog.Level, error) {
	switch level {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unknown log level: %s", level)
	}
}
