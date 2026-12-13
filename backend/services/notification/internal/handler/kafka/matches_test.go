package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"github.com/twmb/franz-go/pkg/kgo"
)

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
	svc := service.New(repo.NewNotifications(pool))
	consumer := Consumer{Log: slog.Default(), Inbox: svc}
	worker := service.NewInboxWorker(svc, map[string]service.InboxHandler{domain.MatchConfirmed: service.MatchNotification})
	deliver := func(id string) {
		t.Helper()
		for range 2 {
			err := consumer.processBatch(ctx, []*kgo.Record{matchRecord(id, firstID, secondID)}, func(context.Context, ...*kgo.Record) error { return nil })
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
	deliver(matchID)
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

func TestInvalidMatch(t *testing.T) {
	for _, record := range []*kgo.Record{matchRecord("", firstID, secondID), matchRecord(matchID, firstID, firstID), matchRecord(matchID, firstID, "invalid")} {
		if _, ok := decodeMatch(record); ok {
			t.Fatal("accepted invalid match")
		}
	}
}
