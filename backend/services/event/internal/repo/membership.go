package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

// Hold the event row against date changes and deletion until the membership write completes.
const activeTarget = `
WITH target AS (
    SELECT e.id FROM events e
    WHERE e.id = $2::text::uuid AND ` + activeEvent + `
    FOR SHARE
)
`

const joinEvent = activeTarget + `
, membership AS (
    INSERT INTO event_members (event_id, user_id)
    SELECT id, $1::text::uuid FROM target
    ON CONFLICT (event_id, user_id) DO NOTHING
)
SELECT EXISTS (SELECT 1 FROM target)
`

const leaveEvent = activeTarget + `
, membership AS (
    DELETE FROM event_members m USING target
    WHERE m.event_id = target.id AND m.user_id = $1::text::uuid
)
SELECT EXISTS (SELECT 1 FROM target)
`

func (r *Events) JoinEvent(ctx context.Context, userID, eventID string) error {
	return r.changeMembership(ctx, joinEvent, userID, eventID)
}

func (r *Events) LeaveEvent(ctx context.Context, userID, eventID string) error {
	return r.changeMembership(ctx, leaveEvent, userID, eventID)
}

func (r *Events) changeMembership(ctx context.Context, query, userID, eventID string) error {
	var active bool
	if err := r.pool.QueryRow(ctx, query, userID, eventID).Scan(&active); err != nil {
		return fmt.Errorf("change event membership: %w", err)
	}
	if !active {
		return service.ErrEventNotFound
	}
	return nil
}

const listMemberRecords = `
SELECT m.id::text, m.user_id::text, m.created_at
FROM events e
LEFT JOIN LATERAL (
    SELECT id, user_id, created_at
    FROM event_members
    WHERE event_id = e.id
      AND ($2::timestamptz IS NULL OR (created_at, id) > ($2::timestamptz, nullif($3, '')::uuid))
    ORDER BY created_at, id
    LIMIT $4
) m ON true
WHERE e.id = $1::text::uuid AND ` + activeEvent + `
ORDER BY m.created_at, m.id
`

func (r *Events) ListMemberRecords(ctx context.Context, eventID string, query service.MemberQuery) ([]service.MemberRecord, error) {
	var joined *time.Time
	if !query.After.JoinedAt.IsZero() {
		joined = &query.After.JoinedAt
	}
	rows, err := r.pool.Query(ctx, listMemberRecords, eventID, joined, query.After.ID, query.Limit)
	if err != nil {
		return nil, fmt.Errorf("query event members: %w", err)
	}
	defer rows.Close()
	var records []service.MemberRecord
	found := false
	for rows.Next() {
		found = true
		var id, userID *string
		var at *time.Time
		if err := rows.Scan(&id, &userID, &at); err != nil {
			return nil, fmt.Errorf("scan event member: %w", err)
		}
		if id != nil {
			records = append(records, service.MemberRecord{
				MemberPosition: service.MemberPosition{ID: *id, JoinedAt: *at}, UserID: *userID,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read event members: %w", err)
	}
	if !found {
		return nil, service.ErrEventNotFound
	}
	return records, nil
}

const checkMemberChat = `
SELECT e.author_id::text, EXISTS (
    SELECT 1 FROM event_members m WHERE m.event_id = e.id AND m.user_id = $2::text::uuid
)
FROM events e WHERE e.id = $1::text::uuid AND ` + activeEvent

func (r *Events) CheckMemberChat(ctx context.Context, authorID, eventID, studentID string) error {
	var ownerID string
	var joined bool
	err := r.pool.QueryRow(ctx, checkMemberChat, eventID, studentID).Scan(&ownerID, &joined)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return service.ErrEventNotFound
	case err != nil:
		return fmt.Errorf("check event member chat access: %w", err)
	case !strings.EqualFold(ownerID, authorID):
		return service.ErrForbidden
	case !joined:
		return service.ErrEventNotFound
	default:
		return nil
	}
}
