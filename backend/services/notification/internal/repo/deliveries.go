package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

// A fresh attempt number prevents a delayed acknowledgement from overwriting a retry.
func (r *Notifications) ClaimPushDelivery(ctx context.Context) (domain.PushDelivery, bool, error) {
	const query = `
WITH ready AS (
    SELECT id FROM push_deliveries
    WHERE status IN ('pending','processing') AND next_attempt_at <= now()
    ORDER BY next_attempt_at, created_at, id
    LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE push_deliveries d
SET status='processing', attempts=attempts+1, next_attempt_at=now()+interval '1 minute'
FROM ready WHERE d.id=ready.id
RETURNING d.id::text, d.notification_id::text, d.subscription_id::text, d.attempts`
	var task domain.PushDelivery
	err := r.pool.QueryRow(ctx, query).Scan(&task.ID, &task.NotificationID, &task.SubscriptionID, &task.Attempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PushDelivery{}, false, nil
	}
	if err != nil {
		return domain.PushDelivery{}, false, fmt.Errorf("claim push delivery: %w", err)
	}
	return task, true, nil
}

func (r *Notifications) SaveDeliveryResult(ctx context.Context, task domain.PushDelivery, result domain.DeliveryResult) error {
	switch result.Status {
	case domain.DeliverySent, domain.DeliveryFailed, domain.DeliveryCancelled:
	case domain.DeliveryPending:
		if result.RetryAfter < 0 {
			return domain.ValidationError{Field: "retryAfter"}
		}
	default:
		return domain.ValidationError{Field: "status"}
	}
	const query = `
UPDATE push_deliveries SET status=$3,
    sent_at=CASE WHEN $3='sent' THEN now() END,
    next_attempt_at=now()+$4::double precision*interval '1 second'
WHERE id=$1::text::uuid AND attempts=$2 AND status='processing' AND next_attempt_at>now()`
	tag, err := r.pool.Exec(ctx, query, task.ID, task.Attempt, result.Status, result.RetryAfter.Seconds())
	if err != nil {
		return fmt.Errorf("save push delivery result: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.ErrLeaseLost
	}
	return nil
}
