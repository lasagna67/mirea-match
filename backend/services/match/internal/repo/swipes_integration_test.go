package repo

import (
	"context"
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
	var viewer, first, second, canceled, confirmed, concurrent string
	if err := pool.QueryRow(ctx, `SELECT gen_random_uuid()::text, gen_random_uuid()::text, gen_random_uuid()::text,
		gen_random_uuid()::text, gen_random_uuid()::text, gen_random_uuid()::text`).Scan(&viewer, &first, &second, &canceled, &confirmed, &concurrent); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, query := range []string{
			"DELETE FROM matches WHERE receiver_id = $1::text::uuid",
			"DELETE FROM swipes WHERE sender_id = $1::text::uuid OR receiver_id = $1::text::uuid",
		} {
			if _, err := pool.Exec(ctx, query, viewer); err != nil {
				t.Error(err)
			}
		}
	})
	store := NewSwipes(pool)
	apply := func(sender, receiver, decision string, want bool) {
		t.Helper()
		saved, err := store.Apply(ctx, sender, receiver, decision)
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

	apply(canceled, viewer, "LIKE", true)
	apply(confirmed, viewer, "LIKE", true)
	exec(`INSERT INTO matches (sender_id, receiver_id, status)
		VALUES ($1::text::uuid, $3::text::uuid, 'CANCELED'), ($2::text::uuid, $3::text::uuid, 'CONFIRMED')`, canceled, confirmed, viewer)
	apply(viewer, canceled, "LIKE", false)
	apply(viewer, confirmed, "DISLIKE", false)
	if likes := list(nil, "", 10); len(likes) != 1 || likes[0].SenderID != second {
		t.Fatalf("incoming likes included matched pairs: %v", likes)
	}
	excluded, err := store.ExcludedCandidates(ctx, viewer, []string{first, second, canceled, confirmed})
	if err != nil || len(excluded) != 3 || !slices.Contains(excluded, first) || !slices.Contains(excluded, canceled) || !slices.Contains(excluded, confirmed) {
		t.Fatalf("unexpected Discovery exclusions: %v, %v", excluded, err)
	}

	type result struct {
		saved bool
		err   error
	}
	results := make(chan result, 2)
	for _, decision := range []string{"LIKE", "DISLIKE"} {
		go func() {
			saved, err := store.Apply(ctx, viewer, concurrent, decision)
			results <- result{saved, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.saved == b.saved {
		t.Fatalf("concurrent swipes should save one decision: %+v, %+v", a, b)
	}
}
