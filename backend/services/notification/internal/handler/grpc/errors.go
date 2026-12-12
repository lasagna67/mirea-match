package grpc

import (
	"context"
	"errors"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	var invalid domain.ValidationError
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, domain.ErrNotificationNotFound):
		return status.Error(codes.NotFound, domain.ErrNotificationNotFound.Error())
	case errors.Is(err, domain.ErrCategoryNotFound):
		return status.Error(codes.NotFound, domain.ErrCategoryNotFound.Error())
	case errors.Is(err, domain.ErrPushSubscriptionNotFound):
		return status.Error(codes.NotFound, domain.ErrPushSubscriptionNotFound.Error())
	case errors.Is(err, domain.ErrPushSubscriptionConflict):
		return status.Error(codes.AlreadyExists, domain.ErrPushSubscriptionConflict.Error())
	case errors.Is(err, domain.ErrForbidden):
		return status.Error(codes.PermissionDenied, domain.ErrForbidden.Error())
	case errors.As(err, &invalid):
		return fieldError(invalid)
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}

func fieldError(invalid domain.ValidationError) error {
	message := invalid.Error()
	base := status.New(codes.InvalidArgument, message)
	withDetails, err := base.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: invalid.Field, Description: message}},
	})
	if err != nil {
		return base.Err()
	}
	return withDetails.Err()
}
