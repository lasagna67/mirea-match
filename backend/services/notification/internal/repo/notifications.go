package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
)

type Notifications struct {
	pool *pgxpool.Pool
}

var _ service.Repository = (*Notifications)(nil)

func NewNotifications(pool *pgxpool.Pool) *Notifications {
	return &Notifications{pool: pool}
}

const notificationList = `
SELECT n.id::text, n.receiver_id::text, c.code, n.title, n.content, n.payload, n.created_at, n.read_at
FROM notifications AS n
JOIN notification_categories AS c ON c.id = n.category_id
WHERE n.receiver_id = $1::text::uuid
  AND ($2::timestamptz IS NULL OR (n.created_at, n.id) < ($2::timestamptz, $3::text::uuid))
`

const notificationListOrder = `
ORDER BY n.created_at DESC, n.id DESC
LIMIT $4
`

func (r *Notifications) ListNotifications(ctx context.Context, query service.ListQuery) ([]domain.Notification, int64, error) {
	// Count and page must see the same snapshot even when the page is empty.
	var items []domain.Notification
	var unread int64
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, r.pool, opts, func(tx pgx.Tx) error {
		const count = `SELECT count(*) FROM notifications WHERE receiver_id=$1::text::uuid AND read_at IS NULL`
		if err := tx.QueryRow(ctx, count, query.ReceiverID).Scan(&unread); err != nil {
			return fmt.Errorf("count unread notifications: %w", err)
		}
		var err error
		items, err = listPage(ctx, tx, query)
		return err
	})
	return items, unread, err
}

func listPage(ctx context.Context, tx pgx.Tx, query service.ListQuery) ([]domain.Notification, error) {
	var afterTime *time.Time
	var afterID *string
	if query.After != nil {
		afterTime = &query.After.CreatedAt
		afterID = &query.After.ID
	}

	statement := notificationList
	if query.UnreadOnly {
		statement += "AND n.read_at IS NULL\n"
	}
	rows, err := tx.Query(ctx, statement+notificationListOrder, query.ReceiverID, afterTime, afterID, query.Limit)
	if err != nil {
		return nil, fmt.Errorf("query notification list: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Notification, 0)
	for rows.Next() {
		var item domain.Notification
		if err := rows.Scan(&item.ID, &item.ReceiverID, &item.CategoryCode, &item.Title, &item.Content, &item.Payload,
			&item.CreatedAt, &item.ReadAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read notification list: %w", err)
	}
	return items, nil
}

// InsertFromEvent shares the same deduplication and Push queue as paginated dispatch.
func (r *Notifications) InsertFromEvent(ctx context.Context, sourceEventID string, item domain.Notification) (bool, error) {
	batch := domain.DispatchBatch{ReceiverIDs: []string{item.ReceiverID}, CategoryCode: item.CategoryCode, Title: item.Title, Content: item.Content, Payload: item.Payload}
	return insertBatch(ctx, r.pool, sourceEventID, batch, item.CategoryCode != "new_event")
}

type rowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// Only newly inserted notifications create delivery tasks, one per current subscription.
func insertBatch(ctx context.Context, db rowQuerier, sourceID string, batch domain.DispatchBatch, defaultEnabled bool) (bool, error) {
	const query = `
WITH category AS (
    SELECT id FROM notification_categories WHERE code=$2
), recipients AS (
    SELECT DISTINCT unnest($1::text[])::uuid AS user_id
), inserted AS (
    INSERT INTO notifications (receiver_id,category_id,source_event_id,title,content,payload)
    SELECT r.user_id,c.id,$3::text::uuid,$4,$5,$6::jsonb
    FROM recipients r CROSS JOIN category c
    LEFT JOIN notification_settings s ON s.user_id=r.user_id AND s.category_id=c.id
    WHERE coalesce(s.is_enabled,$7::boolean)
    ORDER BY r.user_id
    ON CONFLICT (receiver_id,category_id,source_event_id) DO NOTHING
    RETURNING id,receiver_id
), queued AS (
    INSERT INTO push_deliveries(notification_id,subscription_id)
    SELECT i.id,p.id FROM inserted i JOIN push_subscriptions p ON p.user_id=i.receiver_id
)
SELECT EXISTS(SELECT FROM category), EXISTS(SELECT FROM inserted)`
	var known, created bool
	err := db.QueryRow(ctx, query, batch.ReceiverIDs, batch.CategoryCode, sourceID, batch.Title, batch.Content, batch.Payload, defaultEnabled).Scan(&known, &created)
	if err != nil {
		return false, fmt.Errorf("dispatch notifications: %w", err)
	}
	if !known {
		return false, domain.ErrCategoryNotFound
	}
	return created, nil
}
