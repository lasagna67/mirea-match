package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// PublishNext locks one unpublished confirmation and records the broker acknowledgment.
func (r *Swipes) PublishNext(ctx context.Context, publish func(context.Context, string, []byte) error) (bool, error) {
	const query = `SELECT e.id, e.match_id::text, e.payload FROM outbox e
		JOIN matches m ON m.id = e.match_id AND m.status = 'CONFIRMED'
		WHERE e.published_at IS NULL AND e.event_type = 'MATCH_CONFIRMED'
		ORDER BY e.id LIMIT 1 FOR UPDATE OF e SKIP LOCKED`
	var found bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id int64
		var matchID string
		var payload []byte
		err := tx.QueryRow(ctx, query).Scan(&id, &matchID, &payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		if err := publish(ctx, matchID, payload); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = $1`, id)
		return err
	})
	if err != nil {
		return false, fmt.Errorf("publish match outbox: %w", err)
	}
	return found, nil
}
