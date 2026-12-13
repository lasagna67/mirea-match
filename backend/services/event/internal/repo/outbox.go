package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func enqueueCreated(ctx context.Context, tx pgx.Tx, event domain.EventDetail, tags []string, createdAt time.Time) error {
	if tags == nil {
		tags = []string{}
	}
	message := domain.EventCreated{
		Type: "event.created", EventID: event.ID, AuthorID: event.AuthorID,
		Title: event.Title, Date: event.Date, TagIDs: tags, CreatedAt: createdAt.UTC(),
	}
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode event.created: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO event_outbox(event_id,event_type,payload)
 VALUES ($1::text::uuid,$2,$3)`, event.ID, message.Type, payload)
	if err != nil {
		return fmt.Errorf("enqueue event.created: %w", err)
	}
	return nil
}

// Reserve one row without holding a database connection during Kafka I/O.
// After a crash the reservation expires automatically, with backoff capped at 5 minutes.
func (r *Events) ClaimEvent(ctx context.Context) (domain.OutboxRecord, bool, error) {
	const query = `
 WITH pending AS (
   SELECT id FROM event_outbox
   WHERE published_at IS NULL AND next_attempt_at <= now()
   ORDER BY next_attempt_at, created_at, id
   LIMIT 1 FOR UPDATE SKIP LOCKED
 )
 UPDATE event_outbox o SET attempts = attempts + 1,
   next_attempt_at = now() + interval '1 second' * least(300, 30 * (1 << least(attempts, 4)))
 FROM pending WHERE o.id = pending.id
 RETURNING o.id::text, o.event_id::text, o.payload, o.attempts`
	var record domain.OutboxRecord
	err := r.pool.QueryRow(ctx, query).Scan(&record.ID, &record.EventID, &record.Payload, &record.Attempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.OutboxRecord{}, false, nil
	}
	if err != nil {
		return domain.OutboxRecord{}, false, storageError("claim event outbox", err)
	}
	return record, true, nil
}

func (r *Events) MarkPublished(ctx context.Context, record domain.OutboxRecord) error {
	tag, err := r.pool.Exec(ctx, `UPDATE event_outbox SET published_at=now()
 WHERE id=$1::text::uuid AND attempts=$2 AND published_at IS NULL`, record.ID, record.Attempt)
	if err != nil {
		return storageError("mark event published", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("event outbox reservation expired")
	}
	return nil
}
