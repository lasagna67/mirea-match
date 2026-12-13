package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const dislikeWindow = "INTERVAL '168 hours'"

type Swipes struct {
	pool *pgxpool.Pool
}

func NewSwipes(pool *pgxpool.Pool) *Swipes {
	return &Swipes{pool: pool}
}

// Apply returns false for a conflicting decision or an existing match. The upsert
// keeps a repeated swipe's timestamp and serializes concurrent writes to the pair.
func (r *Swipes) Apply(ctx context.Context, senderID, receiverID, decision string) (bool, error) {
	const expired = "swipes.type = 'DISLIKE' AND swipes.updated_at <= now() - " + dislikeWindow
	const query = `
		INSERT INTO swipes (sender_id, receiver_id, type)
		SELECT $1::text::uuid, $2::text::uuid, $3::text::swipe_type
		WHERE NOT EXISTS (
		    SELECT 1 FROM matches m
		    WHERE LEAST(m.sender_id, m.receiver_id) = LEAST($1::text::uuid, $2::text::uuid)
		      AND GREATEST(m.sender_id, m.receiver_id) = GREATEST($1::text::uuid, $2::text::uuid)
		)
		ON CONFLICT (sender_id, receiver_id) DO UPDATE SET
		    type = CASE WHEN ` + expired + ` THEN excluded.type ELSE swipes.type END,
		    created_at = CASE WHEN ` + expired + ` THEN excluded.created_at ELSE swipes.created_at END,
		    updated_at = CASE WHEN ` + expired + ` THEN excluded.updated_at ELSE swipes.updated_at END
		RETURNING type::text`
	var saved string
	if err := r.pool.QueryRow(ctx, query, senderID, receiverID, decision).Scan(&saved); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("save swipe: %w", err)
	}
	return saved == decision, nil
}

type IncomingLike struct {
	ID        string
	SenderID  string
	CreatedAt time.Time
}

func (r *Swipes) ListIncoming(ctx context.Context, viewerID string, before *time.Time, beforeID string, limit int) ([]IncomingLike, error) {
	const query = `
		SELECT s.id::text, s.sender_id::text, s.created_at
		FROM swipes s
		WHERE s.receiver_id = $1::text::uuid AND s.type = 'LIKE'
		  AND ($2::timestamptz IS NULL OR (s.created_at, s.id) < ($2, NULLIF($3::text, '')::uuid))
		  AND NOT EXISTS (
		      SELECT 1 FROM swipes outgoing
		      WHERE outgoing.sender_id = s.receiver_id AND outgoing.receiver_id = s.sender_id
		        AND (outgoing.type = 'LIKE' OR outgoing.updated_at > now() - ` + dislikeWindow + `)
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM matches m
		      WHERE LEAST(m.sender_id, m.receiver_id) = LEAST(s.sender_id, s.receiver_id)
		        AND GREATEST(m.sender_id, m.receiver_id) = GREATEST(s.sender_id, s.receiver_id)
		  )
		ORDER BY s.created_at DESC, s.id DESC
		LIMIT $4`
	rows, err := r.pool.Query(ctx, query, viewerID, before, beforeID, limit)
	if err != nil {
		return nil, fmt.Errorf("list incoming likes: %w", err)
	}
	likes, err := pgx.CollectRows(rows, pgx.RowToStructByName[IncomingLike])
	if err != nil {
		return nil, fmt.Errorf("read incoming likes: %w", err)
	}
	return likes, nil
}

func (r *Swipes) ExcludedCandidates(ctx context.Context, viewerID string, ids []string) ([]string, error) {
	const query = `
		SELECT candidate.id::text
		FROM unnest($2::text[]::uuid[]) AS candidate(id)
		WHERE EXISTS (
		    SELECT 1 FROM swipes s
		    WHERE s.sender_id = $1::text::uuid AND s.receiver_id = candidate.id
		      AND (s.type = 'LIKE' OR s.updated_at > now() - ` + dislikeWindow + `)
		) OR EXISTS (
		    SELECT 1 FROM matches m
		    WHERE LEAST(m.sender_id, m.receiver_id) = LEAST($1::text::uuid, candidate.id)
		      AND GREATEST(m.sender_id, m.receiver_id) = GREATEST($1::text::uuid, candidate.id)
		)`
	rows, err := r.pool.Query(ctx, query, viewerID, ids)
	if err != nil {
		return nil, fmt.Errorf("find excluded candidates: %w", err)
	}
	ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read excluded candidates: %w", err)
	}
	return ids, nil
}
