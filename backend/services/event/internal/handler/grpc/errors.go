package grpc

import (
	"context"
	"errors"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Handler) eventError(ctx context.Context, operation string, err error) error {
	var invalid domain.ValidationError
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return status.FromContextError(ctx.Err()).Err()
	case errors.Is(err, service.ErrProfilesUnavailable), errors.Is(err, service.ErrStorageUnavailable):
		s.log.ErrorContext(ctx, operation, "error", err)
		return status.Error(codes.Unavailable, "event service unavailable")
	case errors.Is(err, context.Canceled):
		return status.FromContextError(context.Canceled).Err()
	case errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(context.DeadlineExceeded).Err()
	case errors.Is(err, domain.ErrIdentityRequired):
		return status.Error(codes.Unauthenticated, "verified user ID is required")
	case errors.Is(err, domain.ErrInvalidRequest):
		return status.Error(codes.InvalidArgument, "invalid event request")
	case errors.Is(err, domain.ErrEventNotFound):
		return status.Error(codes.NotFound, "event not found")
	case errors.Is(err, domain.ErrForbidden):
		return status.Error(codes.PermissionDenied, "event operation forbidden")
	case errors.Is(err, domain.ErrMemberRejected):
		return status.Error(codes.FailedPrecondition, domain.ErrMemberRejected.Error())
	case errors.Is(err, domain.ErrIdempotencyConflict):
		return status.Error(codes.AlreadyExists, "idempotency key already used for a different payload")
	case errors.Is(err, domain.ErrTagFilteringUnsupported):
		return fieldError("tagId", domain.ErrTagFilteringUnsupported.Error())
	case errors.Is(err, domain.ErrAuthorNameUnavailable):
		return fieldError("organizer.displayName", domain.ErrAuthorNameUnavailable.Error())
	case errors.As(err, &invalid):
		return fieldError(invalid.Field, invalid.Error())
	default:
		s.log.ErrorContext(ctx, operation, "error", err)
		return status.Error(codes.Internal, "internal server error")
	}
}

func fieldError(field, message string) error {
	st := status.New(codes.InvalidArgument, message)
	withDetails, err := st.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: message}},
	})
	if err == nil {
		return withDetails.Err()
	}
	return st.Err()
}
