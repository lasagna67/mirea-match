package repo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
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

func (organizerStub) ResolveTags(_ context.Context, _, _ string, ids []string) ([]domain.Tag, error) {
	tags := make([]domain.Tag, 0, len(ids))
	for _, id := range ids {
		tags = append(tags, domain.Tag{ID: id, Title: "Test tag", Scope: "SYSTEM"})
	}
	return tags, nil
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
	if first.err != nil || second.err != nil || !reflect.DeepEqual(first.detail, second.detail) || first.detail.ID == "" {
		t.Fatalf("concurrent creates: %+v, %+v", first, second)
	}
	id := first.detail.ID
	var isTag bool
	var createdAt, updatedAt time.Time
	const metadata = "SELECT is_tag, created_at, updated_at FROM events WHERE id = $1::text::uuid"
	if err := pool.QueryRow(ctx, metadata, id).Scan(&isTag, &createdAt, &updatedAt); err != nil {
		t.Fatal(err)
	}
	if isTag || !updatedAt.Equal(createdAt) {
		t.Fatalf("unexpected defaults: is_tag=%v created_at=%v updated_at=%v", isTag, createdAt, updatedAt)
	}
	t.Run("one creation record survives replay and retry", func(t *testing.T) {
		replay, err := events.CreateEvent(ctx, actor, input)
		if err != nil || !reflect.DeepEqual(replay, first.detail) {
			t.Fatalf("replay: %+v %v", replay, err)
		}
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM event_outbox WHERE event_id=$1::text::uuid", id).Scan(&count); err != nil || count != 1 {
			t.Fatalf("outbox count=%d, err=%v", count, err)
		}
		record, found, err := store.ClaimEvent(ctx)
		if err != nil || !found || record.EventID != id || record.Attempt != 1 {
			t.Fatalf("claim: %+v %v", record, err)
		}
		var message domain.EventCreated
		if err := json.Unmarshal(record.Payload, &message); err != nil {
			t.Fatal(err)
		}
		if message.Type != "event.created" || message.EventID != id || message.AuthorID != owner || message.Title != input.Title || message.Date != date || message.TagIDs == nil || len(message.TagIDs) != 0 || !message.CreatedAt.Equal(createdAt) {
			t.Fatalf("payload: %s", record.Payload)
		}
		if _, found, err := store.ClaimEvent(ctx); err != nil || found {
			t.Fatalf("reserved record available: %v %v", found, err)
		}
		// Simulate a worker crash before acknowledgement, then expire the reservation.
		if _, err := pool.Exec(ctx, "UPDATE event_outbox SET next_attempt_at=now() WHERE id=$1::text::uuid", record.ID); err != nil {
			t.Fatal(err)
		}
		retry, found, err := store.ClaimEvent(ctx)
		if err != nil || !found || retry.ID != record.ID || retry.Attempt != 2 || string(retry.Payload) != string(record.Payload) {
			t.Fatalf("retry: %+v %v", retry, err)
		}
		if err := store.MarkPublished(ctx, record); err == nil {
			t.Fatal("stale worker acknowledged retry")
		}
		if err := store.MarkPublished(ctx, retry); err != nil {
			t.Fatal(err)
		}
		var published bool
		if err := pool.QueryRow(ctx, "SELECT published_at IS NOT NULL FROM event_outbox WHERE id=$1::text::uuid", record.ID).Scan(&published); err != nil || !published {
			t.Fatalf("published=%v, err=%v", published, err)
		}
	})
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
			!reflect.DeepEqual(result, domain.EventDetail{}) {
			t.Fatalf("failed snapshot insert: %+v, %v", result, err)
		}
	})
	t.Run("rollback leaves no pending creation", func(t *testing.T) {
		if _, found, err := store.ClaimEvent(ctx); err != nil || found {
			t.Fatalf("pending after rollback: %v %v", found, err)
		}
	})
	t.Run("invalid stored snapshot", func(t *testing.T) {
		hash := []byte("hash")
		row := pool.QueryRow(ctx, `SELECT $1::bytea, '{"ID":"partial","Title":123}'::jsonb`, hash)
		result, found, err := readCreateResult(row, hash)
		var invalid *json.UnmarshalTypeError
		if !errors.As(err, &invalid) || found || !reflect.DeepEqual(result, domain.EventDetail{}) {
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
	var afterEdit time.Time
	if err := pool.QueryRow(ctx, "SELECT updated_at FROM events WHERE id = $1::text::uuid", id).Scan(&afterEdit); err != nil {
		t.Fatal(err)
	}
	if !afterEdit.After(updatedAt) {
		t.Fatalf("updated_at did not advance: %v -> %v", updatedAt, afterEdit)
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
			!reflect.DeepEqual(result, domain.EventDetail{}) {
			t.Fatalf("locked update: %+v, %v", result, err)
		}
	})
	if got, err := events.GetEvent(ctx, owner, id); err != nil || !reflect.DeepEqual(got, updated) {
		t.Fatalf("event after rejected edits: %+v, %v", got, err)
	}
	for range 2 {
		if err := events.JoinEvent(ctx, domain.Actor{ID: member, Roles: []string{"STUDENT"}}, id); err != nil {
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
		if err := events.LeaveEvent(ctx, domain.Actor{ID: member, Roles: []string{"STUDENT"}}, id); err != nil {
			t.Fatal(err)
		}
	}
	detail, err := events.GetEvent(ctx, member, id)
	if err != nil || detail.Joined || detail.Rejected || detail.MemberCount != 0 {
		t.Fatalf("after leaving: %+v, %v", detail, err)
	}

	t.Run("only the teacher who owns the event can reject a member", func(t *testing.T) {
		student := domain.Actor{ID: member, Roles: []string{"STUDENT"}}
		if err := events.JoinEvent(ctx, student, id); err != nil {
			t.Fatal(err)
		}
		for _, denied := range []domain.Actor{
			{ID: member, Roles: []string{"TEACHER"}},
			{ID: owner, Roles: []string{"ADMIN"}},
		} {
			if err := events.RejectEventMember(ctx, denied, id, member); !errors.Is(err, domain.ErrForbidden) {
				t.Fatalf("expected forbidden for %+v, got %v", denied, err)
			}
		}
		if joined, err := events.CheckMembership(ctx, member, id); err != nil || !joined {
			t.Fatalf("membership after forbidden attempts: joined=%t, err=%v", joined, err)
		}
		for range 2 {
			if err := events.RejectEventMember(ctx, actor, id, member); err != nil {
				t.Fatal(err)
			}
		}
		if err := events.JoinEvent(ctx, student, id); !errors.Is(err, domain.ErrMemberRejected) {
			t.Fatalf("reapply after rejection: %v", err)
		}
		if err := events.LeaveEvent(ctx, student, id); err != nil {
			t.Fatal(err)
		}
		if err := events.JoinEvent(ctx, student, id); !errors.Is(err, domain.ErrMemberRejected) {
			t.Fatalf("reapply after leaving: %v", err)
		}
		var status string
		err := pool.QueryRow(ctx, "SELECT status FROM event_members WHERE event_id=$1::text::uuid AND user_id=$2::text::uuid", id, member).Scan(&status)
		if err != nil || status != "REJECTED" {
			t.Fatalf("stored membership status: %q, err=%v", status, err)
		}
		if joined, err := events.CheckMembership(ctx, member, id); err != nil || joined {
			t.Fatalf("membership after rejection: joined=%t, err=%v", joined, err)
		}
		if err := events.CheckMemberChat(ctx, actor, id, member); !errors.Is(err, domain.ErrEventNotFound) {
			t.Fatalf("chat with rejected member: %v", err)
		}
		if members, err := store.ListMemberships(ctx, id, service.MemberQuery{Limit: 2}); err != nil || len(members) != 0 {
			t.Fatalf("members after rejection: %+v, %v", members, err)
		}
		if detail, err := events.GetEvent(ctx, member, id); err != nil || detail.Joined || !detail.Rejected || detail.MemberCount != 0 {
			t.Fatalf("event after rejection: %+v, %v", detail, err)
		}
		if detail, err := events.GetEvent(ctx, owner, id); err != nil || detail.Rejected {
			t.Fatalf("organizer view after rejection: %+v, %v", detail, err)
		}
		if joined, err := events.ListEvents(ctx, service.ListRequest{UserID: member, Relation: service.RelationJoined}); err != nil || len(joined.Items) != 0 {
			t.Fatalf("joined events after rejection: %+v, %v", joined, err)
		}
	})

	if _, err := store.UpdateEvent(ctx, owner, id, domain.EventChanges{TagIDs: []string{member}}); err != nil {
		t.Fatal(err)
	}
	filtered, err := events.ListEvents(ctx, service.ListRequest{UserID: owner, TagIDs: []string{member}})
	if err != nil || len(filtered.Items) != 1 || filtered.Items[0].ID != id {
		t.Fatalf("tag filter: %+v %v", filtered, err)
	}
	if err := events.DeleteEvent(ctx, other, id); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner delete: %v", err)
	}
	if err := events.DeleteEvent(ctx, actor, id); err != nil {
		t.Fatal(err)
	}
	if _, err := events.GetEvent(ctx, owner, id); !errors.Is(err, domain.ErrEventNotFound) {
		t.Fatalf("deleted event: %v", err)
	}
	if err := events.RejectEventMember(ctx, actor, id, member); !errors.Is(err, domain.ErrEventNotFound) {
		t.Fatalf("reject member of deleted event: %v", err)
	}
	if err := events.DeleteEvent(ctx, actor, id); !errors.Is(err, domain.ErrEventNotFound) {
		t.Fatalf("repeat delete: %v", err)
	}
	var retained bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM events e JOIN event_tags t ON e.id=t.event_id WHERE e.id=$1::text::uuid AND t.tag_id=$2::text::uuid AND e.deleted_at IS NOT NULL)", id, member).Scan(&retained); err != nil || !retained {
		t.Fatalf("history retained=%v, err=%v", retained, err)
	}
	filtered, err = events.ListEvents(ctx, service.ListRequest{UserID: owner, TagIDs: []string{member}})
	if err != nil || len(filtered.Items) != 0 {
		t.Fatalf("deleted event in tag filter: %+v %v", filtered, err)
	}

	t.Run("past events stay in storage", func(t *testing.T) {
		const insert = `
			INSERT INTO events (author_id, author_name, title, description, date)
			VALUES ($1::text::uuid, 'Organizer', 'Meetup', 'Description', ` + moscowToday + ` + $2::integer)
			RETURNING id::text
		`
		var pastID, todayID string
		if err := pool.QueryRow(ctx, insert, owner, -1).Scan(&pastID); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, insert, owner, 0).Scan(&todayID); err != nil {
			t.Fatal(err)
		}
		if _, err := events.GetEvent(ctx, owner, pastID); !errors.Is(err, domain.ErrEventNotFound) {
			t.Fatalf("past event: %v", err)
		}
		if _, err := events.GetEvent(ctx, owner, todayID); err != nil {
			t.Fatalf("today's event: %v", err)
		}
		page, err := events.ListEvents(ctx, service.ListRequest{UserID: owner, Relation: service.RelationCreated})
		if err != nil || len(page.Items) != 1 || page.Items[0].ID != todayID {
			t.Fatalf("active list: %+v, %v", page, err)
		}
		var retained bool
		err = pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM events WHERE id = $1::text::uuid AND deleted_at IS NULL)", pastID).Scan(&retained)
		if err != nil || !retained {
			t.Fatalf("past event retained=%v, err=%v", retained, err)
		}
	})

	t.Run("create without key snapshots tags", func(t *testing.T) {
		draft := input.EventDraft
		draft.TagIDs = []string{member}
		saved, err := store.CreateEvent(ctx, service.CreateParams{EventDraft: draft, AuthorID: owner, AuthorName: "Organizer"})
		if err != nil {
			t.Fatal(err)
		}
		record, found, err := store.ClaimEvent(ctx)
		if err != nil || !found || record.EventID != saved.ID {
			t.Fatalf("claim: %+v %v", record, err)
		}
		var message domain.EventCreated
		if err := json.Unmarshal(record.Payload, &message); err != nil || len(message.TagIDs) != 1 || message.TagIDs[0] != member {
			t.Fatalf("tags: %s %v", record.Payload, err)
		}
	})
}
