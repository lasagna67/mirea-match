package handler

import (
	"context"
	"errors"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Discovery struct {
	matchv1.UnimplementedMatchServiceServer
	service *service.Discovery
}

func NewDiscovery(s *service.Discovery) *Discovery {
	return &Discovery{service: s}
}

func (h *Discovery) ListDiscoveryCandidates(ctx context.Context, req *matchv1.ListDiscoveryCandidatesRequest) (*matchv1.ListDiscoveryCandidatesResponse, error) {
	if req.GetViewerId() == "" {
		return nil, status.Error(codes.Unauthenticated, "viewer ID is required")
	}
	items, next, err := h.service.List(ctx, req.GetViewerId(), req.GetMode(), req.GetEventId(), req.GetCursor(), req.GetLimit())
	switch {
	case errors.Is(err, service.ErrInvalidDiscoveryMode), errors.Is(err, service.ErrInvalidDiscoveryPage):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrDiscoveryForbidden):
		return nil, status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, service.ErrEventDiscoveryUnavailable):
		return nil, status.Error(codes.Unavailable, err.Error())
	case err != nil:
		return nil, err
	}
	return &matchv1.ListDiscoveryCandidatesResponse{Items: items, NextCursor: next}, nil
}
