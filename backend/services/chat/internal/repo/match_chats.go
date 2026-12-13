package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (r *PostgresRepository) FindMatchChat(ctx context.Context, viewerID, matchID string) (*string, error) {
	const query = `SELECT c.id::text FROM chats c JOIN chat_members viewer ON viewer.chat_id = c.id
		WHERE c.match_id = $2::text::uuid AND c.type = 'DIRECT' AND viewer.user_id = $1::text::uuid
		ORDER BY c.created_at, c.id LIMIT 1`
	var id string
	if err := r.pool.QueryRow(ctx, query, viewerID, matchID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find match chat: %w", err)
	}
	return &id, nil
}
