package repo

import (
	"context"
	"errors"
	"testing"

	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestResumeCleanupPostgres(t *testing.T) {
	db := newProfileTestDB(t)
	for _, file := range []string{
		"20261210000000_create_profile_tables.sql",
		"20261213006000_create_profile_photos.sql",
		"20261213007000_create_photo_cleanup.sql",
	} {
		applyProfileTestMigration(t, db, file)
	}

	ctx := t.Context()
	const (
		owner  = "d48b72dd-f191-4d2a-abb8-13213955e996"
		first  = "resumes/user-" + owner + "/first"
		second = "resumes/user-" + owner + "/second"
	)
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO profiles (user_id, first_name, last_name, resume_s3_link) VALUES ($1, 'Anna', 'Petrova', $2)`,
		owner, first); err != nil {
		t.Fatal(err)
	}
	store := NewRepository(db)
	assertLink := func(want string) {
		t.Helper()
		var got string
		const query = `SELECT COALESCE(resume_s3_link, '') FROM profiles WHERE user_id = $1`
		err := db.Pool().QueryRow(ctx, query, owner).Scan(&got)
		if err != nil || got != want {
			t.Fatalf("resume link = %q, want %q, error = %v", got, want, err)
		}
	}

	link := second
	missing := func(context.Context, string) error { return profileerrors.ErrMediaObjectNotFound }
	if err := store.SetResumeLink(ctx, owner, &link, missing); !errors.Is(err, profileerrors.ErrMediaObjectNotFound) {
		t.Fatalf("replace with missing resume: %v", err)
	}
	assertLink(first)
	var queued int
	if err := db.Pool().QueryRow(ctx, "SELECT count(*) FROM profile_photo_cleanup").Scan(&queued); err != nil || queued != 0 {
		t.Fatalf("unexpected queue after failed replacement: %d, %v", queued, err)
	}

	exists := func(context.Context, string) error { return nil }
	if err := store.SetResumeLink(ctx, owner, &link, exists); err != nil {
		t.Fatal(err)
	}
	assertLink(second)
	// Replaying confirmation for the current key must not enqueue it for deletion.
	if err := store.SetResumeLink(ctx, owner, &link, exists); err != nil {
		t.Fatal(err)
	}
	var oldKey string
	var waiting bool
	const next = `SELECT object_key, delete_after > now() FROM profile_photo_cleanup`
	if err := db.Pool().QueryRow(ctx, next).Scan(&oldKey, &waiting); err != nil || oldKey != first || !waiting {
		t.Fatalf("queued resume = %q, waiting = %t, error = %v", oldKey, waiting, err)
	}

	// A referenced resume must survive even if a cleanup job for it becomes due.
	if err := store.SchedulePhotoCleanup(ctx, second, 0); err != nil {
		t.Fatal(err)
	}
	removeUnexpected := func(_ context.Context, key string) error {
		t.Fatalf("unexpected object removal: %q", key)
		return nil
	}
	if processed, err := store.ProcessMediaCleanup(ctx, removeUnexpected); err != nil || !processed {
		t.Fatalf("check live reference: %t, %v", processed, err)
	}

	// A confirmation can hold the key lock while a cleanup job becomes due.
	if _, err := db.Pool().Exec(ctx, "UPDATE profile_photo_cleanup SET delete_after = now()"); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Pool().Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", first); err != nil {
		t.Fatal(err)
	}
	if processed, err := store.ProcessMediaCleanup(ctx, removeUnexpected); err != nil || !processed {
		t.Fatalf("reschedule locked object: %t, %v", processed, err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	if err := store.SetResumeLink(ctx, owner, nil, nil); err != nil {
		t.Fatal(err)
	}
	assertLink("")
	if _, err := db.Pool().Exec(ctx, "UPDATE profile_photo_cleanup SET delete_after = now()"); err != nil {
		t.Fatal(err)
	}
	removed := make(map[string]bool)
	remove := func(_ context.Context, key string) error {
		removed[key] = true
		return nil
	}
	for range 2 {
		if processed, err := store.ProcessMediaCleanup(ctx, remove); err != nil || !processed {
			t.Fatalf("process detached resume: %t, %v", processed, err)
		}
	}
	if len(removed) != 2 || !removed[first] || !removed[second] {
		t.Fatalf("removed objects: %v", removed)
	}
}
