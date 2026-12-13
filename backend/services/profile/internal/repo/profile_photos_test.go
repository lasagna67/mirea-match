package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestProfilePhotosPostgres(t *testing.T) {
	ctx := t.Context()
	db := newProfileTestDB(t)
	applyProfileTestMigration(t, db, "20261210000000_create_profile_tables.sql")
	applyProfileTestMigration(t, db, "20261213000000_add_profile_contacts.sql")
	applyProfileTestMigration(t, db, "20261213001000_add_tag_type.sql")

	const owner = "d48b72dd-f191-4d2a-abb8-13213955e996"
	const emptyOwner = "78823658-a9dd-4f75-b38a-a4309ec0116a"
	const existingAvatar = "https://storage.example.org/old-avatar.jpg"
	const insertProfile = `INSERT INTO profiles (user_id, first_name, last_name, image_s3_link) VALUES
		($1, 'Anna', 'Petrova', $2), ($3, 'Ivan', 'Petrov', NULL)`
	if _, err := db.Pool().Exec(ctx, insertProfile, owner, existingAvatar, emptyOwner); err != nil {
		t.Fatal(err)
	}
	applyProfileTestMigration(t, db, "20261213006000_create_profile_photos.sql")
	applyProfileTestMigration(t, db, "20261213007000_create_photo_cleanup.sql")

	store := NewRepository(db)
	photos, err := store.GetProfilePhotos(ctx, owner)
	if err != nil || len(photos) != 1 || photos[0].ID == "" || photos[0].Position != 1 || photos[0].ImageLink != existingAvatar {
		t.Fatalf("backfilled photos = %+v, error = %v", photos, err)
	}
	originalID := photos[0].ID
	empty, err := store.GetProfilePhotos(ctx, emptyOwner)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty profile photos = %+v, error = %v", empty, err)
	}
	if _, err := store.GetProfilePhotos(ctx, "16d9d59d-b262-4aaa-8256-012f477cf109"); !errors.Is(err, profileerrors.ErrProfileNotFound) {
		t.Fatalf("missing profile error = %v", err)
	}
	if _, err := store.SaveProfilePhoto(ctx, owner, 3, "skipped"); !errors.Is(err, profileerrors.ErrPhotoPositionUnavailable) {
		t.Fatalf("skipped position error = %v", err)
	}
	if _, err := store.SaveProfilePhoto(ctx, owner, 4, "out-of-range"); !errors.Is(err, profileerrors.ErrInvalidProfilePhoto) {
		t.Fatalf("out-of-range position error = %v", err)
	}

	const replacement = "avatars/user-" + owner + "/replacement"
	first, err := store.SaveProfilePhoto(ctx, owner, 1, replacement)
	if err != nil || first.ID != originalID || first.ImageLink != replacement {
		t.Fatalf("replacement photo = %+v, error = %v", first, err)
	}
	assertAvatar := func(expected string) {
		t.Helper()
		profile, err := store.GetProfile(ctx, owner)
		if err != nil || profile.AvatarLink == nil || *profile.AvatarLink != expected {
			t.Fatalf("avatar = %v, want %q, error = %v", profile.AvatarLink, expected, err)
		}
	}
	assertAvatar(replacement)

	second, err := store.SaveProfilePhoto(ctx, owner, 2, "photos/second")
	if err != nil {
		t.Fatal(err)
	}
	third, err := store.SaveProfilePhoto(ctx, owner, 3, "photos/third")
	if err != nil {
		t.Fatal(err)
	}
	photos, err = store.GetProfilePhotos(ctx, owner)
	if err != nil || len(photos) != 3 || photos[0] != first || photos[1] != second || photos[2] != third {
		t.Fatalf("ordered photos = %+v, error = %v", photos, err)
	}
	snapshot, err := store.GetProfile(ctx, owner)
	if err != nil || len(snapshot.Photos) != 3 || snapshot.Photos[0] != first ||
		snapshot.Photos[1] != second || snapshot.Photos[2] != third {
		t.Fatalf("profile snapshot photos = %+v, error = %v", snapshot.Photos, err)
	}
	assertAvatar(replacement)

	if err := store.SetAvatarLink(ctx, owner, nil); err != nil {
		t.Fatal(err)
	}
	assertAvatar(second.ImageLink)
	photos, err = store.GetProfilePhotos(ctx, owner)
	if err != nil || len(photos) != 2 || photos[0].ID != second.ID || photos[0].Position != 1 ||
		photos[1].ID != third.ID || photos[1].Position != 2 {
		t.Fatalf("photos after legacy avatar removal = %+v, error = %v", photos, err)
	}
	if err := store.SetAvatarLink(ctx, owner, new(existingAvatar)); err != nil {
		t.Fatal(err)
	}
	assertAvatar(existingAvatar)
	photos, err = store.GetProfilePhotos(ctx, owner)
	if err != nil || len(photos) != 2 || photos[0].ID != second.ID || photos[0].ImageLink != existingAvatar {
		t.Fatalf("photos after legacy avatar replacement = %+v, error = %v", photos, err)
	}

	last, err := store.SaveProfilePhoto(ctx, owner, 3, "photos/last")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteProfilePhoto(ctx, owner, 2); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteProfilePhoto(ctx, owner, 3); err != nil {
		t.Fatalf("delete empty slot: %v", err)
	}
	if err := store.DeleteProfilePhoto(ctx, owner, 4); !errors.Is(err, profileerrors.ErrInvalidProfilePhoto) {
		t.Fatalf("delete invalid position error = %v", err)
	}
	assertAvatar(existingAvatar)
	photos, err = store.GetProfilePhotos(ctx, owner)
	if err != nil || len(photos) != 2 || photos[0].ID != second.ID || photos[1].ID != last.ID || photos[1].Position != 2 {
		t.Fatalf("photos after deleting position 2 = %+v, error = %v", photos, err)
	}

	if err := store.DeleteProfilePhoto(ctx, owner, 1); err != nil {
		t.Fatal(err)
	}
	assertAvatar(last.ImageLink)
	if err := store.DeleteProfilePhoto(ctx, owner, 1); err != nil {
		t.Fatal(err)
	}
	profile, err := store.GetProfile(ctx, owner)
	if err != nil || profile.AvatarLink != nil {
		t.Fatalf("avatar after deleting last photo = %v, error = %v", profile.AvatarLink, err)
	}
	photos, err = store.GetProfilePhotos(ctx, owner)
	if err != nil || len(photos) != 0 {
		t.Fatalf("remaining photos = %+v, error = %v", photos, err)
	}

	t.Run("cleanup", func(t *testing.T) {
		var removed []string
		remove := func(_ context.Context, key string) error {
			removed = append(removed, key)
			return nil
		}
		process := func(want bool) {
			t.Helper()
			got, err := store.ProcessMediaCleanup(t.Context(), remove)
			if err != nil || got != want {
				t.Fatalf("process cleanup = %t, %v, want %t", got, err, want)
			}
		}
		process(true)
		if len(removed) != 1 || removed[0] != replacement {
			t.Fatalf("expected cleanup of the replaced managed avatar only, got %v", removed)
		}
		process(false)

		const active = "avatars/user-" + emptyOwner + "/photo-active"
		const staged = "avatars/user-" + emptyOwner + "/upload-1-staged"
		if err := store.SchedulePhotoCleanup(ctx, staged, 30*time.Minute); err != nil {
			t.Fatal(err)
		}
		if err := store.SchedulePhotoCleanup(ctx, active, 30*time.Minute); err != nil {
			t.Fatal(err)
		}
		if _, err := store.SaveProfilePhoto(ctx, emptyOwner, 1, active); err != nil {
			t.Fatal(err)
		}
		var jobs int
		if err := db.Pool().QueryRow(ctx, `SELECT count(*) FROM profile_photo_cleanup`).Scan(&jobs); err != nil || jobs != 1 {
			t.Fatalf("jobs after saving active photo = %d, error = %v", jobs, err)
		}
		process(false)

		if err := store.SchedulePhotoCleanup(ctx, active, 0); err != nil {
			t.Fatal(err)
		}
		process(true)
		if len(removed) != 1 {
			t.Fatalf("cleanup deleted a linked photo: %v", removed)
		}
		if err := store.DeleteProfilePhoto(ctx, emptyOwner, 1); err != nil {
			t.Fatal(err)
		}
		wantErr := errors.New("temporary MinIO failure")
		processed, err := store.ProcessMediaCleanup(ctx, func(_ context.Context, key string) error {
			if key != active {
				t.Fatalf("attempted to delete %q, want %q", key, active)
			}
			return wantErr
		})
		if !processed || !errors.Is(err, wantErr) {
			t.Fatalf("failed cleanup = %t, %v", processed, err)
		}
		process(false)

		if _, err := db.Pool().Exec(ctx, `UPDATE profile_photo_cleanup SET delete_after = now()`); err != nil {
			t.Fatal(err)
		}
		process(true)
		process(true)
		process(false)
		if len(removed) != 3 || removed[1] != active || removed[2] != staged {
			t.Fatalf("cleanup after expiration and retry = %v", removed)
		}
	})
}
