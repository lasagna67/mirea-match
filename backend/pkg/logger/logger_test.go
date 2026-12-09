package logger

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestErrOnly(t *testing.T) {
	var output bytes.Buffer
	log := &Logger{Logger: slog.New(slog.NewTextHandler(&output, nil))}

	log.ErrOnly(nil)
	if output.Len() != 0 {
		t.Fatal("logged a nil error")
	}

	log.ErrOnly(errors.New("operation failed"))
	if !strings.Contains(output.String(), "level=ERROR") || !strings.Contains(output.String(), "operation failed") {
		t.Fatalf("unexpected log output: %s", output.String())
	}
}

func TestNewLoggerRejectsUnsupportedLevel(t *testing.T) {
	if _, err := NewLogger("test", "info+1", "json", false); err == nil {
		t.Fatal("expected an error for an unsupported log level")
	}
}
