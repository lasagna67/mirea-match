package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/twmb/franz-go/pkg/kgo"
)

func creationRecord(id string) *kgo.Record {
	return &kgo.Record{Topic: "events", Key: []byte(id), Value: []byte(fmt.Sprintf(`{"type":"event.created","event_id":"%s","author_id":"d48b72dd-f191-4d2a-abb8-13213955e996","title":"Meetup","date":"2027-01-20","tag_ids":[],"created_at":"2026-12-13T12:00:00Z"}`, id))}
}

type inboxFunc func(context.Context, domain.IncomingEvent) (bool, error)

func (f inboxFunc) Enqueue(ctx context.Context, e domain.IncomingEvent) (bool, error) {
	return f(ctx, e)
}

func TestCommitAfterInbox(t *testing.T) {
	const id = "692eb923-518b-4b6a-9c44-71ac6727497e"
	calls, commits := 0, 0
	failure := errors.New("insert failed")
	c := Consumer{Log: slog.Default(), Inbox: inboxFunc(func(_ context.Context, e domain.IncomingEvent) (bool, error) {
		calls++
		if e.SourceEventID != id || e.Type != "event.created" {
			t.Fatalf("unexpected event: %+v", e)
		}
		if calls == 2 {
			return false, failure
		}
		return calls == 1, nil
	})}
	records := []*kgo.Record{{Topic: "events", Value: []byte("bad json")}, {Topic: "events", Value: []byte(`{"type":"event.updated"}`)}, creationRecord(id), creationRecord(id)}
	commit := func(_ context.Context, batch ...*kgo.Record) error {
		commits++
		if len(batch) != len(records) || calls != 4 {
			t.Fatal("committed incomplete batch")
		}
		return nil
	}
	if err := c.ProcessBatch(t.Context(), records, commit); !errors.Is(err, failure) || commits != 0 {
		t.Fatalf("insert failure: %v, commits=%d", err, commits)
	}
	if err := c.ProcessBatch(t.Context(), records, commit); err != nil || commits != 1 {
		t.Fatalf("replay: %v, commits=%d", err, commits)
	}
}
