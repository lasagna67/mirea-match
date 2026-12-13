package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

const userID = "d48b72dd-f191-4d2a-abb8-13213955e996"

func TestListNotificationsPagination(t *testing.T) {
	moscow := time.FixedZone("MSK", 3*60*60)
	createdAt := time.Date(2026, 12, 12, 10, 0, 0, 321654000, moscow)
	first := domain.Notification{ID: "992eb923-518b-4b6a-9c44-71ac6727497e", CreatedAt: createdAt}
	second := domain.Notification{ID: "892eb923-518b-4b6a-9c44-71ac6727497e", CreatedAt: createdAt}
	third := domain.Notification{ID: "792eb923-518b-4b6a-9c44-71ac6727497e", CreatedAt: createdAt}

	var lastQuery ListQuery
	notifications := New(notificationRepoStub{list: func(_ context.Context, query ListQuery) ([]domain.Notification, error) {
		lastQuery = query
		if query.After == nil {
			return []domain.Notification{first, second, third}, nil
		}
		return []domain.Notification{third}, nil
	}})
	request := ListRequest{UserID: userID, UnreadOnly: true, Limit: 2}
	page, err := notifications.ListNotifications(t.Context(), request)
	if err != nil || len(page.Items) != 2 || page.Items[0] != first || page.Items[1] != second || page.NextCursor == nil {
		t.Fatalf("first page = %+v, error = %v", page, err)
	}
	if lastQuery.ReceiverID != userID || !lastQuery.UnreadOnly || lastQuery.After != nil || lastQuery.Limit != 3 {
		t.Fatalf("unexpected first query: %+v", lastQuery)
	}

	request.Cursor = *page.NextCursor
	page, err = notifications.ListNotifications(t.Context(), request)
	if err != nil || len(page.Items) != 1 || page.Items[0] != third || page.NextCursor != nil {
		t.Fatalf("last page = %+v, error = %v", page, err)
	}
	if after := lastQuery.After; after == nil || after.ID != second.ID || after.CreatedAt != createdAt.UTC() {
		t.Fatalf("unexpected cursor position: %+v", after)
	}
}

func TestListNotificationsEmptyPageAndDefaultLimit(t *testing.T) {
	notifications := New(notificationRepoStub{list: func(_ context.Context, query ListQuery) ([]domain.Notification, error) {
		if query != (ListQuery{ReceiverID: userID, Limit: 21}) {
			t.Fatalf("unexpected query: %+v", query)
		}
		return nil, nil
	}})
	page, err := notifications.ListNotifications(t.Context(), ListRequest{UserID: userID})
	if err != nil || page.Items == nil || len(page.Items) != 0 || page.NextCursor != nil {
		t.Fatalf("empty page = %+v, error = %v", page, err)
	}
}

func TestListNotificationsRejectsInvalidRequest(t *testing.T) {
	notifications := New(notificationRepoStub{list: func(context.Context, ListQuery) ([]domain.Notification, error) {
		t.Fatal("invalid request reached the repository")
		return nil, nil
	}})
	for _, tt := range []struct {
		name    string
		request ListRequest
		field   string
	}{
		{"missing receiver", ListRequest{}, "userId"},
		{"invalid receiver", ListRequest{UserID: "bad-id"}, "userId"},
		{"negative limit", ListRequest{UserID: userID, Limit: -1}, "limit"},
		{"limit too large", ListRequest{UserID: userID, Limit: 101}, "limit"},
		{"invalid base64", ListRequest{UserID: userID, Cursor: "%"}, "cursor"},
		{"oversized cursor", ListRequest{UserID: userID, Cursor: strings.Repeat("a", 2049)}, "cursor"},
		{"invalid timestamp", ListRequest{UserID: userID, Cursor: base64.RawURLEncoding.EncodeToString([]byte("bad-time/" + userID))}, "cursor"},
		{"invalid cursor ID", ListRequest{UserID: userID, Cursor: base64.RawURLEncoding.EncodeToString([]byte("2026-12-12T10:00:00Z/bad-id"))}, "cursor"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := notifications.ListNotifications(t.Context(), tt.request)
			var invalid domain.ValidationError
			if !errors.As(err, &invalid) || invalid.Field != tt.field {
				t.Fatalf("error = %v, want invalid field %q", err, tt.field)
			}
		})
	}
}

func TestListNotificationsPreservesRepositoryError(t *testing.T) {
	notifications := New(notificationRepoStub{list: func(_ context.Context, query ListQuery) ([]domain.Notification, error) {
		if query.Limit != 101 {
			t.Fatalf("limit = %d, want 101", query.Limit)
		}
		return nil, context.DeadlineExceeded
	}})
	_, err := notifications.ListNotifications(t.Context(), ListRequest{UserID: userID, Limit: 100})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context deadline exceeded", err)
	}
}

type notificationRepoStub struct {
	Repository
	list            func(context.Context, ListQuery) ([]domain.Notification, error)
	markRead        func(context.Context, string, string) error
	listPreferences func(context.Context, string) ([]CategoryPreference, error)
	setPreference   func(context.Context, domain.CategorySetting) (CategoryPreference, error)
}

func (r notificationRepoStub) ListNotifications(ctx context.Context, query ListQuery) ([]domain.Notification, int64, error) {
	items, err := r.list(ctx, query)
	return items, 0, err
}

func (r notificationRepoStub) MarkNotificationRead(ctx context.Context, receiverID, notificationID string) error {
	return r.markRead(ctx, receiverID, notificationID)
}

func (r notificationRepoStub) ListCategoryPreferences(ctx context.Context, userID string) ([]CategoryPreference, error) {
	return r.listPreferences(ctx, userID)
}

func (r notificationRepoStub) SetCategoryPreference(ctx context.Context, setting domain.CategorySetting) (CategoryPreference, error) {
	return r.setPreference(ctx, setting)
}

func (notificationRepoStub) UpsertPushSubscription(context.Context, domain.PushSubscription) (string, error) {
	panic("unexpected push subscription update")
}

func (notificationRepoStub) DeletePushSubscription(context.Context, string, string) error {
	panic("unexpected push subscription deletion")
}
