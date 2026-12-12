package grpc

import (
	"context"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
)

func (h *Handler) ListNotifications(ctx context.Context, req *notificationv1.ListNotificationsRequest) (*notificationv1.ListNotificationsResponse, error) {
	input, err := toListRequest(req)
	if err != nil {
		return nil, err
	}
	page, err := h.notifications.ListNotifications(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toNotificationList(page), nil
}
