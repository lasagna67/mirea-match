package notification

import (
	"context"
	"regexp"
	"time"
	"unicode/utf8"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const notificationRPCTimeout = 3 * time.Second

var categoryCodePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

type grpcBackend struct {
	client notificationv1.NotificationServiceClient
}

func NewGRPCHandler(client notificationv1.NotificationServiceClient) Handler {
	backend := grpcBackend{client: client}
	return Handler{
		listNotifications:        backend.listNotifications,
		markAllNotificationsRead: backend.markAllNotificationsRead,
		markNotificationRead:     backend.markNotificationRead,
		listNotificationSettings: backend.listNotificationSettings,
		setNotificationEnabled:   backend.setNotificationEnabled,
		upsertPushSubscription:   backend.upsertPushSubscription,
		deletePushSubscription:   backend.deletePushSubscription,
	}
}

func (b grpcBackend) listNotifications(ctx context.Context, query ListQuery) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	result, err := b.client.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{
		UserId: query.UserID, UnreadOnly: query.UnreadOnly,
		Cursor: query.Pagination.Cursor, Limit: int32(query.Pagination.Limit),
	})
	if err != nil {
		return Page{}, err
	}
	if result == nil || len(result.GetItems()) > query.Pagination.Limit {
		return Page{}, status.Error(codes.Internal, "Notification returned an invalid page")
	}
	if result.GetUnreadCount() < 0 {
		return Page{}, status.Error(codes.Internal, "invalid unread count")
	}
	if result.NextCursor != nil && (*result.NextCursor == "" || !validText(*result.NextCursor, 2048)) {
		return Page{}, status.Error(codes.Internal, "Notification returned an invalid cursor")
	}
	page := Page{Items: make([]Notification, 0, len(result.GetItems())), UnreadCount: result.GetUnreadCount(), NextCursor: result.NextCursor}
	for _, item := range result.GetItems() {
		notification, err := fromGRPCNotification(item)
		if err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, notification)
	}
	return page, nil
}

func (b grpcBackend) markNotificationRead(ctx context.Context, userID, notificationID string) error {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	_, err := b.client.MarkNotificationRead(ctx, &notificationv1.MarkNotificationReadRequest{
		UserId: userID, NotificationId: notificationID,
	})
	return err
}

func (b grpcBackend) listNotificationSettings(ctx context.Context, userID string) (Settings, error) {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	result, err := b.client.ListNotificationSettings(ctx, &notificationv1.ListNotificationSettingsRequest{UserId: userID})
	if err != nil {
		return Settings{}, err
	}
	if result == nil {
		return Settings{}, status.Error(codes.Internal, "Notification returned no settings response")
	}
	reply := Settings{Items: make([]Setting, 0, len(result.GetItems()))}
	for _, item := range result.GetItems() {
		setting, err := fromGRPCSetting(item)
		if err != nil {
			return Settings{}, err
		}
		reply.Items = append(reply.Items, setting)
	}
	return reply, nil
}

func (b grpcBackend) setNotificationEnabled(ctx context.Context, userID, categoryCode string, enabled bool) (Setting, error) {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	result, err := b.client.SetNotificationEnabled(ctx, &notificationv1.SetNotificationEnabledRequest{
		UserId: userID, CategoryCode: categoryCode, Enabled: &enabled,
	})
	if err != nil {
		return Setting{}, err
	}
	return fromGRPCSetting(result.GetSetting())
}

func fromGRPCSetting(item *notificationv1.NotificationSetting) (Setting, error) {
	if !categoryCodePattern.MatchString(item.GetCategoryCode()) || !utf8.ValidString(item.GetTitle()) {
		return Setting{}, status.Error(codes.Internal, "Notification returned an invalid setting")
	}
	return Setting{
		CategoryCode: item.GetCategoryCode(), Title: item.GetTitle(),
		Enabled: item.GetEnabled(), DefaultEnabled: item.GetDefaultEnabled(),
	}, nil
}

func (b grpcBackend) upsertPushSubscription(ctx context.Context, userID string, input PushSubscriptionInput) (PushSubscriptionReceipt, error) {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	result, err := b.client.UpsertPushSubscription(ctx, &notificationv1.UpsertPushSubscriptionRequest{
		UserId: userID, Endpoint: input.Endpoint,
		Keys: &notificationv1.PushSubscriptionKeys{P256Dh: input.Keys.P256DH, Auth: input.Keys.Auth},
	})
	if err != nil {
		return PushSubscriptionReceipt{}, err
	}
	id := result.GetSubscriptionId()
	if !httpinput.IsUUID(id) {
		return PushSubscriptionReceipt{}, status.Error(codes.Internal, "Notification returned an invalid push subscription ID")
	}
	return PushSubscriptionReceipt{SubscriptionID: id}, nil
}

func (b grpcBackend) deletePushSubscription(ctx context.Context, userID, subscriptionID string) error {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	_, err := b.client.DeletePushSubscription(ctx, &notificationv1.DeletePushSubscriptionRequest{
		UserId: userID, SubscriptionId: subscriptionID,
	})
	return err
}

func fromGRPCNotification(item *notificationv1.Notification) (Notification, error) {
	payload, createdAt := item.GetPayload(), item.GetCreatedAt()
	if payload == nil || createdAt.CheckValid() != nil ||
		!httpinput.IsUUID(item.GetNotificationId()) || !categoryCodePattern.MatchString(item.GetCategoryCode()) ||
		item.GetTitle() == "" || !validText(item.GetTitle(), 120) ||
		(item.Content != nil && !validText(*item.Content, 500)) {
		return Notification{}, status.Error(codes.Internal, "Notification returned an invalid item")
	}
	for _, id := range []*string{payload.UserId, payload.EventId, payload.MatchId, payload.ChatId, payload.MessageId, payload.ReportId} {
		if id != nil && !httpinput.IsUUID(*id) {
			return Notification{}, status.Error(codes.Internal, "Notification returned an invalid payload identifier")
		}
	}

	result := Notification{
		NotificationID: item.GetNotificationId(), CategoryCode: item.GetCategoryCode(),
		Title: item.GetTitle(), Content: item.Content, CreatedAt: createdAt.AsTime(),
		Payload: NotificationContext{
			UserID: payload.UserId, EventID: payload.EventId, MatchID: payload.MatchId,
			ChatID: payload.ChatId, MessageID: payload.MessageId, ReportID: payload.ReportId,
		},
	}
	if readAt := item.GetReadAt(); readAt != nil {
		if err := readAt.CheckValid(); err != nil {
			return Notification{}, status.Error(codes.Internal, "Notification returned an invalid read timestamp")
		}
		at := readAt.AsTime()
		result.ReadAt = &at
	}
	return result, nil
}

func validText(value string, maxLength int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength
}

func (b grpcBackend) markAllNotificationsRead(ctx context.Context, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, notificationRPCTimeout)
	defer cancel()
	_, err := b.client.MarkAllNotificationsRead(ctx, &notificationv1.MarkAllNotificationsReadRequest{UserId: userID})
	return err
}
