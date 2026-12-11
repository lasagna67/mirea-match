package grpc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

func TestToGRPCError(t *testing.T) {
	if err := toGRPCError(nil); err != nil {
		t.Errorf("toGRPCError(nil) = %v", err)
	}
	for _, tc := range []struct {
		err  error
		code codes.Code
	}{
		{domain.ErrReportNotFound, codes.NotFound},
		{domain.ErrInvalidReport, codes.InvalidArgument},
		{domain.ErrInvalidReason, codes.InvalidArgument},
		{domain.ErrInvalidStatus, codes.InvalidArgument},
		{domain.ErrSelfReport, codes.InvalidArgument},
		{domain.ErrInvalidCursor, codes.InvalidArgument},
		{domain.ErrInvalidLimit, codes.InvalidArgument},
		{domain.ErrInvalidStatusTransition, codes.FailedPrecondition},
		{domain.ErrReportConflict, codes.Aborted},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private database detail"), codes.Internal},
	} {
		t.Run(tc.err.Error(), func(t *testing.T) {
			for _, input := range []error{tc.err, fmt.Errorf("private operation: %w", tc.err)} {
				got := status.Convert(toGRPCError(input))
				if got.Code() != tc.code {
					t.Errorf("toGRPCError(%v) = %v, want %v", input, got.Code(), tc.code)
				}
				if strings.Contains(got.Message(), "private") || (tc.code == codes.Internal && got.Message() != "internal server error") {
					t.Errorf("unexpected client message %q", got.Message())
				}
			}
		})
	}
}
