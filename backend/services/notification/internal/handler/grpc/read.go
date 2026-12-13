package grpc

import (
	"context"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) MarkNotificationRead(ctx context.Context, req *notificationv1.MarkNotificationReadRequest) (*notificationv1.MarkNotificationReadResponse, error) {
	userID, notificationID := req.GetUserId(), req.GetNotificationId()
	if !domain.ValidID(userID) {
		return nil, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	if !domain.ValidID(notificationID) {
		return nil, fieldError(domain.ValidationError{Field: "notificationId"})
	}
	if err := h.notifications.MarkNotificationRead(ctx, userID, notificationID); err != nil {
		return nil, toGRPCError(err)
	}
	return &notificationv1.MarkNotificationReadResponse{}, nil
}

func (h *Handler) MarkAllNotificationsRead(ctx context.Context, req *notificationv1.MarkAllNotificationsReadRequest) (*notificationv1.MarkAllNotificationsReadResponse, error) {
	if !domain.ValidID(req.GetUserId()) {
		return nil, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	if err := h.notifications.MarkAllNotificationsRead(ctx, req.GetUserId()); err != nil {
		return nil, toGRPCError(err)
	}
	return &notificationv1.MarkAllNotificationsReadResponse{}, nil
}
