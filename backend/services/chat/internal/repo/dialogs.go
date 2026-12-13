package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
)

var ErrChatNotFound = errors.New("chat not found")

// CreateChat returns the existing chat or inserts it together with its members.
func (r *PostgresRepository) CreateChat(ctx context.Context, first, second string, chatType dto.ChatType, matchID, eventID *string) (string, bool, error) {
	first, second = strings.ToLower(first), strings.ToLower(second)
	if first > second {
		first, second = second, first
	}
	const find = `
		SELECT c.id::text FROM chats c JOIN chat_members m ON m.chat_id = c.id
		WHERE c.type = $3::text::chat_type
		GROUP BY c.id
		HAVING count(*) = 2 AND bool_and(m.user_id IN ($1::text::uuid, $2::text::uuid))
		ORDER BY c.created_at, c.id LIMIT 1`
	const insert = `
		WITH new_chat AS (
			INSERT INTO chats (type, match_id, event_id) VALUES ($3::text::chat_type, $4::text::uuid, $5::text::uuid)
			RETURNING id
		), new_members AS (
			INSERT INTO chat_members (chat_id, user_id)
			SELECT id, $1::text::uuid FROM new_chat
			UNION ALL
			SELECT id, $2::text::uuid FROM new_chat
		)
		SELECT id::text FROM new_chat`
	var id string
	var created bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		const lock = `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`
		if _, err := tx.Exec(ctx, lock, "chat:"+strings.ToLower(string(chatType))+":"+first+":"+second); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, find, first, second, chatType).Scan(&id)
		if err == nil {
			if matchID != nil || eventID != nil {
				const attachOrigin = `
					UPDATE chats SET match_id = COALESCE(match_id, $2::text::uuid),
						event_id = COALESCE(event_id, $3::text::uuid)
					WHERE id = $1::text::uuid`
				_, err = tx.Exec(ctx, attachOrigin, id, matchID, eventID)
			}
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := tx.QueryRow(ctx, insert, first, second, chatType, matchID, eventID).Scan(&id); err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		return "", false, fmt.Errorf("create chat: %w", err)
	}
	return id, created, nil
}

const selectChatDetails = `
	SELECT c.id::text, c.type::text, c.created_at, c.match_id::text, c.event_id::text,
		ARRAY(SELECT m.user_id::text FROM chat_members m WHERE m.chat_id = c.id ORDER BY m.user_id),
		last.id::text, last.sender_id::text, last.text, last.created_at,
		(SELECT count(*) FROM messages unread
		 WHERE unread.chat_id = c.id AND unread.sender_id <> viewer.user_id
		   AND (read_cursor.id IS NULL OR (unread.created_at, unread.id) > (read_cursor.created_at, read_cursor.id))),
		(SELECT peer.last_read_message_id::text FROM chat_members peer
		 WHERE peer.chat_id = c.id AND peer.user_id <> viewer.user_id ORDER BY peer.user_id LIMIT 1)
	FROM chats c JOIN chat_members viewer ON viewer.chat_id = c.id
	LEFT JOIN messages read_cursor ON read_cursor.chat_id = c.id AND read_cursor.id = viewer.last_read_message_id
	LEFT JOIN LATERAL (
		SELECT id, sender_id, text, created_at FROM messages
		WHERE chat_id = c.id ORDER BY created_at DESC, id DESC LIMIT 1
	) last ON true
	WHERE viewer.user_id = $1::text::uuid`

func (r *PostgresRepository) GetChat(ctx context.Context, userID, chatID string) (dto.ChatDetails, error) {
	const query = selectChatDetails + ` AND c.id = $2::text::uuid`
	chat, err := scanChatDetails(r.pool.QueryRow(ctx, query, userID, chatID))
	if errors.Is(err, pgx.ErrNoRows) {
		return dto.ChatDetails{}, ErrChatNotFound
	}
	if err != nil {
		return dto.ChatDetails{}, fmt.Errorf("get chat: %w", err)
	}
	return chat, nil
}

func (r *PostgresRepository) ListChats(ctx context.Context, userID string, before dto.PagePosition, limit int) ([]dto.ChatDetails, error) {
	const query = selectChatDetails + `
		AND (NULLIF($3, '') IS NULL OR
			(COALESCE(last.created_at, c.created_at), c.id) < ($2::timestamptz, NULLIF($3, '')::uuid))
		ORDER BY COALESCE(last.created_at, c.created_at) DESC, c.id DESC LIMIT $4`
	rows, err := r.pool.Query(ctx, query, userID, before.CreatedAt, before.ID, limit)
	if err != nil {
		return nil, fmt.Errorf("query chats: %w", err)
	}
	chats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dto.ChatDetails, error) {
		return scanChatDetails(row)
	})
	if err != nil {
		return nil, fmt.Errorf("read chats: %w", err)
	}
	return chats, nil
}

func scanChatDetails(row pgx.Row) (dto.ChatDetails, error) {
	var chat dto.ChatDetails
	var id, sender, text *string
	var createdAt *time.Time
	err := row.Scan(&chat.ID, &chat.Type, &chat.CreatedAt, &chat.MatchID, &chat.EventID, &chat.MemberIDs,
		&id, &sender, &text, &createdAt, &chat.UnreadCount, &chat.PeerLastReadMessageID)
	if err == nil && id != nil {
		chat.LastMessage = &dto.MessagePreview{ID: *id, SenderID: *sender, Text: *text, CreatedAt: *createdAt}
	}
	return chat, err
}

func (r *PostgresRepository) ListChatMessages(ctx context.Context, userID, chatID string, position dto.PagePosition, after bool, limit int) ([]dto.Message, error) {
	const base = `
		SELECT m.id::text, m.chat_id::text, m.sender_id::text, m.client_message_id::text,
			m.reply_to_id::text, m.text, m.created_at
		FROM messages m JOIN chat_members viewer ON viewer.chat_id = m.chat_id
		WHERE viewer.user_id = $1::text::uuid AND m.chat_id = $2::text::uuid
	`
	const earlier = base + `
		AND (NULLIF($4, '') IS NULL OR (m.created_at, m.id) < ($3::timestamptz, NULLIF($4, '')::uuid))
		ORDER BY m.created_at DESC, m.id DESC LIMIT $5`
	const later = base + `
		AND (NULLIF($4, '') IS NULL OR (m.created_at, m.id) > ($3::timestamptz, NULLIF($4, '')::uuid))
		ORDER BY m.created_at, m.id LIMIT $5`
	query := earlier
	if after {
		query = later
	}
	rows, err := r.pool.Query(ctx, query, userID, chatID, position.CreatedAt, position.ID, limit)
	if err != nil {
		return nil, fmt.Errorf("query chat messages: %w", err)
	}
	messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dto.Message, error) {
		return scanMessage(row)
	})
	if err != nil {
		return nil, fmt.Errorf("read chat messages: %w", err)
	}
	return messages, nil
}
