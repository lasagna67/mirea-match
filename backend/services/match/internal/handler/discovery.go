package handler

import (
	"context"
	"errors"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	matchv1.UnimplementedMatchServiceServer
	service *service.Match
}

func New(s *service.Match) *Handler {
	return &Handler{service: s}
}

func (h *Handler) ListDiscoveryCandidates(ctx context.Context, req *matchv1.ListDiscoveryCandidatesRequest) (*matchv1.ListDiscoveryCandidatesResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	items, next, err := h.service.ListDiscovery(ctx, req.GetViewerId(), req.GetMode(), req.GetEventId(), req.GetCursor(), req.GetLimit())
	if err != nil {
		return nil, rpcError(err)
	}
	return &matchv1.ListDiscoveryCandidatesResponse{Items: items, NextCursor: next}, nil
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidDiscoveryMode), errors.Is(err, service.ErrInvalidPage), errors.Is(err, service.ErrInvalidUserID):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrCompleteProfileRequired):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, service.ErrEventDiscoveryUnavailable):
		return status.Error(codes.Unavailable, err.Error())
	case errors.Is(err, service.ErrCandidateNotFound), errors.Is(err, repo.ErrMatchNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, service.ErrSwipeConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, service.ErrSelfSwipe):
		return invalidField("targetUserId", err)
	case errors.Is(err, service.ErrInvalidSwipeDecision):
		return invalidField("decision", err)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	}
	if upstream, ok := status.FromError(err); ok {
		return upstream.Err()
	}
	return status.Error(codes.Internal, "match operation failed")
}

func invalidField(field string, err error) error {
	badRequest := status.New(codes.InvalidArgument, err.Error())
	detailed, detailErr := badRequest.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: err.Error()}},
	})
	if detailErr != nil {
		return badRequest.Err()
	}
	return detailed.Err()
}
