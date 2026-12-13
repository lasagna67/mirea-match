package repo_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
)

func TestInboxWithPostgres(t *testing.T) {
	dsn := os.Getenv("NOTIFICATION_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires a migrated disposable Notification database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var source, user, disabled, peer string
	if err := pool.QueryRow(ctx, "SELECT gen_random_uuid()::text, gen_random_uuid()::text, gen_random_uuid()::text, gen_random_uuid()::text").Scan(&source, &user, &disabled, &peer); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	defer exec("DELETE FROM notification_inbox WHERE source_event_id=$1::text::uuid", source)
	defer exec("DELETE FROM notifications WHERE source_event_id=$1::text::uuid", source)
	defer exec("DELETE FROM push_subscriptions WHERE user_id=$1::text::uuid", user)
	defer exec("DELETE FROM notification_settings WHERE user_id=$1::text::uuid", disabled)
	store := repo.NewNotifications(pool, true)
	svc := service.New(store)
	for _, device := range []string{"phone", "desktop"} {
		_, err := store.UpsertPushSubscription(ctx, domain.PushSubscription{UserID: user, Endpoint: "https://example.test/" + user + "/" + device, Keys: domain.PushSubscriptionKeys{P256DH: "test", Auth: "test"}})
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = svc.SetNotificationEnabled(ctx, domain.CategorySetting{UserID: disabled, CategoryCode: "new_event", Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	ids, err := store.ListEventSubscribers(ctx, "", 500)
	if err != nil || slices.Contains(ids, user) {
		t.Fatalf("default subscription: %v %v", ids, err)
	}
	for _, id := range []string{user, peer} {
		defer exec("DELETE FROM notification_settings WHERE user_id=$1::text::uuid", id)
		if _, err := svc.SetNotificationEnabled(ctx, domain.CategorySetting{UserID: id, CategoryCode: "new_event", Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	job := domain.InboxJob{IncomingEvent: domain.IncomingEvent{Type: "event.created", SourceEventID: source, Payload: []byte(`{"type":"event.created","event_id":"` + source + `","title":"Meetup"}`)}}
	subscribers, err := svc.EventCreated(ctx, job)
	if err != nil || !slices.Contains(subscribers.ReceiverIDs, user) || !slices.Contains(subscribers.ReceiverIDs, peer) || slices.Contains(subscribers.ReceiverIDs, disabled) {
		t.Fatalf("event subscribers: %+v %v", subscribers, err)
	}
	event := domain.IncomingEvent{Type: "test." + source, SourceEventID: source, Payload: []byte(`{"test":true}`)}
	for _, want := range []bool{true, false} {
		if created, err := svc.Enqueue(ctx, event); err != nil || created != want {
			t.Fatalf("enqueue: %v %v", created, err)
		}
	}
	types := []string{event.Type}
	claim := func() domain.InboxJob {
		t.Helper()
		job, ok, err := store.ClaimInbox(ctx, types)
		if err != nil || !ok {
			t.Fatalf("claim: %v %v", ok, err)
		}
		return job
	}
	stale := claim()
	if _, found, err := store.ClaimInbox(ctx, types); found || err != nil {
		t.Fatalf("parallel claim: %v %v", found, err)
	}
	expire := func() {
		exec("UPDATE notification_inbox SET next_attempt_at=now() WHERE source_event_id=$1::text::uuid", source)
	}
	expire()
	active := claim()
	attempts := 0
	worker := service.NewInboxWorker(store, map[string]service.InboxHandler{
		event.Type: func(_ context.Context, job domain.InboxJob) (domain.DispatchBatch, error) {
			attempts++
			if job.Cursor != "second" || job.Attempts != attempts {
				t.Fatalf("unexpected checkpoint: %+v", job)
			}
			page := domain.DispatchBatch{ReceiverIDs: []string{user, peer}, CategoryCode: "new_event", Title: "Test"}
			if attempts == 1 {
				page.CategoryCode = "unknown_category"
			}
			return page, nil
		},
	}, slog.Default())
	batch := domain.DispatchBatch{ReceiverIDs: []string{user, user, disabled}, CategoryCode: "new_event", Title: "Test", NextCursor: "second"}
	if err := worker.Dispatch(ctx, stale, batch); !errors.Is(err, domain.ErrLeaseLost) {
		t.Fatalf("stale worker: %v", err)
	}
	if err := worker.Dispatch(ctx, active, batch); err != nil {
		t.Fatal(err)
	}
	check := func(wantStatus, wantCursor string, wantCount int) {
		t.Helper()
		var status, cursor string
		var count, push, excluded int
		err := pool.QueryRow(ctx, `
 SELECT status,coalesce(cursor,''),
 (SELECT count(*) FROM notifications WHERE source_event_id=i.source_event_id),
 (SELECT count(*) FROM push_deliveries d JOIN notifications n ON n.id=d.notification_id
  WHERE n.source_event_id=i.source_event_id AND d.status='pending'),
 (SELECT count(*) FROM notifications WHERE source_event_id=i.source_event_id AND receiver_id=$2::text::uuid)
 FROM notification_inbox i WHERE source_event_id=$1::text::uuid`, source, disabled).Scan(&status, &cursor, &count, &push, &excluded)
		if err != nil || status != wantStatus || cursor != wantCursor || count != wantCount || push != 2 || excluded != 0 {
			t.Fatalf("status=%s cursor=%s notifications=%d push=%d excluded=%d err=%v", status, cursor, count, push, excluded, err)
		}
	}
	check("pending", "second", 1)
	if _, err := worker.ProcessNext(ctx); !errors.Is(err, domain.ErrCategoryNotFound) {
		t.Fatalf("expected rollback: %v", err)
	}
	check("pending", "second", 1)
	expire()
	if found, err := worker.ProcessNext(ctx); err != nil || !found {
		t.Fatalf("retry: %v %v", found, err)
	}
	check("completed", "", 2)
	if found, err := worker.ProcessNext(ctx); err != nil || found {
		t.Fatalf("completed job: %v %v", found, err)
	}
	if created, err := svc.Enqueue(ctx, event); err != nil || created {
		t.Fatalf("replayed completed job: %v %v", created, err)
	}

	t.Run("independent device retries", func(t *testing.T) {
		claimPush := func() domain.PushDelivery {
			t.Helper()
			task, found, err := store.ClaimPushDelivery(ctx)
			if err != nil || !found {
				t.Fatalf("claim push: %v %v", found, err)
			}
			return task
		}
		phone, desktop := claimPush(), claimPush()
		if phone.SubscriptionID == desktop.SubscriptionID || phone.NotificationID != desktop.NotificationID {
			t.Fatal("expected two devices for one notification")
		}
		sent := domain.DeliveryResult{Status: domain.DeliverySent}
		if err := store.SaveDeliveryResult(ctx, phone, sent); err != nil {
			t.Fatal(err)
		}
		retry := domain.DeliveryResult{Status: domain.DeliveryPending, RetryAfter: time.Minute}
		if err := store.SaveDeliveryResult(ctx, desktop, retry); err != nil {
			t.Fatal(err)
		}
		if _, found, err := store.ClaimPushDelivery(ctx); err != nil || found {
			t.Fatalf("early retry: %v %v", found, err)
		}
		exec("UPDATE push_deliveries SET next_attempt_at=now() WHERE id=$1::text::uuid", desktop.ID)
		second := claimPush()
		if second.ID != desktop.ID || second.Attempt != 2 {
			t.Fatalf("unexpected retry: %+v", second)
		}
		if err := store.SaveDeliveryResult(ctx, desktop, sent); !errors.Is(err, domain.ErrLeaseLost) {
			t.Fatalf("stale push: %v", err)
		}
		if err := store.SaveDeliveryResult(ctx, second, sent); err != nil {
			t.Fatal(err)
		}
	})
}
