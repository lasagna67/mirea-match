package grpc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestEventError(t *testing.T) {
	handler := New(nil, slog.New(slog.DiscardHandler))
	for _, tt := range []struct {
		err     error
		code    codes.Code
		message string
		field   string
	}{
		{domain.ErrIdentityRequired, codes.Unauthenticated, "verified user ID is required", ""},
		{domain.ErrInvalidRequest, codes.InvalidArgument, "invalid event request", ""},
		{domain.ErrEventNotFound, codes.NotFound, "event not found", ""},
		{domain.ErrMemberRejected, codes.FailedPrecondition, "event participation was rejected", ""},
		{domain.ErrForbidden, codes.PermissionDenied, "event operation forbidden", ""},
		{domain.ErrIdempotencyConflict, codes.AlreadyExists, "idempotency key already used for a different payload", ""},
		{domain.ErrTagFilteringUnsupported, codes.InvalidArgument, "event tag filtering is unavailable", "tagId"},
		{domain.ErrAuthorNameUnavailable, codes.InvalidArgument, "verified organizer name is unavailable", "organizer.displayName"},
		{domain.ValidationError{Field: "date"}, codes.InvalidArgument, "invalid field date", "date"},
		{context.Canceled, codes.Canceled, "context canceled", ""},
		{context.DeadlineExceeded, codes.DeadlineExceeded, "context deadline exceeded", ""},
		{service.ErrProfilesUnavailable, codes.Unavailable, "event service unavailable", ""},
		{service.ErrInvalidProfileResponse, codes.Unavailable, "event service unavailable", ""},
		{fmt.Errorf("%w: %w", service.ErrProfilesUnavailable, context.DeadlineExceeded), codes.Unavailable, "event service unavailable", ""},
		{service.ErrStorageUnavailable, codes.Unavailable, "event service unavailable", ""},
		{errors.New("private SQL error"), codes.Internal, "internal server error", ""},
	} {
		t.Run(tt.err.Error(), func(t *testing.T) {
			for _, err := range []error{tt.err, fmt.Errorf("private operation: %w", tt.err)} {
				got := status.Convert(handler.eventError(t.Context(), "test", err))
				if got.Code() != tt.code || got.Message() != tt.message {
					t.Fatalf("got %v, want %v %q", got, tt.code, tt.message)
				}
				details := got.Details()
				if tt.field == "" {
					if len(details) != 0 {
						t.Fatalf("unexpected details: %v", details)
					}
					continue
				}
				if len(details) != 1 {
					t.Fatalf("expected one BadRequest, got %v", details)
				}
				bad, ok := details[0].(*errdetails.BadRequest)
				if !ok || len(bad.FieldViolations) != 1 || bad.FieldViolations[0].Field != tt.field ||
					bad.FieldViolations[0].Description != tt.message {
					t.Fatalf("unexpected field violation: %v", details)
				}
			}
		})
	}
}

func TestRequestContextTakesPriorityOverDependencyFailure(t *testing.T) {
	handler := New(nil, slog.New(slog.DiscardHandler))
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer stop()
	for _, ctx := range []context.Context{canceled, expired} {
		err := handler.eventError(ctx, "test", service.ErrStorageUnavailable)
		if status.Code(err) != status.FromContextError(ctx.Err()).Code() {
			t.Fatalf("got %v for %v", err, ctx.Err())
		}
	}
}
