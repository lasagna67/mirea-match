package app

import (
	"context"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func TestListNotificationsWithPostgres(t *testing.T) {
	dsn := os.Getenv("NOTIFICATION_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set NOTIFICATION_TEST_POSTGRES_DSN to a disposable database with Notification migrations applied")
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		AppName: "notification-test",
		GRPC:    config.GRPCConfig{Host: "127.0.0.1", Port: port},
		Logging: config.LoggingConfig{Level: "info", Encoding: "json"},
		Postgres: config.PostgresConfig{
			DSN: dsn, MaxOpenConns: 4, ConnMaxLifetime: time.Minute, ConnMaxIdleTime: time.Minute,
		},
	}
	log, err := logger.NewLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if err := app.Healthy(ctx); err != nil {
		t.Fatal(err)
	}
	pool := app.infra.Postgres().Pool()
	var receiver, otherReceiver string
	if err := pool.QueryRow(ctx, "SELECT gen_random_uuid()::text, gen_random_uuid()::text").
		Scan(&receiver, &otherReceiver); err != nil {
		t.Fatal(err)
	}
	categoryCode := "test_" + receiver
	var categoryID string
	if err := pool.QueryRow(ctx, "INSERT INTO notification_categories (code, title) VALUES ($1, 'Events') RETURNING id::text",
		categoryCode).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM notifications WHERE category_id = $1::text::uuid", categoryID); err != nil {
			t.Errorf("cleanup notifications: %v", err)
		}
		if _, err := pool.Exec(ctx, "DELETE FROM notification_categories WHERE id = $1::text::uuid", categoryID); err != nil {
			t.Errorf("cleanup category: %v", err)
		}
	})

	const eventID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	createdAt := time.Date(2026, 12, 12, 10, 0, 0, 123456000, time.UTC)
	readAt := createdAt.Add(2 * time.Minute)
	addNotification := func(owner string, at time.Time, read *time.Time, content *string) string {
		t.Helper()
		var id string
		const insert = `INSERT INTO notifications (receiver_id, category_id, title, content, payload, created_at, read_at)
VALUES ($1::text::uuid, $2::text::uuid, 'Event notification', $3, jsonb_build_object('eventId', $4::text), $5, $6)
RETURNING id::text`
		if err := pool.QueryRow(ctx, insert, owner, categoryID, content, eventID, at, read).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	content := "Registration open"
	readID := addNotification(receiver, createdAt.Add(time.Minute), &readAt, &content)
	first, second := addNotification(receiver, createdAt, nil, nil), addNotification(receiver, createdAt, nil, nil)
	if first < second {
		first, second = second, first
	}
	foreignID := addNotification(otherReceiver, createdAt.Add(3*time.Minute), nil, nil)

	serverDone := make(chan error, 1)
	go func() { serverDone <- app.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-serverDone:
			if err != nil {
				t.Errorf("gRPC server: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("gRPC server did not stop")
		}
	})
	conn, err := grpc.NewClient(net.JoinHostPort(cfg.GRPC.Host, cfg.GRPC.Port),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := notificationv1.NewNotificationServiceClient(conn)
	list := func(t *testing.T, req *notificationv1.ListNotificationsRequest) *notificationv1.ListNotificationsResponse {
		t.Helper()
		page, err := client.ListNotifications(ctx, req, grpc.WaitForReady(true))
		if err != nil {
			t.Fatal(err)
		}
		return page
	}

	page := list(t, &notificationv1.ListNotificationsRequest{UserId: receiver})
	items := page.GetItems()
	if len(items) != 3 || page.NextCursor != nil ||
		items[0].GetNotificationId() != readID || items[1].GetNotificationId() != first || items[2].GetNotificationId() != second {
		t.Fatalf("unexpected unfiltered page: %v", page)
	}
	if items[0].GetReadAt() == nil || !items[0].GetReadAt().AsTime().Equal(readAt) ||
		items[0].GetContent() != content || items[0].GetCategoryCode() != categoryCode ||
		items[0].GetPayload().GetEventId() != eventID ||
		items[1].Content != nil || items[1].ReadAt != nil || !items[1].GetCreatedAt().AsTime().Equal(createdAt) {
		t.Fatalf("unexpected mapped notifications: %v", items)
	}

	req := &notificationv1.ListNotificationsRequest{UserId: receiver, UnreadOnly: true, Limit: 1}
	page = list(t, req)
	if page.GetUnreadCount() != 2 || len(page.Items) != 1 || page.Items[0].GetNotificationId() != first || page.GetNextCursor() == "" {
		t.Fatalf("unexpected first unread page: %v", page)
	}
	req.Cursor = page.GetNextCursor()
	page = list(t, req)
	if page.GetUnreadCount() != 2 || len(page.Items) != 1 || page.Items[0].GetNotificationId() != second || page.NextCursor != nil {
		t.Fatalf("unexpected last unread page: %v", page)
	}
	empty := list(t, &notificationv1.ListNotificationsRequest{UserId: "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95"})
	if len(empty.Items) != 0 || empty.NextCursor != nil {
		t.Fatalf("unexpected empty page: %v", empty)
	}
	req.Cursor = "invalid"
	if _, err := client.ListNotifications(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid cursor: %v", err)
	}

	t.Run("MarkNotificationRead", func(t *testing.T) {
		mark := func(id string, want codes.Code) {
			t.Helper()
			_, err := client.MarkNotificationRead(ctx, &notificationv1.MarkNotificationReadRequest{
				UserId: receiver, NotificationId: id,
			})
			if code := status.Code(err); code != want {
				t.Fatalf("mark %s: got %v, want %s", id, err, want)
			}
		}
		mark("cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95", codes.NotFound)
		mark(foreignID, codes.PermissionDenied)
		foreign := list(t, &notificationv1.ListNotificationsRequest{UserId: otherReceiver, UnreadOnly: true})
		if len(foreign.Items) != 1 || foreign.Items[0].GetNotificationId() != foreignID {
			t.Fatalf("foreign unread notification changed: %v", foreign)
		}

		mark(first, codes.OK)
		page := list(t, &notificationv1.ListNotificationsRequest{UserId: receiver})
		if len(page.Items) != 3 || page.Items[1].GetNotificationId() != first || page.Items[1].GetReadAt() == nil {
			t.Fatalf("read timestamp was not stored: %v", page)
		}
		firstReadAt := page.Items[1].GetReadAt().AsTime()
		mark(first, codes.OK)
		page = list(t, &notificationv1.ListNotificationsRequest{UserId: receiver})
		if len(page.Items) != 3 || page.Items[1].GetNotificationId() != first ||
			page.Items[1].GetReadAt() == nil || !page.Items[1].GetReadAt().AsTime().Equal(firstReadAt) {
			t.Fatalf("read time changed after retry: %v", page)
		}
		unread := list(t, &notificationv1.ListNotificationsRequest{UserId: receiver, UnreadOnly: true})
		if len(unread.Items) != 1 || unread.Items[0].GetNotificationId() != second || unread.NextCursor != nil {
			t.Fatalf("unexpected unread list after marking: %v", unread)
		}
	})

	t.Run("MarkAllNotificationsRead", func(t *testing.T) {
		for range 2 {
			if _, err := client.MarkAllNotificationsRead(ctx, &notificationv1.MarkAllNotificationsReadRequest{UserId: receiver}); err != nil {
				t.Fatal(err)
			}
		}
		page := list(t, &notificationv1.ListNotificationsRequest{UserId: receiver})
		if page.GetUnreadCount() != 0 || len(page.Items) != 3 || !page.Items[0].GetReadAt().AsTime().Equal(readAt) || page.Items[2].ReadAt == nil {
			t.Fatalf("after read-all: %v", page)
		}
		if foreign := list(t, &notificationv1.ListNotificationsRequest{UserId: otherReceiver}); foreign.GetUnreadCount() != 1 {
			t.Fatalf("foreign page: %v", foreign)
		}
	})

	t.Run("concurrent redelivery", func(t *testing.T) {
		store := repo.NewNotifications(pool)
		sourceID := eventID
		item := domain.Notification{ReceiverID: receiver, CategoryCode: categoryCode, Title: "Delivery", Payload: domain.NotificationContext{MessageID: &sourceID}}
		type result struct {
			created bool
			err     error
		}
		results := make(chan result, 2)
		for range 2 {
			go func() {
				created, err := store.InsertFromEvent(ctx, sourceID, item)
				results <- result{created, err}
			}()
		}
		a, b := <-results, <-results
		if a.err != nil || b.err != nil || a.created == b.created {
			t.Fatalf("deliveries: %+v %+v", a, b)
		}
		page := list(t, &notificationv1.ListNotificationsRequest{UserId: receiver, UnreadOnly: true})
		if page.GetUnreadCount() != 1 || len(page.Items) != 1 || page.Items[0].GetPayload().GetMessageId() != sourceID {
			t.Fatalf("after replay: %v", page)
		}
		item.ReceiverID = otherReceiver
		if created, err := store.InsertFromEvent(ctx, sourceID, item); err != nil || !created {
			t.Fatalf("second receiver: %v %v", created, err)
		}
	})

	t.Run("ListNotificationSettings", func(t *testing.T) {
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := pool.Exec(ctx, "DELETE FROM notification_settings WHERE user_id = $1::text::uuid", receiver); err != nil {
				t.Errorf("cleanup notification settings: %v", err)
			}
		})
		get := func(userID string) map[string]*notificationv1.NotificationSetting {
			t.Helper()
			response, err := client.ListNotificationSettings(ctx, &notificationv1.ListNotificationSettingsRequest{UserId: userID})
			if err != nil {
				t.Fatal(err)
			}
			items := make(map[string]*notificationv1.NotificationSetting, len(response.GetItems()))
			for _, item := range response.GetItems() {
				items[item.GetCategoryCode()] = item
			}
			return items
		}
		set := func(enabled bool) {
			t.Helper()
			update, err := client.SetNotificationEnabled(ctx, &notificationv1.SetNotificationEnabledRequest{
				UserId: receiver, CategoryCode: "new_message", Enabled: &enabled,
			})
			if err != nil {
				t.Fatal(err)
			}
			result := update.GetSetting()
			if result.GetCategoryCode() != "new_message" || result.GetEnabled() != enabled || !result.GetDefaultEnabled() {
				t.Fatalf("unexpected saved setting: %v", result)
			}
		}
		set(false)
		overrides := get(receiver)
		defaults := get(otherReceiver)
		for _, code := range []string{"new_event", "new_match", "new_message", "new_like", "match_cancelled"} {
			wantDefault := code != "new_event"
			if item := defaults[code]; item == nil || item.GetDefaultEnabled() != wantDefault || item.GetEnabled() != wantDefault || item.GetTitle() == "" {
				t.Fatalf("unexpected default setting for %s: %v", code, item)
			}
			if item := overrides[code]; item == nil || item.GetDefaultEnabled() != wantDefault || item.GetEnabled() != (wantDefault && code != "new_message") {
				t.Fatalf("unexpected effective setting for %s: %v", code, item)
			}
		}
		for _, enabled := range []bool{true, false} {
			result, err := client.SetNotificationEnabled(ctx, &notificationv1.SetNotificationEnabledRequest{UserId: receiver, CategoryCode: "new_event", Enabled: &enabled})
			if err != nil || result.GetSetting().GetEnabled() != enabled || result.GetSetting().GetDefaultEnabled() {
				t.Fatalf("event setting: %v %v", result, err)
			}
		}
		set(true)
		if item := get(receiver)["new_message"]; item == nil || !item.GetEnabled() || !item.GetDefaultEnabled() {
			t.Fatalf("unexpected setting after re-enabling: %v", item)
		}
		enabled := false
		request := &notificationv1.SetNotificationEnabledRequest{
			UserId: receiver, CategoryCode: "unknown_category", Enabled: &enabled,
		}
		if _, err := client.SetNotificationEnabled(ctx, request); status.Code(err) != codes.NotFound {
			t.Fatalf("unknown category: %v", err)
		}
		request.CategoryCode, request.Enabled = "new_message", nil
		if _, err := client.SetNotificationEnabled(ctx, request); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("missing enabled: %v", err)
		}
	})

	t.Run("UpsertPushSubscription", func(t *testing.T) {
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := pool.Exec(ctx, "DELETE FROM push_subscriptions WHERE user_id = $1::text::uuid", receiver); err != nil {
				t.Errorf("cleanup push subscriptions: %v", err)
			}
		})
		req := &notificationv1.UpsertPushSubscriptionRequest{
			UserId: receiver, Endpoint: "https://push.example.test/" + strings.Repeat("a", 3000),
			Keys: &notificationv1.PushSubscriptionKeys{P256Dh: "-_8", Auth: "YWJjZA"},
		}
		saved, err := client.UpsertPushSubscription(ctx, req)
		if err != nil || saved.GetSubscriptionId() == "" {
			t.Fatalf("create push subscription: %v, %v", saved, err)
		}
		req.Keys = &notificationv1.PushSubscriptionKeys{P256Dh: "YWJj", Auth: "ZGVm"}
		updated, err := client.UpsertPushSubscription(ctx, req)
		if err != nil || updated.GetSubscriptionId() != saved.GetSubscriptionId() {
			t.Fatalf("update push subscription: %v, %v", updated, err)
		}
		req.UserId = otherReceiver
		req.Keys = &notificationv1.PushSubscriptionKeys{P256Dh: "Z2hp", Auth: "amts"}
		if _, err := client.UpsertPushSubscription(ctx, req); status.Code(err) != codes.AlreadyExists {
			t.Fatalf("other account updated an existing endpoint: %v", err)
		}
		var userID, p256dh, auth string
		if err := pool.QueryRow(ctx, "SELECT user_id::text, p256dh, auth FROM push_subscriptions WHERE id = $1::text::uuid",
			saved.GetSubscriptionId()).Scan(&userID, &p256dh, &auth); err != nil {
			t.Fatal(err)
		}
		if userID != receiver || p256dh != "YWJj" || auth != "ZGVm" {
			t.Fatal("stored push subscription did not keep its owner and latest keys")
		}
		req.UserId = receiver
		req.Endpoint = "http://push.example.test/insecure"
		if _, err := client.UpsertPushSubscription(ctx, req); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("insecure endpoint: %v", err)
		}
	})

	t.Run("DeletePushSubscription", func(t *testing.T) {
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := pool.Exec(ctx, "DELETE FROM push_subscriptions WHERE user_id = $1::text::uuid", receiver); err != nil {
				t.Errorf("cleanup push subscriptions: %v", err)
			}
		})
		subscribe := func(device string) string {
			t.Helper()
			saved, err := client.UpsertPushSubscription(ctx, &notificationv1.UpsertPushSubscriptionRequest{
				UserId: receiver, Endpoint: "https://push.example.test/" + device + "/" + receiver,
				Keys: &notificationv1.PushSubscriptionKeys{P256Dh: "YWJj", Auth: "ZGVm"},
			})
			if err != nil || saved.GetSubscriptionId() == "" {
				t.Fatalf("create push subscription: %v, %v", saved, err)
			}
			return saved.GetSubscriptionId()
		}
		first, second := subscribe("first"), subscribe("second")
		exists := func(id string) bool {
			t.Helper()
			var found bool
			if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM push_subscriptions WHERE id = $1::text::uuid)", id).
				Scan(&found); err != nil {
				t.Fatal(err)
			}
			return found
		}
		remove := func(owner, id string, want codes.Code) {
			t.Helper()
			_, err := client.DeletePushSubscription(ctx, &notificationv1.DeletePushSubscriptionRequest{
				UserId: owner, SubscriptionId: id,
			})
			if status.Code(err) != want {
				t.Fatalf("delete push subscription: got %v, want %s", err, want)
			}
		}
		remove(otherReceiver, first, codes.PermissionDenied)
		if !exists(first) {
			t.Fatal("foreign deletion removed the subscription")
		}

		remove(receiver, first, codes.OK)
		remove(receiver, first, codes.OK)
		if exists(first) || !exists(second) {
			t.Fatal("expected only the selected subscription to be removed")
		}
		remove(receiver, "invalid", codes.InvalidArgument)
	})
}
