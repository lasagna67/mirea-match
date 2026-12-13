package handler

import (
	"context"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ApplySwipe(ctx context.Context, req *matchv1.ApplySwipeRequest) (*matchv1.ApplySwipeResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	matched, err := h.service.ApplySwipe(ctx, req.GetViewerId(), req.GetTargetUserId(), req.GetDecision())
	if err != nil {
		return nil, rpcError(err)
	}
	return &matchv1.ApplySwipeResponse{Match: matched}, nil
}

func (h *Handler) ListIncomingLikes(ctx context.Context, req *matchv1.ListIncomingLikesRequest) (*matchv1.ListIncomingLikesResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	items, next, err := h.service.ListIncomingLikes(ctx, req.GetViewerId(), req.GetCursor(), req.GetLimit())
	if err != nil {
		return nil, rpcError(err)
	}
	return &matchv1.ListIncomingLikesResponse{Items: items, NextCursor: next}, nil
}
