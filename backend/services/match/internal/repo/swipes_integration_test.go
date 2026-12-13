package repo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSwipesWithPostgres(t *testing.T) {
	dsn := os.Getenv("MATCH_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set MATCH_TEST_POSTGRES_DSN to an isolated database with Match migrations applied")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid Match test DSN")
	}
	t.Cleanup(pool.Close)
	var viewer, first, second, confirmed, concurrent string
	if err := pool.QueryRow(ctx, `SELECT gen_random_uuid()::text, gen_random_uuid()::text, gen_random_uuid()::text,
		gen_random_uuid()::text, gen_random_uuid()::text`).Scan(&viewer, &first, &second, &confirmed, &concurrent); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		users := []string{viewer, first, second, confirmed, concurrent}
		for _, query := range []string{
			"DELETE FROM outbox WHERE match_id IN (SELECT id FROM matches WHERE sender_id = ANY($1::text[]::uuid[]))",
			"DELETE FROM matches WHERE sender_id = ANY($1::text[]::uuid[])",
			"DELETE FROM swipes WHERE sender_id = ANY($1::text[]::uuid[])",
		} {
			if _, err := pool.Exec(ctx, query, users); err != nil {
				t.Error(err)
			}
		}
	})
	store := NewSwipes(pool)
	apply := func(sender, receiver, decision string, want bool) {
		t.Helper()
		saved, _, err := store.Apply(ctx, sender, receiver, decision)
		if err != nil || saved != want {
			t.Fatalf("apply %s from %s to %s = %v, %v, want %v", decision, sender, receiver, saved, err, want)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	timestamps := func(target string) (time.Time, time.Time) {
		t.Helper()
		var created, updated time.Time
		if err := pool.QueryRow(ctx, `SELECT created_at, updated_at FROM swipes
			WHERE sender_id = $1::text::uuid AND receiver_id = $2::text::uuid`, viewer, target).Scan(&created, &updated); err != nil {
			t.Fatal(err)
		}
		return created, updated
	}
	list := func(before *time.Time, id string, limit int) []IncomingLike {
		t.Helper()
		likes, err := store.ListIncoming(ctx, viewer, before, id, limit)
		if err != nil {
			t.Fatal(err)
		}
		return likes
	}
	apply(first, viewer, "LIKE", true)
	apply(second, viewer, "LIKE", true)
	exec("UPDATE swipes SET created_at = now() WHERE receiver_id = $1::text::uuid", viewer)
	page := list(nil, "", 1)
	if len(page) != 1 {
		t.Fatalf("expected incoming like, got %v", page)
	}
	nextPage := list(&page[0].CreatedAt, page[0].ID, 1)
	if len(nextPage) != 1 || nextPage[0].ID >= page[0].ID || !nextPage[0].CreatedAt.Equal(page[0].CreatedAt) {
		t.Fatalf("cursor did not break the timestamp tie: %v then %v", page, nextPage)
	}

	apply(viewer, first, "DISLIKE", true)
	created, updated := timestamps(first)
	apply(viewer, first, "DISLIKE", true)
	apply(viewer, first, "LIKE", false)
	if gotCreated, gotUpdated := timestamps(first); !gotCreated.Equal(created) || !gotUpdated.Equal(updated) {
		t.Fatalf("a retry or conflicting swipe moved the window: %v %v", gotCreated, gotUpdated)
	}
	if likes := list(nil, "", 10); len(likes) != 1 || likes[0].SenderID != second {
		t.Fatalf("active outgoing dislike did not hide the incoming like: %v", likes)
	}
	if ids, err := store.ExcludedCandidates(ctx, viewer, []string{first}); err != nil || !slices.Equal(ids, []string{first}) {
		t.Fatalf("active dislike did not hide candidate from Discovery: %v, %v", ids, err)
	}
	expire := `UPDATE swipes SET updated_at = now() - INTERVAL '168 hours'
		WHERE sender_id = $1::text::uuid AND receiver_id = $2::text::uuid`
	exec(expire, viewer, first)
	if likes := list(nil, "", 10); len(likes) != 2 {
		t.Fatalf("expired dislike still hid the incoming like: %v", likes)
	}
	if ids, err := store.ExcludedCandidates(ctx, viewer, []string{first}); err != nil || len(ids) != 0 {
		t.Fatalf("expired dislike still hid candidate from Discovery: %v, %v", ids, err)
	}
	apply(viewer, first, "DISLIKE", true)
	_, renewed := timestamps(first)
	if renewed.Before(updated) {
		t.Fatalf("renewed dislike still has the old window: %v", renewed)
	}
	exec(expire, viewer, first)
	apply(viewer, first, "LIKE", true)
	likeCreated, likeUpdated := timestamps(first)
	apply(viewer, first, "LIKE", true)
	apply(viewer, first, "DISLIKE", false)
	if gotCreated, gotUpdated := timestamps(first); !gotCreated.Equal(likeCreated) || !gotUpdated.Equal(likeUpdated) {
		t.Fatalf("like retry or conflict moved timestamps: %v %v", gotCreated, gotUpdated)
	}
	if likes := list(nil, "", 10); len(likes) != 1 || likes[0].SenderID != second {
		t.Fatalf("incoming likes included a reciprocal like: %v", likes)
	}

	apply(confirmed, viewer, "LIKE", true)
	exec(`INSERT INTO matches (sender_id, receiver_id, status)
		VALUES ($1::text::uuid, $2::text::uuid, 'CONFIRMED')`, confirmed, viewer)
	apply(viewer, confirmed, "DISLIKE", false)
	if likes := list(nil, "", 10); len(likes) != 1 || likes[0].SenderID != second {
		t.Fatalf("incoming likes included matched pairs: %v", likes)
	}
	excluded, err := store.ExcludedCandidates(ctx, viewer, []string{first, second, confirmed})
	if err != nil || len(excluded) != 2 || !slices.Contains(excluded, first) || !slices.Contains(excluded, confirmed) {
		t.Fatalf("unexpected Discovery exclusions: %v, %v", excluded, err)
	}

	type result struct {
		saved bool
		err   error
	}
	results := make(chan result, 2)
	for _, decision := range []string{"LIKE", "DISLIKE"} {
		go func() {
			saved, _, err := store.Apply(ctx, viewer, concurrent, decision)
			results <- result{saved, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.saved == b.saved {
		t.Fatalf("concurrent swipes should save one decision: %+v, %+v", a, b)
	}

	t.Run("mutual likes publish one confirmation", func(t *testing.T) {
		type swipe struct {
			match *Match
			err   error
		}
		both := make(chan swipe, 2)
		for _, pair := range [][2]string{{first, second}, {second, first}} {
			go func() {
				_, m, err := store.Apply(ctx, pair[0], pair[1], "LIKE")
				both <- swipe{m, err}
			}()
		}
		one, two := <-both, <-both
		if one.err != nil || two.err != nil || (one.match == nil) == (two.match == nil) {
			t.Fatalf("mutual likes must create one match: %+v, %+v", one, two)
		}
		m := one.match
		if m == nil {
			m = two.match
		}
		if m.Status != "CONFIRMED" {
			t.Fatalf("new match status = %s", m.Status)
		}
		if _, replay, err := store.Apply(ctx, second, first, "LIKE"); err != nil || replay == nil || replay.ID != m.ID {
			t.Fatalf("retry returned %v, %v", replay, err)
		}
		if _, err := store.GetMatch(ctx, viewer, m.ID); !errors.Is(err, ErrMatchNotFound) {
			t.Fatalf("outsider lookup error = %v", err)
		}
		for _, member := range []string{first, second} {
			confirmed, err := store.GetMatch(ctx, member, m.ID)
			if err != nil || confirmed.Status != "CONFIRMED" || confirmed.ID != m.ID {
				t.Fatalf("lookup = %+v, %v", confirmed, err)
			}
		}
		failure := errors.New("test broker unavailable")
		if sent, err := store.PublishNext(ctx, func(context.Context, string, []byte) error { return failure }); sent || !errors.Is(err, failure) {
			t.Fatalf("publish failure = %v, %v", sent, err)
		}
		confirmations := 0
		for {
			sent, err := store.PublishNext(ctx, func(_ context.Context, id string, payload []byte) error {
				if id == m.ID {
					var body map[string]string
					if err := json.Unmarshal(payload, &body); err != nil || body["match_id"] != id || body["first_user_id"] != m.SenderID || body["second_user_id"] != m.ReceiverID {
						t.Fatalf("unexpected payload %s: %v", payload, err)
					}
					confirmations++
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if !sent {
				break
			}
		}
		if confirmations != 1 {
			t.Fatalf("published %d confirmations, want one", confirmations)
		}
	})
}
