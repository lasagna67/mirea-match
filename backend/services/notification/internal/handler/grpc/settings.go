package grpc

import (
	"context"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) ListNotificationSettings(ctx context.Context, req *notificationv1.ListNotificationSettingsRequest) (*notificationv1.ListNotificationSettingsResponse, error) {
	userID := req.GetUserId()
	if !domain.ValidID(userID) {
		return nil, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	settings, err := h.notifications.ListNotificationSettings(ctx, userID)
	if err != nil {
		return nil, toGRPCError(err)
	}
	response := &notificationv1.ListNotificationSettingsResponse{
		Items: make([]*notificationv1.NotificationSetting, 0, len(settings)),
	}
	for _, setting := range settings {
		response.Items = append(response.Items, toNotificationSetting(setting))
	}
	return response, nil
}

func (h *Handler) SetNotificationEnabled(ctx context.Context, req *notificationv1.SetNotificationEnabledRequest) (*notificationv1.SetNotificationEnabledResponse, error) {
	userID := req.GetUserId()
	if !domain.ValidID(userID) {
		return nil, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	if req.Enabled == nil {
		return nil, fieldError(domain.ValidationError{Field: "enabled"})
	}
	setting, err := h.notifications.SetNotificationEnabled(ctx, domain.CategorySetting{
		UserID: userID, CategoryCode: req.GetCategoryCode(), Enabled: req.GetEnabled(),
	})
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &notificationv1.SetNotificationEnabledResponse{Setting: toNotificationSetting(setting)}, nil
}

func toNotificationSetting(setting service.NotificationSetting) *notificationv1.NotificationSetting {
	return &notificationv1.NotificationSetting{
		CategoryCode: setting.Code, Title: setting.Title,
		Enabled: setting.Enabled, DefaultEnabled: setting.DefaultEnabled,
	}
}
