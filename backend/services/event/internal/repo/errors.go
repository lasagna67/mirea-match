package repo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

func storageError(operation string, err error) error {
	if !errors.Is(err, service.ErrStorageUnavailable) && storageUnavailable(err) {
		return fmt.Errorf("%s: %w: %w", operation, service.ErrStorageUnavailable, err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}

// Keep SQL and scan errors distinct from connection failures and temporary server errors.
func storageUnavailable(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "40001", "40P01", "55P03": // serialization failure, deadlock, lock unavailable
			return true
		case "57014", "57P01", "57P02", "57P03": // query canceled, shutdown, startup
			return true
		}
		// Connection exceptions and insufficient resources.
		return strings.HasPrefix(pgErr.Code, "08") || strings.HasPrefix(pgErr.Code, "53")
	}
	var connectErr *pgconn.ConnectError
	var netErr net.Error
	return errors.As(err, &connectErr) || errors.As(err, &netErr) ||
		errors.Is(err, pgconn.ErrConnClosed) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}
