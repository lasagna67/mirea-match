package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

// Hold the event row against date changes and deletion until the membership write completes.
const activeTarget = `
WITH target AS (
    SELECT e.id, e.author_id FROM events e
    WHERE e.id = $2::text::uuid AND ` + activeEvent + `
    FOR SHARE
)
`

// Check the conflicting row's current status even when a rejection commits during the join.
const joinEvent = activeTarget + `
, membership AS (
    INSERT INTO event_members AS m (event_id, user_id)
    SELECT id, $1::text::uuid FROM target
    ON CONFLICT (event_id, user_id) DO UPDATE SET status = m.status
    WHERE m.status = 'JOINED'
    RETURNING 1
)
SELECT EXISTS (SELECT 1 FROM membership) FROM target
`

const leaveEvent = activeTarget + `
, membership AS (
    DELETE FROM event_members m USING target
    WHERE m.event_id = target.id AND m.user_id = $1::text::uuid
      AND m.status = 'JOINED'
)
SELECT EXISTS (SELECT 1 FROM target)
`

const rejectEventMember = activeTarget + `
, membership AS (
    UPDATE event_members m SET status = 'REJECTED' FROM target
    WHERE m.event_id = target.id AND m.user_id = $1::text::uuid
      AND target.author_id = $3::text::uuid AND m.status = 'JOINED'
)
SELECT author_id = $3::text::uuid FROM target
`

func (r *Events) JoinEvent(ctx context.Context, userID, eventID string) error {
	var joined bool
	err := r.pool.QueryRow(ctx, joinEvent, userID, eventID).Scan(&joined)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrEventNotFound
	case err != nil:
		return storageError("join event", err)
	case !joined:
		return domain.ErrMemberRejected
	default:
		return nil
	}
}

func (r *Events) LeaveEvent(ctx context.Context, userID, eventID string) error {
	var active bool
	if err := r.pool.QueryRow(ctx, leaveEvent, userID, eventID).Scan(&active); err != nil {
		return storageError("leave event", err)
	}
	if !active {
		return domain.ErrEventNotFound
	}
	return nil
}

func (r *Events) RejectEventMember(ctx context.Context, authorID, eventID, studentID string) error {
	var owned bool
	err := r.pool.QueryRow(ctx, rejectEventMember, studentID, eventID, authorID).Scan(&owned)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrEventNotFound
	case err != nil:
		return storageError("reject event member", err)
	case !owned:
		return domain.ErrForbidden
	default:
		return nil
	}
}

const listMemberships = `
SELECT m.id::text, m.user_id::text, m.created_at
FROM events e
LEFT JOIN LATERAL (
    SELECT id, user_id, created_at
    FROM event_members
    WHERE event_id = e.id AND status = 'JOINED'
      AND user_id IS DISTINCT FROM nullif($5::text,'')::uuid
      AND ($2::timestamptz IS NULL OR (created_at, id) > ($2::timestamptz, nullif($3, '')::uuid))
    ORDER BY created_at, id
    LIMIT $4
) m ON true
WHERE e.id = $1::text::uuid AND ` + activeEvent + `
ORDER BY m.created_at, m.id
`

func (r *Events) ListMemberships(ctx context.Context, eventID string, query service.MemberQuery) ([]domain.Membership, error) {
	var joined *time.Time
	if !query.After.JoinedAt.IsZero() {
		joined = &query.After.JoinedAt
	}
	rows, err := r.pool.Query(ctx, listMemberships, eventID, joined, query.After.ID, query.Limit, query.ExcludeUserID)
	if err != nil {
		return nil, storageError("query event members", err)
	}
	defer rows.Close()
	var memberships []domain.Membership
	found := false
	for rows.Next() {
		found = true
		var id, userID *string
		var at *time.Time
		if err := rows.Scan(&id, &userID, &at); err != nil {
			return nil, storageError("scan event member", err)
		}
		if id != nil {
			memberships = append(memberships, domain.Membership{ID: *id, UserID: *userID, JoinedAt: *at})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("read event members", err)
	}
	if !found {
		return nil, domain.ErrEventNotFound
	}
	return memberships, nil
}

const getMemberChatState = `
SELECT e.author_id::text, EXISTS (
    SELECT 1 FROM event_members m WHERE m.event_id = e.id AND m.user_id = $2::text::uuid AND m.status = 'JOINED'
)
FROM events e WHERE e.id = $1::text::uuid AND ` + activeEvent

func (r *Events) GetMemberChatState(ctx context.Context, eventID, studentID string) (service.MemberChatState, error) {
	var state service.MemberChatState
	err := r.pool.QueryRow(ctx, getMemberChatState, eventID, studentID).Scan(&state.OwnerID, &state.Joined)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return service.MemberChatState{}, domain.ErrEventNotFound
	case err != nil:
		return service.MemberChatState{}, storageError("check event member chat access", err)
	default:
		return state, nil
	}
}
