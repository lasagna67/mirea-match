package repo

import (
	"context"
	"fmt"
	"time"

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

func (r *Notifications) ListNotifications(ctx context.Context, query service.ListQuery) ([]domain.Notification, error) {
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
	rows, err := r.pool.Query(ctx, statement+notificationListOrder, query.ReceiverID, afterTime, afterID, query.Limit)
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
