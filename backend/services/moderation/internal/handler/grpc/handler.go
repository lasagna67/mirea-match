package grpc

import (
	moderationv1 "github.com/lasagna67/mirea-match/backend/api/gen/moderation/v1"
	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/service"
)

type Handler struct {
	moderationv1.UnimplementedModerationServiceServer

	service *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{
		service: svc,
	}
}

var _ moderationv1.ModerationServiceServer = (*Handler)(nil)
