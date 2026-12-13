package grpc

import (
	"context"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
)

type notificationService interface {
	MarkAllNotificationsRead(context.Context, string) error
	ListNotifications(context.Context, service.ListRequest) (service.NotificationPage, error)
	MarkNotificationRead(ctx context.Context, userID, notificationID string) error
	ListNotificationSettings(ctx context.Context, userID string) ([]service.NotificationSetting, error)
	SetNotificationEnabled(ctx context.Context, setting domain.CategorySetting) (service.NotificationSetting, error)
	UpsertPushSubscription(ctx context.Context, subscription domain.PushSubscription) (string, error)
	DeletePushSubscription(ctx context.Context, userID, subscriptionID string) error
}

type Handler struct {
	notificationv1.UnimplementedNotificationServiceServer
	notifications notificationService
}

func New(notifications notificationService) *Handler {
	return &Handler{notifications: notifications}
}

var _ notificationv1.NotificationServiceServer = (*Handler)(nil)
