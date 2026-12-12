package repo

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

const upsertPushSubscription = `
INSERT INTO push_subscriptions (user_id, endpoint, endpoint_hash, p256dh, auth)
VALUES ($1::text::uuid, $2, $3, $4, $5)
ON CONFLICT (endpoint_hash) DO UPDATE
SET p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth
WHERE push_subscriptions.user_id = EXCLUDED.user_id AND push_subscriptions.endpoint = EXCLUDED.endpoint
RETURNING id::text
`

// Treat a missing row as an already deleted subscription and keep other owners' rows.
const deletePushSubscription = `
WITH removed AS (
    DELETE FROM push_subscriptions
    WHERE user_id = $1::text::uuid AND id = $2::text::uuid
    RETURNING true AS deleted
)
SELECT COALESCE(
    (SELECT deleted FROM removed),
    (SELECT user_id = $1::text::uuid FROM push_subscriptions WHERE id = $2::text::uuid),
    true
)
`

func (r *Notifications) UpsertPushSubscription(ctx context.Context, subscription domain.PushSubscription) (string, error) {
	// Index a fixed-size digest so a long endpoint can still be stored.
	digest := sha256.Sum256([]byte(subscription.Endpoint))
	var id string
	err := r.pool.QueryRow(ctx, upsertPushSubscription, subscription.UserID, subscription.Endpoint, digest[:],
		subscription.Keys.P256DH, subscription.Keys.Auth).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrPushSubscriptionConflict
	}
	if err != nil {
		return "", fmt.Errorf("upsert push subscription: %w", err)
	}
	return id, nil
}

func (r *Notifications) DeletePushSubscription(ctx context.Context, userID, subscriptionID string) error {
	var allowed bool
	if err := r.pool.QueryRow(ctx, deletePushSubscription, userID, subscriptionID).Scan(&allowed); err != nil {
		return fmt.Errorf("delete push subscription row: %w", err)
	}
	if !allowed {
		return domain.ErrForbidden
	}
	return nil
}
