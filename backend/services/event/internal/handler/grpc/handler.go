package grpc

import (
	"log/slog"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

type Handler struct {
	eventv1.UnimplementedEventServiceServer
	events *service.Service
	log    *slog.Logger
}

func New(events *service.Service, log *slog.Logger) *Handler {
	return &Handler{events: events, log: log}
}

var _ eventv1.EventServiceServer = (*Handler)(nil)
