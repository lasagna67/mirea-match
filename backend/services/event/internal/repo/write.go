package repo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

const createEvent = `
INSERT INTO events (author_id, author_name, title, description, date)
SELECT $1::text::uuid, $2, $3, $4, $5::text::date
WHERE $5::text::date >= ` + moscowToday + `
RETURNING id::text, created_at
`

const lockCreateKey = `SELECT pg_advisory_xact_lock(hashtextextended(($1::text::uuid)::text || ':' || $2, 0))`
const loadCreateResult = `SELECT payload_hash, response FROM event_create_requests WHERE author_id = $1::text::uuid AND idempotency_key = $2`
const saveCreateResult = `INSERT INTO event_create_requests (author_id, idempotency_key, payload_hash, response) VALUES ($1::text::uuid, $2, $3, $4)`

func (r *Events) FindCreateResult(ctx context.Context, authorID, key string, payloadHash []byte) (domain.EventDetail, bool, error) {
	return readCreateResult(r.pool.QueryRow(ctx, loadCreateResult, authorID, key), payloadHash)
}

func readCreateResult(row pgx.Row, payloadHash []byte) (domain.EventDetail, bool, error) {
	var hash, response []byte
	err := row.Scan(&hash, &response)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.EventDetail{}, false, nil
	}
	if err != nil {
		return domain.EventDetail{}, false, storageError("load event creation result", err)
	}
	if !bytes.Equal(hash, payloadHash) {
		return domain.EventDetail{}, false, domain.ErrIdempotencyConflict
	}
	var result domain.EventDetail
	if err := json.Unmarshal(response, &result); err != nil {
		return domain.EventDetail{}, false, fmt.Errorf("decode event creation result: %w", err)
	}
	return result, true, nil
}

func (r *Events) CreateEvent(ctx context.Context, params service.CreateParams) (domain.EventDetail, error) {
	var result domain.EventDetail
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if params.IdempotencyKey != nil {
			// Serialize only the same author/key pair, including its initial write.
			if _, err := tx.Exec(ctx, lockCreateKey, params.AuthorID, *params.IdempotencyKey); err != nil {
				return fmt.Errorf("lock event creation key: %w", err)
			}
			saved, found, err := readCreateResult(tx.QueryRow(ctx, loadCreateResult, params.AuthorID, *params.IdempotencyKey), params.PayloadHash)
			if err != nil || found {
				result = saved
				return err
			}
		}
		var id string
		var createdAt time.Time
		err := tx.QueryRow(ctx, createEvent, params.AuthorID, params.AuthorName, params.Title, params.Description, params.Date).Scan(&id, &createdAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ValidationError{Field: "date"}
		}
		if err != nil {
			return fmt.Errorf("create event: %w", err)
		}
		if params.TagIDs != nil {
			if err := replaceEventTags(ctx, tx, id, params.TagIDs); err != nil {
				return err
			}
		}
		result, err = scanEventDetail(tx.QueryRow(ctx, getEvent, params.AuthorID, id))
		if err != nil {
			return err
		}
		if err := enqueueCreated(ctx, tx, result, params.TagIDs, createdAt); err != nil {
			return err
		}
		if params.IdempotencyKey != nil {
			snapshot, err := json.Marshal(result)
			if err != nil {
				return fmt.Errorf("encode event creation result: %w", err)
			}
			if _, err := tx.Exec(ctx, saveCreateResult, params.AuthorID, *params.IdempotencyKey, params.PayloadHash, snapshot); err != nil {
				return fmt.Errorf("save event creation result: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return domain.EventDetail{}, storageError("create event transaction", err)
	}
	return result, nil
}

func replaceEventTags(ctx context.Context, tx pgx.Tx, eventID string, ids []string) error {
	if _, err := tx.Exec(ctx, "DELETE FROM event_tags WHERE event_id=$1::text::uuid", eventID); err != nil {
		return fmt.Errorf("clear event tags: %w", err)
	}
	_, err := tx.Exec(ctx, "INSERT INTO event_tags(event_id,tag_id) SELECT $1::text::uuid, id::uuid FROM unnest($2::text[]) AS ids(id)", eventID, ids)
	return err
}

const lockEvent = `SELECT e.author_id::text FROM events e WHERE e.id = $1::text::uuid AND ` + activeEvent + ` FOR UPDATE`

const updateEvent = `
UPDATE events
SET title = coalesce($2, title),
    description = coalesce($3, description),
    date = coalesce($4::text::date, date),
    updated_at = statement_timestamp()
WHERE id = $1::text::uuid
  AND ($4::text IS NULL OR $4::text::date >= ` + moscowToday + `)
`

func (r *Events) UpdateEvent(ctx context.Context, authorID, eventID string, changes domain.EventChanges) (domain.EventDetail, error) {
	var result domain.EventDetail
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockOwnedEvent(ctx, tx, authorID, eventID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, updateEvent, eventID, changes.Title, changes.Description, changes.Date)
		if err != nil {
			return fmt.Errorf("update event: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ValidationError{Field: "date"}
		}
		if changes.TagIDs != nil {
			if err := replaceEventTags(ctx, tx, eventID, changes.TagIDs); err != nil {
				return err
			}
		}
		result, err = scanEventDetail(tx.QueryRow(ctx, getEvent, authorID, eventID))
		return err
	})
	if err != nil {
		return domain.EventDetail{}, storageError("update event transaction", err)
	}
	return result, nil
}

// Keep ownership checks and the subsequent write under the same row lock.
func lockOwnedEvent(ctx context.Context, tx pgx.Tx, authorID, eventID string) error {
	var ownerID string
	if err := tx.QueryRow(ctx, lockEvent, eventID).Scan(&ownerID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrEventNotFound
		}
		return fmt.Errorf("lock event: %w", err)
	}
	if !strings.EqualFold(ownerID, authorID) {
		return domain.ErrForbidden
	}
	return nil
}

func (r *Events) DeleteEvent(ctx context.Context, authorID, eventID string) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockOwnedEvent(ctx, tx, authorID, eventID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE events SET deleted_at = now(), updated_at = now() WHERE id = $1::text::uuid", eventID)
		return err
	})
	if err != nil {
		return storageError("delete event transaction", err)
	}
	return nil
}
