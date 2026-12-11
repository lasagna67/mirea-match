package repo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

const createEvent = `
INSERT INTO events (author_id, author_name, title, description, date)
SELECT $1::text::uuid, $2, $3, $4, $5::text::date
WHERE $5::text::date >= ` + moscowToday + `
RETURNING id::text
`

const lockCreateKey = `SELECT pg_advisory_xact_lock(hashtextextended(($1::text::uuid)::text || ':' || $2, 0))`
const loadCreateResult = `SELECT payload_hash, response FROM event_create_requests WHERE author_id = $1::text::uuid AND idempotency_key = $2`
const saveCreateResult = `INSERT INTO event_create_requests (author_id, idempotency_key, payload_hash, response) VALUES ($1::text::uuid, $2, $3, $4)`

func (r *Events) CreateEvent(ctx context.Context, input service.CreateInput) (service.EventDetail, error) {
	var result service.EventDetail
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var fingerprint [32]byte
		if input.IdempotencyKey != nil {
			// Serialize only the same author/key pair, including its initial write.
			if _, err := tx.Exec(ctx, lockCreateKey, input.AuthorID, *input.IdempotencyKey); err != nil {
				return fmt.Errorf("lock event creation key: %w", err)
			}
			payload, err := json.Marshal(struct {
				Title, Description, Date string
				TagsPresent              bool
			}{input.Title, input.Description, input.Date, input.TagsPresent})
			if err != nil {
				return fmt.Errorf("encode event creation payload: %w", err)
			}
			fingerprint = sha256.Sum256(payload)
			var hash, response []byte
			err = tx.QueryRow(ctx, loadCreateResult, input.AuthorID, *input.IdempotencyKey).Scan(&hash, &response)
			switch {
			case err == nil:
				if !bytes.Equal(hash, fingerprint[:]) {
					return service.ErrConflict
				}
				return json.Unmarshal(response, &result)
			case !errors.Is(err, pgx.ErrNoRows):
				return fmt.Errorf("load event creation result: %w", err)
			}
		}
		if input.AuthorName == "" {
			return service.ErrAuthorNameUnavailable
		}
		var id string
		err := tx.QueryRow(ctx, createEvent, input.AuthorID, input.AuthorName, input.Title, input.Description, input.Date).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return service.ValidationError{Field: "date"}
		}
		if err != nil {
			return fmt.Errorf("create event: %w", err)
		}
		result, err = scanEventDetail(tx.QueryRow(ctx, getEvent, input.AuthorID, id))
		if err != nil {
			return err
		}
		if input.IdempotencyKey != nil {
			snapshot, err := json.Marshal(result)
			if err != nil {
				return fmt.Errorf("encode event creation result: %w", err)
			}
			if _, err := tx.Exec(ctx, saveCreateResult, input.AuthorID, *input.IdempotencyKey, fingerprint[:], snapshot); err != nil {
				return fmt.Errorf("save event creation result: %w", err)
			}
		}
		return nil
	})
	return result, err
}

const lockEvent = `SELECT e.author_id::text FROM events e WHERE e.id = $1::text::uuid AND ` + activeEvent + ` FOR UPDATE`

const updateEvent = `
UPDATE events
SET title = coalesce($2, title),
    description = coalesce($3, description),
    date = coalesce($4::text::date, date)
WHERE id = $1::text::uuid
  AND ($4::text IS NULL OR $4::text::date >= ` + moscowToday + `)
`

func (r *Events) UpdateEvent(ctx context.Context, authorID, eventID string, input service.UpdateInput) (service.EventDetail, error) {
	var result service.EventDetail
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var ownerID string
		if err := tx.QueryRow(ctx, lockEvent, eventID).Scan(&ownerID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return service.ErrEventNotFound
			}
			return fmt.Errorf("lock event for update: %w", err)
		}
		if !strings.EqualFold(ownerID, authorID) {
			return service.ErrForbidden
		}
		tag, err := tx.Exec(ctx, updateEvent, eventID, input.Title, input.Description, input.Date)
		if err != nil {
			return fmt.Errorf("update event: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return service.ValidationError{Field: "date"}
		}
		result, err = scanEventDetail(tx.QueryRow(ctx, getEvent, authorID, eventID))
		return err
	})
	return result, err
}
