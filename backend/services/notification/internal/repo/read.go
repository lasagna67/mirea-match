package repo

import (
	"context"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

// Keep the first read timestamp while distinguishing missing and foreign rows.
const markNotificationRead = `
WITH marked AS (
    UPDATE notifications
    SET read_at = GREATEST(created_at, statement_timestamp())
    WHERE id = $1::text::uuid AND receiver_id = $2::text::uuid AND read_at IS NULL
    RETURNING true AS updated
)
SELECT COALESCE(
    (SELECT updated FROM marked),
    (SELECT receiver_id = $2::text::uuid FROM notifications WHERE id = $1::text::uuid)
)
`

func (r *Notifications) MarkNotificationRead(ctx context.Context, receiverID, notificationID string) error {
	var owned *bool
	if err := r.pool.QueryRow(ctx, markNotificationRead, notificationID, receiverID).Scan(&owned); err != nil {
		return fmt.Errorf("update notification read timestamp: %w", err)
	}
	switch {
	case owned == nil:
		return domain.ErrNotificationNotFound
	case !*owned:
		return domain.ErrForbidden
	default:
		return nil
	}
}

func (r *Notifications) MarkAllNotificationsRead(ctx context.Context, receiverID string) error {
	const query = `UPDATE notifications SET read_at=GREATEST(created_at,statement_timestamp())
 WHERE receiver_id=$1::text::uuid AND read_at IS NULL`
	_, err := r.pool.Exec(ctx, query, receiverID)
	return err
}
