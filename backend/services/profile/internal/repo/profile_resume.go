package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

// Keep the detached object queued past the 15-minute signed PUT lifetime.
const resumeCleanupDelay = 30 * time.Minute

// SetResumeLink verifies a new object under the same key lock used by cleanup.
func (r *PostgresRepository) SetResumeLink(ctx context.Context, userID string, link *string, verify func(context.Context, string) error) error {
	if r.db == nil {
		return profileerrors.ErrDatabaseUnavailable
	}
	if link != nil && verify == nil {
		return profileerrors.ErrInvalidResumeLink
	}

	return pgx.BeginFunc(ctx, r.db.Pool(), func(tx pgx.Tx) error {
		const current = `SELECT resume_s3_link FROM profiles WHERE user_id = $1::text::uuid FOR UPDATE`
		var previous *string
		err := tx.QueryRow(ctx, current, userID).Scan(&previous)
		if errors.Is(err, pgx.ErrNoRows) {
			return profileerrors.ErrProfileNotFound
		}
		if err != nil {
			return fmt.Errorf("read previous resume: %w", err)
		}

		if link != nil {
			const lock = `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`
			if _, err := tx.Exec(ctx, lock, *link); err != nil {
				return fmt.Errorf("lock resume object: %w", err)
			}
			if err := verify(ctx, *link); err != nil {
				return err
			}
		}
		const update = `
			UPDATE profiles SET resume_s3_link = $2, updated_at = now()
			WHERE user_id = $1::text::uuid AND resume_s3_link IS DISTINCT FROM $2`
		if _, err := tx.Exec(ctx, update, userID, link); err != nil {
			return fmt.Errorf("save resume link: %w", err)
		}
		if previous != nil && (link == nil || *previous != *link) {
			return queueManagedObject(ctx, tx, "resumes/", userID, *previous, resumeCleanupDelay)
		}
		return nil
	})
}
