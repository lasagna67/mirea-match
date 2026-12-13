package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/kafka"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"github.com/twmb/franz-go/pkg/kgo"
)

func creationRecord(id string) *kgo.Record {
	return &kgo.Record{Topic: "events", Key: []byte(id), Value: []byte(fmt.Sprintf(`{"type":"event.created","event_id":"%s","author_id":"d48b72dd-f191-4d2a-abb8-13213955e996","title":"Meetup","date":"2027-01-20","tag_ids":[],"created_at":"2026-12-13T12:00:00Z"}`, id))}
}

func notificationDB(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("NOTIFICATION_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	// Isolate broadcast recipients and the queue from other integration tests.
	schema := fmt.Sprintf("event_feed_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE SCHEMA " + schema)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	paths, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(raw), "-- +goose Down")
		exec(up)
	}
	return ctx, pool
}

func TestEventToFeedWithPostgres(t *testing.T) {
	ctx, pool := notificationDB(t)
	const id = "692eb923-518b-4b6a-9c44-71ac6727497e"
	const user = "d48b72dd-f191-4d2a-abb8-13213955e996"
	store := repo.NewNotifications(pool, true)
	svc := service.New(store)
	if _, err := svc.SetNotificationEnabled(ctx, domain.CategorySetting{UserID: user, CategoryCode: "new_event", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, uid := range []string{user, id} {
		_, err := store.UpsertPushSubscription(ctx, domain.PushSubscription{UserID: uid, Endpoint: "https://example.test/" + uid, Keys: domain.PushSubscriptionKeys{P256DH: "test", Auth: "test"}})
		if err != nil {
			t.Fatal(err)
		}
	}
	consumer := kafka.Consumer{Log: slog.Default(), Inbox: svc}
	worker := service.NewInboxWorker(store, map[string]service.InboxHandler{"event.created": svc.EventCreated}, slog.Default())
	lost := errors.New("commit failed")
	for attempt := range 2 {
		err := consumer.ProcessBatch(ctx, []*kgo.Record{creationRecord(id)}, func(context.Context, ...*kgo.Record) error {
			var count int
			if err := pool.QueryRow(ctx, "SELECT count(*) FROM notification_inbox").Scan(&count); err != nil || count != 1 {
				t.Fatalf("inbox before commit: %d %v", count, err)
			}
			if attempt == 0 {
				return lost
			}
			return nil
		})
		if attempt == 0 && !errors.Is(err, lost) || attempt == 1 && err != nil {
			t.Fatalf("commit attempt %d: %v", attempt, err)
		}
		if found, err := worker.ProcessNext(ctx); err != nil || found != (attempt == 0) {
			t.Fatalf("dispatch: %v %v", found, err)
		}
	}
	page, err := svc.ListNotifications(ctx, service.ListRequest{UserID: user})
	if err != nil || page.UnreadCount != 1 || len(page.Items) != 1 || page.Items[0].Payload.EventID == nil || *page.Items[0].Payload.EventID != id || page.Items[0].CategoryCode != "new_event" {
		t.Fatalf("subscriber: %+v %v", page, err)
	}
	other, err := svc.ListNotifications(ctx, service.ListRequest{UserID: id})
	if err != nil || len(other.Items) != 0 {
		t.Fatalf("non-subscriber: %+v %v", other, err)
	}
	var pushes int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM push_deliveries").Scan(&pushes); err != nil || pushes != 1 {
		t.Fatalf("push tasks: %d %v", pushes, err)
	}
	sender := &testPushSender{status: 429}
	push := service.NewPushWorker(store, sender, slog.Default())
	process := func() {
		t.Helper()
		if found, err := push.ProcessNext(ctx); !found || err != nil {
			t.Fatalf("push: %v %v", found, err)
		}
	}
	process()
	var waiting bool
	if err := pool.QueryRow(ctx, "SELECT status='pending' AND next_attempt_at>now()+interval '1 minute' FROM push_deliveries").Scan(&waiting); err != nil || !waiting {
		t.Fatalf("retry-after: %v %v", waiting, err)
	}
	exec := func(query string) {
		t.Helper()
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	exec("UPDATE push_deliveries SET next_attempt_at=now()")
	if _, err := svc.SetNotificationEnabled(ctx, domain.CategorySetting{UserID: user, CategoryCode: "new_event", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	process()
	if sender.calls != 1 {
		t.Fatal("disabled category sent a push")
	}
	if _, err := svc.SetNotificationEnabled(ctx, domain.CategorySetting{UserID: user, CategoryCode: "new_event", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE push_deliveries SET status='pending',next_attempt_at=now()")
	exec("UPDATE push_deliveries SET created_at=now()-interval '61 minutes'")
	process()
	var cancelled bool
	if err := pool.QueryRow(ctx, "SELECT status='cancelled' FROM push_deliveries").Scan(&cancelled); err != nil || !cancelled || sender.calls != 1 {
		t.Fatal("expired push was not cancelled")
	}
	exec("UPDATE push_deliveries SET status='pending',next_attempt_at=now(),created_at=now()")
	sender.status = 201
	process()
	var sent bool
	if err := pool.QueryRow(ctx, "SELECT status='sent' AND sent_at IS NOT NULL FROM push_deliveries").Scan(&sent); err != nil || !sent {
		t.Fatal("successful delivery missing")
	}
	exec("UPDATE push_deliveries SET status='pending',next_attempt_at=now()")
	sender.status = 410
	process()
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM push_subscriptions WHERE user_id=$1::text::uuid", user).Scan(&count); err != nil || count != 0 {
		t.Fatal("expired subscription retained")
	}
	page, err = svc.ListNotifications(ctx, service.ListRequest{UserID: user})
	if err != nil || page.UnreadCount != 1 {
		t.Fatal("push changed feed read state")
	}

}

type testPushSender struct{ status, calls int }

func (s *testPushSender) Send(_ context.Context, sub domain.PushSubscription, msg domain.PushMessage) (int, time.Duration, error) {
	s.calls++
	if msg.CategoryCode != "new_event" || msg.Payload.EventID == nil || sub.Endpoint == "" {
		return 0, 0, domain.ErrInvalidPush
	}
	return s.status, 90 * time.Second, nil
}

const (
	matchID  = "692eb923-518b-4b6a-9c44-71ac6727497e"
	firstID  = "d48b72dd-f191-4d2a-abb8-13213955e996"
	secondID = "78823658-a9dd-4f75-b38a-a4309ec0116a"
)

func matchRecord(id, first, second string) *kgo.Record {
	return &kgo.Record{Topic: "matches", Value: []byte(fmt.Sprintf(`{"match_id":"%s","first_user_id":"%s","second_user_id":"%s"}`, id, first, second))}
}

func TestMatchesWithPostgres(t *testing.T) {
	ctx, pool := notificationDB(t)
	store := repo.NewNotifications(pool, false)
	svc := service.New(store)
	consumer := kafka.Consumer{Log: slog.Default(), Inbox: svc}
	worker := service.NewInboxWorker(store, map[string]service.InboxHandler{domain.MatchConfirmed: svc.MatchConfirmed}, slog.Default())
	deliver := func(id string) {
		t.Helper()
		for range 2 {
			err := consumer.ProcessBatch(ctx, []*kgo.Record{matchRecord(id, firstID, secondID)}, func(context.Context, ...*kgo.Record) error { return nil })
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, want := range []bool{true, false} {
			if found, err := worker.ProcessNext(ctx); err != nil || found != want {
				t.Fatalf("dispatch: %v %v", found, err)
			}
		}
	}
	if _, err := store.UpsertPushSubscription(ctx, domain.PushSubscription{UserID: firstID, Endpoint: "https://example.test/phone", Keys: domain.PushSubscriptionKeys{P256DH: "test", Auth: "test"}}); err != nil {
		t.Fatal(err)
	}
	deliver(matchID)
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM push_deliveries").Scan(&count); err != nil || count != 0 {
		t.Fatal("queued push while disabled")
	}
	for _, user := range []string{firstID, secondID} {
		page, err := svc.ListNotifications(ctx, service.ListRequest{UserID: user})
		if err != nil || page.UnreadCount != 1 || len(page.Items) != 1 {
			t.Fatalf("feed: %+v %v", page, err)
		}
		item := page.Items[0]
		if item.CategoryCode != "new_match" || item.Payload.MatchID == nil || *item.Payload.MatchID != matchID {
			t.Fatalf("wrong notification: %+v", item)
		}
	}
	if _, err := svc.SetNotificationEnabled(ctx, domain.CategorySetting{UserID: firstID, CategoryCode: "new_match", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	deliver("520a7ea9-53ac-4535-be87-997565539e47")
	for user, want := range map[string]int64{firstID: 1, secondID: 2} {
		page, err := svc.ListNotifications(ctx, service.ListRequest{UserID: user})
		if err != nil || page.UnreadCount != want {
			t.Fatalf("user %s: %+v %v", user, page, err)
		}
	}
}

// Independent inbox jobs can race to deliver the same notification.
func TestConcurrentRedelivery(t *testing.T) {
	ctx, pool := notificationDB(t)
	store := repo.NewNotifications(pool, false)
	svc := service.New(store)
	handlers := map[string]service.InboxHandler{}
	for _, name := range []string{"first", "replay"} {
		event := domain.IncomingEvent{Type: name, SourceEventID: matchID, Payload: matchRecord(matchID, firstID, secondID).Value}
		if ok, err := svc.Enqueue(ctx, event); err != nil || !ok {
			t.Fatalf("enqueue: %v %v", ok, err)
		}
		handlers[name] = svc.MatchConfirmed
	}
	worker := service.NewInboxWorker(store, handlers, slog.Default())
	results := make(chan error, 2)
	for range 2 {
		go func() {
			found, err := worker.ProcessNext(ctx)
			if err == nil && !found {
				err = errors.New("missing inbox job")
			}
			results <- err
		}()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	for _, user := range []string{firstID, secondID} {
		page, err := svc.ListNotifications(ctx, service.ListRequest{UserID: user, UnreadOnly: true})
		if err != nil || page.UnreadCount != 1 || len(page.Items) != 1 {
			t.Fatalf("after replay: %+v %v", page, err)
		}
	}
}
