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
RETURNING d.id::text, d.notification_id::text, d.subscription_id::text, d.attempts, d.created_at`
	var task domain.PushDelivery
	err := r.pool.QueryRow(ctx, query).Scan(&task.ID, &task.NotificationID, &task.SubscriptionID, &task.Attempt, &task.CreatedAt)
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

func (r *Notifications) LoadPushTarget(ctx context.Context, task domain.PushDelivery) (domain.PushTarget, error) {
	const query = `
SELECT p.id::text,p.user_id::text,p.endpoint,p.p256dh,p.auth,
       n.id::text,c.code,n.title,n.content,n.payload,s.is_enabled
FROM push_deliveries d
JOIN notifications n ON n.id=d.notification_id
JOIN notification_categories c ON c.id=n.category_id
JOIN push_subscriptions p ON p.id=d.subscription_id AND p.user_id=n.receiver_id
LEFT JOIN notification_settings s ON s.user_id=n.receiver_id AND s.category_id=c.id
WHERE d.id=$1::text::uuid AND d.attempts=$2 AND d.status='processing' AND d.next_attempt_at>now()`
	var target domain.PushTarget
	sub, msg := &target.Subscription, &target.Message
	err := r.pool.QueryRow(ctx, query, task.ID, task.Attempt).Scan(&sub.ID, &sub.UserID, &sub.Endpoint, &sub.Keys.P256DH, &sub.Keys.Auth, &msg.NotificationID, &msg.CategoryCode, &msg.Title, &msg.Content, &msg.Payload, &target.EnabledOverride)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PushTarget{}, domain.ErrLeaseLost
	}
	return target, err
}

// Do not remove a subscription whose keys changed while the HTTP request was in flight.
func (r *Notifications) ExpireSubscription(ctx context.Context, task domain.PushDelivery, sub domain.PushSubscription) error {
	const query = `
DELETE FROM push_subscriptions p USING push_deliveries d
WHERE d.id=$1::text::uuid AND d.attempts=$2 AND d.status='processing' AND d.next_attempt_at>now()
  AND p.id=d.subscription_id AND p.p256dh=$3 AND p.auth=$4`
	tag, err := r.pool.Exec(ctx, query, task.ID, task.Attempt, sub.Keys.P256DH, sub.Keys.Auth)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrLeaseLost
	}
	return nil
}
