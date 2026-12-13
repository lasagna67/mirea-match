package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

type photoCleanupWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func (r *PostgresRepository) SchedulePhotoCleanup(ctx context.Context, key string, delay time.Duration) error {
	if r.db == nil {
		return profileerrors.ErrDatabaseUnavailable
	}
	return enqueuePhotoCleanup(ctx, r.db.Pool(), key, delay)
}

func enqueuePhotoCleanup(ctx context.Context, db photoCleanupWriter, key string, delay time.Duration) error {
	const query = `
		INSERT INTO profile_photo_cleanup (object_key, delete_after)
		VALUES ($1, now() + make_interval(secs => $2))
		ON CONFLICT (object_key) DO NOTHING`
	if _, err := db.Exec(ctx, query, key, delay.Seconds()); err != nil {
		return fmt.Errorf("queue photo cleanup: %w", err)
	}
	return nil
}

func queuePreviousPhoto(ctx context.Context, tx pgx.Tx, userID, key string) error {
	return queueManagedObject(ctx, tx, "avatars/", userID, key, 0)
}

func queueManagedObject(ctx context.Context, tx pgx.Tx, directory, userID, key string, delay time.Duration) error {
	relative, managed := strings.CutPrefix(key, directory)
	owner, name, ok := strings.Cut(relative, "/")
	if !managed || !ok || !strings.EqualFold(owner, "user-"+userID) ||
		name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return nil
	}
	return enqueuePhotoCleanup(ctx, tx, key, delay)
}

// ProcessMediaCleanup locks one due job and reschedules it if storage deletion fails.
func (r *PostgresRepository) ProcessMediaCleanup(ctx context.Context, remove func(context.Context, string) error) (bool, error) {
	if r.db == nil {
		return false, profileerrors.ErrDatabaseUnavailable
	}
	var processed bool
	var deleteErr error
	err := pgx.BeginFunc(ctx, r.db.Pool(), func(tx pgx.Tx) error {
		const next = `
			SELECT object_key FROM profile_photo_cleanup
			WHERE delete_after <= now()
			ORDER BY delete_after, object_key
			FOR UPDATE SKIP LOCKED LIMIT 1`
		var key string
		err := tx.QueryRow(ctx, next).Scan(&key)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("claim photo cleanup: %w", err)
		}
		processed = true
		if strings.HasPrefix(key, "resumes/") {
			const lock = `SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))`
			var locked bool
			if err := tx.QueryRow(ctx, lock, key).Scan(&locked); err != nil {
				return fmt.Errorf("lock resume for cleanup: %w", err)
			}
			if !locked {
				return rescheduleMediaCleanup(ctx, tx, key)
			}
		}
		const referenced = `
			SELECT EXISTS (SELECT 1 FROM profile_photos WHERE image_s3_link = $1)
			    OR EXISTS (SELECT 1 FROM profiles WHERE image_s3_link = $1)
			    OR (starts_with($1, 'resumes/') AND EXISTS (SELECT 1 FROM profiles WHERE resume_s3_link = $1))`
		var inUse bool
		if err := tx.QueryRow(ctx, referenced, key).Scan(&inUse); err != nil {
			return fmt.Errorf("check media references: %w", err)
		}
		if !inUse {
			deleteErr = remove(ctx, key)
			if deleteErr != nil {
				return rescheduleMediaCleanup(ctx, tx, key)
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM profile_photo_cleanup WHERE object_key = $1`, key)
		return err
	})
	return processed, errors.Join(err, deleteErr)
}

func rescheduleMediaCleanup(ctx context.Context, tx pgx.Tx, key string) error {
	const retry = `UPDATE profile_photo_cleanup SET delete_after = now() + interval '1 minute' WHERE object_key = $1`
	_, err := tx.Exec(ctx, retry, key)
	return err
}
