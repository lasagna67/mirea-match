package notification

import (
	"context"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type Handler struct {
	markAllNotificationsRead func(context.Context, string) error
	listNotifications        func(context.Context, ListQuery) (Page, error)
	markNotificationRead     func(ctx context.Context, userID, notificationID string) error
	listNotificationSettings func(ctx context.Context, userID string) (Settings, error)
	setNotificationEnabled   func(ctx context.Context, userID, categoryCode string, enabled bool) (Setting, error)
	upsertPushSubscription   func(ctx context.Context, userID string, input PushSubscriptionInput) (PushSubscriptionReceipt, error)
	deletePushSubscription   func(ctx context.Context, userID, subscriptionID string) error
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/notifications", h.list)
	mux.HandleFunc("PUT /api/v1/notifications/read-all", middleware.RequireCSRF(h.markAllRead))
	mux.HandleFunc("PUT /api/v1/notifications/{notificationId}/read", middleware.RequireCSRF(h.markRead))
	mux.HandleFunc("GET /api/v1/me/notification-settings", h.listSettings)
	mux.HandleFunc("PUT /api/v1/me/notification-settings/{categoryCode}", middleware.RequireCSRF(h.setEnabled))
	mux.HandleFunc("PUT /api/v1/me/push-subscriptions", middleware.RequireCSRF(h.upsertPush))
	mux.HandleFunc("DELETE /api/v1/me/push-subscriptions/{subscriptionId}", middleware.RequireCSRF(h.deletePush))
}
