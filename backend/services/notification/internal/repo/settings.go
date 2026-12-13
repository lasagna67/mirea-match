package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
)

const listCategoryPreferences = `
SELECT c.code, c.title, s.is_enabled
FROM notification_categories AS c
LEFT JOIN notification_settings AS s ON s.category_id = c.id AND s.user_id = $1::text::uuid
ORDER BY c.code
`

const setCategoryPreference = `
WITH saved AS (
    INSERT INTO notification_settings (user_id, category_id, is_enabled)
    SELECT $1::text::uuid, id, $3::boolean
    FROM notification_categories
    WHERE code = $2
    ON CONFLICT (user_id, category_id) DO UPDATE SET is_enabled = EXCLUDED.is_enabled
    RETURNING category_id, is_enabled
)
SELECT c.code, c.title, s.is_enabled
FROM saved AS s
JOIN notification_categories AS c ON c.id = s.category_id
`

func (r *Notifications) ListCategoryPreferences(ctx context.Context, userID string) ([]service.CategoryPreference, error) {
	rows, err := r.pool.Query(ctx, listCategoryPreferences, userID)
	if err != nil {
		return nil, fmt.Errorf("query notification settings: %w", err)
	}
	defer rows.Close()

	var items []service.CategoryPreference
	for rows.Next() {
		var preference service.CategoryPreference
		if err := rows.Scan(&preference.Category.Code, &preference.Category.Title, &preference.EnabledOverride); err != nil {
			return nil, fmt.Errorf("scan notification setting: %w", err)
		}
		items = append(items, preference)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read notification settings: %w", err)
	}
	return items, nil
}

func (r *Notifications) SetCategoryPreference(ctx context.Context, setting domain.CategorySetting) (service.CategoryPreference, error) {
	var preference service.CategoryPreference
	err := r.pool.QueryRow(ctx, setCategoryPreference, setting.UserID, setting.CategoryCode, setting.Enabled).
		Scan(&preference.Category.Code, &preference.Category.Title, &preference.EnabledOverride)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.CategoryPreference{}, domain.ErrCategoryNotFound
	}
	if err != nil {
		return service.CategoryPreference{}, fmt.Errorf("save notification setting: %w", err)
	}
	return preference, nil
}

// Only an explicit opt-in makes a user eligible for event announcements.
func (r *Notifications) ListEventSubscribers(ctx context.Context, after string, limit int) ([]string, error) {
	const query = `
SELECT s.user_id::text FROM notification_settings s
JOIN notification_categories c ON c.id=s.category_id
WHERE c.code='new_event' AND s.is_enabled
  AND ($1::text='' OR s.user_id>nullif($1::text,'')::uuid)
ORDER BY s.user_id LIMIT $2`
	rows, err := r.pool.Query(ctx, query, after, limit)
	if err != nil {
		return nil, fmt.Errorf("list event subscribers: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
