package repo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

func TestStorageError(t *testing.T) {
	for _, tt := range []struct {
		name        string
		cause       error
		unavailable bool
	}{
		{"closed connection", pgconn.ErrConnClosed, true},
		{"network failure", &net.OpError{Op: "read", Err: io.ErrClosedPipe}, true},
		{"lost connection", io.ErrUnexpectedEOF, true},
		{"connection exception", &pgconn.PgError{Code: "08006"}, true},
		{"too many connections", &pgconn.PgError{Code: "53300"}, true},
		{"server restarting", &pgconn.PgError{Code: "57P03"}, true},
		{"serialization failure", &pgconn.PgError{Code: "40001"}, true},
		{"deadlock", &pgconn.PgError{Code: "40P01"}, true},
		{"canceled", context.Canceled, false},
		{"deadline", context.DeadlineExceeded, false},
		{"bad query", &pgconn.PgError{Code: "42601"}, false},
		{"unexpected unique violation", &pgconn.PgError{Code: "23505"}, false},
		{"scan failure", errors.New("wrong number of columns"), false},
		{"key conflict", domain.ErrIdempotencyConflict, false},
		{"validation", domain.ValidationError{Field: "date"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := storageError("transaction", fmt.Errorf("query: %w", tt.cause))
			if errors.Is(err, service.ErrStorageUnavailable) != tt.unavailable || !errors.Is(err, tt.cause) {
				t.Fatalf("got %v, want unavailable=%v with original cause", err, tt.unavailable)
			}
		})
	}
}
