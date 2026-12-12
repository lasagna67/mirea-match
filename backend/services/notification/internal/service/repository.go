package service

import (
	"context"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

type Repository interface {
	// ListNotifications selects the receiver's notifications and skips read items
	// when UnreadOnly is set. It returns up to Limit items in (CreatedAt, ID)
	// descending order, excluding the cursor item and earlier positions in that order.
	ListNotifications(ctx context.Context, query ListQuery) ([]domain.Notification, error)
	// MarkNotificationRead preserves the first read time and returns
	// domain.ErrNotificationNotFound for missing rows or domain.ErrForbidden for other receivers.
	MarkNotificationRead(ctx context.Context, receiverID, notificationID string) error
	ListCategoryPreferences(ctx context.Context, userID string) ([]CategoryPreference, error)
	SetCategoryPreference(ctx context.Context, setting domain.CategorySetting) (CategoryPreference, error)
	// UpsertPushSubscription keeps the existing ID for the owner and rejects other owners.
	UpsertPushSubscription(ctx context.Context, subscription domain.PushSubscription) (string, error)
	// DeletePushSubscription succeeds when the subscription is already absent.
	DeletePushSubscription(ctx context.Context, userID, subscriptionID string) error
}

type CategoryPreference struct {
	Category        domain.Category
	EnabledOverride *bool
}

type ListQuery struct {
	ReceiverID string
	UnreadOnly bool
	After      *ListPosition
	Limit      int
}

type ListPosition struct {
	CreatedAt time.Time
	ID        string
}
