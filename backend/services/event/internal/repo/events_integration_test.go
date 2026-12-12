package repo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

type organizerStub struct{ service.ProfileProvider }

func (organizerStub) OrganizerName(context.Context, string) (string, error) {
	return "Organizer", nil
}

func TestEventLifecycleWithPostgres(t *testing.T) {
	dsn := os.Getenv("EVENT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set EVENT_TEST_POSTGRES_DSN to a disposable database with Event migrations applied")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var owner, member, date string
	if err := pool.QueryRow(ctx, "SELECT gen_random_uuid()::text, gen_random_uuid()::text, to_char("+moscowToday+" + 1, 'YYYY-MM-DD')").
		Scan(&owner, &member, &date); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, sql := range []string{
			"DELETE FROM event_create_requests WHERE author_id = $1::text::uuid",
			"DELETE FROM events WHERE author_id = $1::text::uuid",
		} {
			if _, err := pool.Exec(ctx, sql, owner); err != nil {
				t.Error(err)
			}
		}
	})

	store := NewEvents(pool)
	events := service.New(store, organizerStub{})
	actor := domain.Actor{ID: owner, Roles: []string{"TEACHER"}}
	key := "create"
	input := service.CreateInput{
		EventDraft:     domain.EventDraft{Title: "Meetup", Description: "Description", Date: date},
		IdempotencyKey: &key,
	}
	type result struct {
		detail domain.EventDetail
		err    error
	}
	// Both calls must converge on one row even if neither finds a saved response initially.
	results := make(chan result, 2)
	for range 2 {
		go func() {
			detail, err := events.CreateEvent(ctx, actor, input)
			results <- result{detail, err}
		}()
	}
	first, second := <-results, <-results
	if first.err != nil || second.err != nil || first.detail != second.detail || first.detail.ID == "" {
		t.Fatalf("concurrent creates: %+v, %+v", first, second)
	}
	id := first.detail.ID
	withEmptyTags := input
	withEmptyTags.TagIDs = []string{}
	if _, err := events.CreateEvent(ctx, actor, withEmptyTags); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("key reused with explicit empty tags: %v", err)
	}
	input.Title = "Different"
	if _, err := events.CreateEvent(ctx, actor, input); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("key reused for a different title: %v", err)
	}
	t.Run("failed snapshot insert rolls back creation", func(t *testing.T) {
		// A missing hash violates NOT NULL after the event has already been inserted.
		key := "missing-hash"
		result, err := store.CreateEvent(ctx, service.CreateParams{
			EventDraft: input.EventDraft, AuthorID: owner, AuthorName: "Organizer", IdempotencyKey: &key,
		})
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23502" || errors.Is(err, service.ErrStorageUnavailable) ||
			result != (domain.EventDetail{}) {
			t.Fatalf("failed snapshot insert: %+v, %v", result, err)
		}
	})
	t.Run("invalid stored snapshot", func(t *testing.T) {
		hash := []byte("hash")
		row := pool.QueryRow(ctx, `SELECT $1::bytea, '{"ID":"partial","Title":123}'::jsonb`, hash)
		result, found, err := readCreateResult(row, hash)
		var invalid *json.UnmarshalTypeError
		if !errors.As(err, &invalid) || found || result != (domain.EventDetail{}) {
			t.Fatalf("invalid snapshot: %+v, found=%v, %v", result, found, err)
		}
	})
	page, err := events.ListEvents(ctx, service.ListRequest{UserID: owner, Relation: service.RelationCreated})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != id {
		t.Fatalf("created events: %+v, %v", page, err)
	}
	changes := domain.EventChanges{Title: &input.Title}
	other := domain.Actor{ID: member, Roles: []string{"ADMIN"}}
	if _, err := events.UpdateEvent(ctx, other, id, changes); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner edit: %v", err)
	}
	updated, err := events.UpdateEvent(ctx, actor, id, changes)
	if err != nil || updated.Title != input.Title || updated.Date != date {
		t.Fatalf("owner edit: %+v, %v", updated, err)
	}
	t.Run("past date", func(t *testing.T) {
		past := "2000-01-01"
		_, err := events.UpdateEvent(ctx, actor, id, domain.EventChanges{Date: &past})
		var invalid domain.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != "date" || errors.Is(err, service.ErrStorageUnavailable) {
			t.Fatalf("past date: %v", err)
		}
	})
	t.Run("lock timeout", func(t *testing.T) {
		// Hold the row until a second connection fails to acquire the update lock.
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, lockEvent, id); err != nil {
			t.Fatal(err)
		}
		cfg := pool.Config()
		cfg.ConnConfig.RuntimeParams["lock_timeout"] = "100ms"
		otherPool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer otherPool.Close()
		title := "Blocked"
		result, err := NewEvents(otherPool).UpdateEvent(ctx, owner, id, domain.EventChanges{Title: &title})
		var pgErr *pgconn.PgError
		if !errors.Is(err, service.ErrStorageUnavailable) || !errors.As(err, &pgErr) || pgErr.Code != "55P03" ||
			result != (domain.EventDetail{}) {
			t.Fatalf("locked update: %+v, %v", result, err)
		}
	})
	if got, err := events.GetEvent(ctx, owner, id); err != nil || got != updated {
		t.Fatalf("event after rejected edits: %+v, %v", got, err)
	}
	for range 2 {
		if err := events.JoinEvent(ctx, member, id); err != nil {
			t.Fatal(err)
		}
	}
	members, err := store.ListMemberships(ctx, id, service.MemberQuery{Limit: 2})
	if err != nil || len(members) != 1 || members[0].UserID != member {
		t.Fatalf("members: %+v, %v", members, err)
	}
	joined, err := events.ListEvents(ctx, service.ListRequest{UserID: member, Relation: service.RelationJoined})
	if err != nil || len(joined.Items) != 1 || !joined.Items[0].Joined || joined.Items[0].MemberCount != 1 {
		t.Fatalf("joined events: %+v, %v", joined, err)
	}
	for range 2 {
		if err := events.LeaveEvent(ctx, member, id); err != nil {
			t.Fatal(err)
		}
	}
	detail, err := events.GetEvent(ctx, member, id)
	if err != nil || detail.Joined || detail.MemberCount != 0 {
		t.Fatalf("after leaving: %+v, %v", detail, err)
	}
}
