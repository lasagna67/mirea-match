package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

func toGRPCError(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")

	case errors.Is(err, domain.ErrReportNotFound):
		return status.Error(codes.NotFound, "report not found")

	case errors.Is(err, domain.ErrInvalidReport):
		return status.Error(codes.InvalidArgument, "invalid report")

	case errors.Is(err, domain.ErrInvalidReason):
		return status.Error(codes.InvalidArgument, "invalid report reason")

	case errors.Is(err, domain.ErrInvalidStatus):
		return status.Error(codes.InvalidArgument, "invalid report status")

	case errors.Is(err, domain.ErrSelfReport):
		return status.Error(codes.InvalidArgument, "cannot report yourself")

	case errors.Is(err, domain.ErrInvalidCursor):
		return status.Error(codes.InvalidArgument, "invalid cursor")

	case errors.Is(err, domain.ErrInvalidLimit):
		return status.Error(codes.InvalidArgument, "invalid limit")

	case errors.Is(err, domain.ErrInvalidStatusTransition):
		return status.Error(
			codes.FailedPrecondition,
			"invalid report status transition",
		)

	case errors.Is(err, domain.ErrReportConflict):
		return status.Error(codes.Aborted, "report status has changed")

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
