package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrMatchNotFound = errors.New("match not found")

type Match struct {
	ID         string
	SenderID   string
	ReceiverID string
	Status     string
	CreatedAt  time.Time
}

const matchColumns = `id::text, sender_id::text, receiver_id::text, status::text, created_at`

func readMatch(row pgx.Row) (Match, error) {
	var m Match
	err := row.Scan(&m.ID, &m.SenderID, &m.ReceiverID, &m.Status, &m.CreatedAt)
	return m, err
}

func (r *Swipes) GetMatch(ctx context.Context, viewerID, matchID string) (Match, error) {
	const query = `SELECT ` + matchColumns + ` FROM matches
		WHERE status = 'CONFIRMED' AND id = $2::text::uuid AND $1::text::uuid IN (sender_id, receiver_id)`
	m, err := readMatch(r.pool.QueryRow(ctx, query, viewerID, matchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Match{}, ErrMatchNotFound
	}
	if err != nil {
		return Match{}, fmt.Errorf("get match: %w", err)
	}
	return m, nil
}

func (r *Swipes) ListConfirmed(ctx context.Context, viewerID string, before *time.Time, beforeID string, limit int) ([]Match, error) {
	const query = `SELECT ` + matchColumns + ` FROM matches
		WHERE status = 'CONFIRMED' AND $1::text::uuid IN (sender_id, receiver_id)
		  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, NULLIF($3::text, '')::uuid))
		ORDER BY created_at DESC, id DESC LIMIT $4`
	rows, err := r.pool.Query(ctx, query, viewerID, before, beforeID, limit)
	if err != nil {
		return nil, fmt.Errorf("list confirmed matches: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Match, error) { return readMatch(row) })
}

func enqueueMatchConfirmation(ctx context.Context, tx pgx.Tx, m Match) error {
	const query = `INSERT INTO outbox (match_id, event_type, payload)
		VALUES ($1::text::uuid, 'MATCH_CONFIRMED', jsonb_build_object('match_id', $1::text, 'first_user_id', $2::text, 'second_user_id', $3::text))`
	_, err := tx.Exec(ctx, query, m.ID, m.SenderID, m.ReceiverID)
	return err
}

func (r *Swipes) HasActiveMatch(ctx context.Context, viewerID, profileUserID string) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM matches WHERE status = 'CONFIRMED'
        AND ((sender_id = $1::text::uuid AND receiver_id = $2::text::uuid)
          OR (sender_id = $2::text::uuid AND receiver_id = $1::text::uuid)))`
	var matched bool
	err := r.pool.QueryRow(ctx, query, viewerID, profileUserID).Scan(&matched)
	if err != nil {
		return false, fmt.Errorf("check active match: %w", err)
	}
	return matched, nil
}
