package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

type Events struct {
	pool *pgxpool.Pool
}

var _ service.Repository = (*Events)(nil)

func NewEvents(pool *pgxpool.Pool) *Events {
	return &Events{pool: pool}
}

const moscowToday = `(CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Moscow')::date`
const activeEvent = `e.deleted_at IS NULL AND e.date >= ` + moscowToday

const cardColumns = `e.id::text, e.title, left(e.description, 250), to_char(e.date, 'YYYY-MM-DD'),
       e.author_id::text, e.author_name, m.member_count, m.joined,
    ARRAY(SELECT t.tag_id::text FROM event_tags t WHERE t.event_id=e.id ORDER BY t.tag_id)`

const eventMembership = `
CROSS JOIN LATERAL (
    SELECT count(*)::integer AS member_count, coalesce(bool_or(user_id = $1::text::uuid), false) AS joined
    FROM event_members
    WHERE event_id = e.id AND status = 'JOINED'
) m
`

const listEvents = `
WITH page AS (
    SELECT e.id, e.title, e.description, e.date, e.author_id, e.author_name
    FROM events e
    WHERE ` + activeEvent + `
      AND e.date >= coalesce(nullif($3, '')::date, '-infinity'::date)
      AND e.date < coalesce(nullif($4, '')::date, 'infinity'::date)
      AND ($2 <> 'created' OR e.author_id = $1::text::uuid)
      AND ($2 <> 'joined' OR EXISTS (
          SELECT 1 FROM event_members m WHERE m.event_id = e.id AND m.user_id = $1::text::uuid AND m.status = 'JOINED'
      ))
      AND (coalesce(cardinality($8::text[]), 0) = 0 OR EXISTS (SELECT 1 FROM event_tags t WHERE t.event_id = e.id AND t.tag_id = ANY($8::text[]::uuid[])))
      AND ($5 = '' OR (e.date, e.id) > (nullif($5, '')::date, nullif($6, '')::uuid))
    ORDER BY e.date, e.id
    LIMIT $7
)
SELECT ` + cardColumns + `
FROM page e
` + eventMembership + `
ORDER BY e.date, e.id
`

const getEvent = `
SELECT ` + cardColumns + `, e.description, EXISTS (
    SELECT 1 FROM event_members m
    WHERE m.event_id = e.id AND m.user_id = $1::text::uuid AND m.status = 'REJECTED'
)
FROM events e
` + eventMembership + `
WHERE e.id = $2::text::uuid AND ` + activeEvent + `
`

func (r *Events) ListEvents(ctx context.Context, query service.ListQuery) ([]domain.EventCard, error) {
	rows, err := r.pool.Query(ctx, listEvents, query.UserID, string(query.Relation), query.DateFrom, query.DateTo,
		query.After.Date, query.After.EventID, query.Limit, query.TagIDs)
	if err != nil {
		return nil, storageError("query event list", err)
	}
	defer rows.Close()
	items := make([]domain.EventCard, 0)
	for rows.Next() {
		var event domain.EventCard
		if err := rows.Scan(cardFields(&event)...); err != nil {
			return nil, storageError("scan event card", err)
		}
		items = append(items, event)
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("read event list", err)
	}
	return items, nil
}

func (r *Events) GetEvent(ctx context.Context, userID, eventID string) (domain.EventDetail, error) {
	return scanEventDetail(r.pool.QueryRow(ctx, getEvent, userID, eventID))
}

func scanEventDetail(row pgx.Row) (domain.EventDetail, error) {
	var result domain.EventDetail
	err := row.Scan(append(cardFields(&result.EventCard), &result.Description, &result.Rejected)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.EventDetail{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.EventDetail{}, storageError("read event", err)
	}
	return result, nil
}

func cardFields(event *domain.EventCard) []any {
	return []any{&event.ID, &event.Title, &event.Summary, &event.Date, &event.AuthorID, &event.AuthorName,
		&event.MemberCount, &event.Joined, &event.TagIDs}
}
