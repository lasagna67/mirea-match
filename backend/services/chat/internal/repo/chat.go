package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
)

var ErrMessageConflict = errors.New("client message ID already used for a different message")

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// SaveMessage returns the original message on an identical retry.
func (r *PostgresRepository) SaveMessage(ctx context.Context, input dto.Message) (dto.Message, bool, error) {
	const columns = `id::text, chat_id::text, sender_id::text, client_message_id::text,
		reply_to_id::text, text, created_at`
	const insert = `
		INSERT INTO messages (chat_id, sender_id, client_message_id, reply_to_id, text)
		VALUES ($1::text::uuid, $2::text::uuid, $3::text::uuid, $4::text::uuid, $5)
		ON CONFLICT (sender_id, client_message_id) DO NOTHING
		RETURNING ` + columns
	args := []any{input.ChatID, input.SenderID, input.ClientMessageID, input.ReplyToID, input.Text}
	saved, err := scanMessage(r.pool.QueryRow(ctx, insert, args...))
	if err == nil {
		return saved, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return dto.Message{}, false, fmt.Errorf("save message: %w", err)
	}

	// A separate statement can see the row committed by a concurrent sender.
	const find = `
		SELECT ` + columns + ` FROM messages
		WHERE chat_id = $1::text::uuid AND sender_id = $2::text::uuid
		  AND client_message_id = $3::text::uuid
		  AND reply_to_id IS NOT DISTINCT FROM $4::text::uuid AND text = $5`
	saved, err = scanMessage(r.pool.QueryRow(ctx, find, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return dto.Message{}, false, ErrMessageConflict
	}
	if err != nil {
		return dto.Message{}, false, fmt.Errorf("load saved message: %w", err)
	}
	return saved, false, nil
}

func scanMessage(row pgx.Row) (dto.Message, error) {
	var message dto.Message
	err := row.Scan(
		&message.ID, &message.ChatID, &message.SenderID, &message.ClientMessageID,
		&message.ReplyToID, &message.Text, &message.CreatedAt,
	)
	return message, err
}

// MessageRecipients returns members only when the sender belongs to the chat.
func (r *PostgresRepository) MessageRecipients(ctx context.Context, chatID, senderID string) ([]string, error) {
	const query = `
		SELECT member.user_id::text FROM chat_members member
		WHERE member.chat_id = $1::text::uuid AND EXISTS (
			SELECT 1 FROM chat_members sender
			WHERE sender.chat_id = member.chat_id AND sender.user_id = $2::text::uuid
		)`
	rows, err := r.pool.Query(ctx, query, chatID, senderID)
	if err != nil {
		return nil, fmt.Errorf("query message recipients: %w", err)
	}
	recipients, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read message recipients: %w", err)
	}
	return recipients, nil
}

func (r *PostgresRepository) MessageExists(ctx context.Context, chatID, messageID string) (bool, error) {
	const query = `SELECT EXISTS (
		SELECT 1 FROM messages WHERE chat_id = $1::text::uuid AND id = $2::text::uuid
	)`
	var exists bool
	if err := r.pool.QueryRow(ctx, query, chatID, messageID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check reply message: %w", err)
	}
	return exists, nil
}

// AdvanceReadCursor uses the same ordering as history and updates atomically.
func (r *PostgresRepository) AdvanceReadCursor(ctx context.Context, chatID, userID, messageID string) (time.Time, error) {
	const query = `
		UPDATE chat_members AS member
		SET last_read_message_id = target.id
		FROM messages AS target
		WHERE member.chat_id = $1::text::uuid AND member.user_id = $2::text::uuid
		  AND target.chat_id = member.chat_id AND target.id = $3::text::uuid
		  AND (member.last_read_message_id IS NULL OR EXISTS (
			SELECT 1 FROM messages AS previous
			WHERE previous.chat_id = member.chat_id
			  AND previous.id = member.last_read_message_id
			  AND (previous.created_at, previous.id) < (target.created_at, target.id)
		  ))
		RETURNING clock_timestamp()`
	var updatedAt time.Time
	err := r.pool.QueryRow(ctx, query, chatID, userID, messageID).Scan(&updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("advance read cursor: %w", err)
	}
	return updatedAt, nil
}
