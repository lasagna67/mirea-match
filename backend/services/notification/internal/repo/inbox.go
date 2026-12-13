package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func (r *Notifications) Enqueue(ctx context.Context, event domain.IncomingEvent) (bool, error) {
	const query = `
INSERT INTO notification_inbox(source_event_id,event_type,payload)
VALUES ($1::text::uuid,$2,$3::jsonb)
ON CONFLICT (source_event_id,event_type) DO NOTHING`
	tag, err := r.pool.Exec(ctx, query, event.SourceEventID, event.Type, event.Payload)
	if err != nil {
		return false, fmt.Errorf("enqueue notification: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// next_attempt_at doubles as the lease deadline. A new token fences out a stalled worker.
func (r *Notifications) ClaimInbox(ctx context.Context, types []string) (domain.InboxJob, bool, error) {
	const query = `
WITH ready AS (
    SELECT id FROM notification_inbox
    WHERE status IN ('pending','processing') AND next_attempt_at <= now()
      AND event_type = ANY($1::text[])
    ORDER BY next_attempt_at, created_at, id
    LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE notification_inbox i
SET status='processing', lease_token=gen_random_uuid(), attempts=attempts+1,
    next_attempt_at=now()+interval '1 minute'
FROM ready WHERE i.id=ready.id
RETURNING i.id::text, i.source_event_id::text, i.event_type, i.payload,
          coalesce(i.cursor,''), i.attempts, i.lease_token::text`
	var job domain.InboxJob
	err := r.pool.QueryRow(ctx, query, types).Scan(&job.ID, &job.SourceEventID, &job.Type, &job.Payload, &job.Cursor, &job.Attempts, &job.LeaseToken)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.InboxJob{}, false, nil
	}
	if err != nil {
		return domain.InboxJob{}, false, fmt.Errorf("claim notification: %w", err)
	}
	return job, true, nil
}

func (r *Notifications) RetryInbox(ctx context.Context, job domain.InboxJob, delay time.Duration, failed bool) error {
	const query = `
UPDATE notification_inbox
SET status=CASE WHEN $3 THEN 'failed' ELSE 'pending' END,
    lease_token=NULL, next_attempt_at=now()+$4::double precision*interval '1 second'
WHERE id=$1::text::uuid AND lease_token=$2::text::uuid`
	tag, err := r.pool.Exec(ctx, query, job.ID, job.LeaseToken, failed, delay.Seconds())
	if err != nil {
		return fmt.Errorf("reschedule notification: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.ErrLeaseLost
	}
	return nil
}

// Lock the checkpoint before inserting anything. A failed page rolls everything back.
func (r *Notifications) SaveDispatch(ctx context.Context, job domain.InboxJob, batch domain.DispatchBatch, defaultEnabled bool) error {
	const checkpoint = `
UPDATE notification_inbox
SET cursor=nullif($3::text,''), lease_token=NULL, attempts=0,
    status=CASE WHEN $3='' THEN 'completed' ELSE 'pending' END,
    processed_at=CASE WHEN $3='' THEN now() END, next_attempt_at=now()
WHERE id=$1::text::uuid AND lease_token=$2::text::uuid
  AND source_event_id=$4::text::uuid AND next_attempt_at>now()`
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, checkpoint, job.ID, job.LeaseToken, batch.NextCursor, job.SourceEventID)
		if err != nil {
			return fmt.Errorf("checkpoint notification: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrLeaseLost
		}
		_, err = insertBatch(ctx, tx, job.SourceEventID, batch, defaultEnabled)
		return err
	})
}
