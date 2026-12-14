package handler

import (
	"context"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListConfirmedMatches(ctx context.Context, req *matchv1.ListConfirmedMatchesRequest) (*matchv1.ListConfirmedMatchesResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	items, next, err := h.service.ListConfirmedMatches(ctx, req.GetViewerId(), req.GetCursor(), req.GetLimit())
	if err != nil {
		return nil, rpcError(err)
	}
	return &matchv1.ListConfirmedMatchesResponse{Items: items, NextCursor: next}, nil
}

func (h *Handler) GetMatch(ctx context.Context, req *matchv1.GetMatchRequest) (*matchv1.GetMatchResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	item, err := h.service.GetMatch(ctx, req.GetViewerId(), req.GetMatchId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &matchv1.GetMatchResponse{Match: item}, nil
}

func (h *Handler) HasActiveMatch(ctx context.Context, req *matchv1.HasActiveMatchRequest) (*matchv1.HasActiveMatchResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	matched, err := h.service.HasActiveMatch(ctx, req.GetViewerId(), req.GetProfileUserId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &matchv1.HasActiveMatchResponse{Matched: matched}, nil
}
