package service

import (
	"context"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) ListEvents(ctx context.Context, request ListRequest) (EventPage, error) {
	if !domain.ValidID(request.UserID) {
		return EventPage{}, domain.ErrIdentityRequired
	}
	switch request.Relation {
	case "", RelationCreated, RelationJoined:
	default:
		return EventPage{}, domain.ErrInvalidRequest
	}
	if !validDateRange(request.DateFrom, request.DateTo) {
		return EventPage{}, domain.ErrInvalidRequest
	}
	limit, err := pageSize(request.Limit)
	if err != nil {
		return EventPage{}, err
	}
	after, err := decodeCursor(request.Cursor)
	if err != nil {
		return EventPage{}, err
	}
	if !domain.ValidTagIDs(request.TagIDs, 20) {
		return EventPage{}, domain.ErrInvalidRequest
	}
	items, err := s.events.ListEvents(ctx, ListQuery{
		TagIDs: request.TagIDs, UserID: request.UserID, Relation: request.Relation, DateFrom: request.DateFrom,
		DateTo: request.DateTo, After: after, Limit: limit + 1,
	})
	if err != nil {
		return EventPage{}, err
	}
	visible := len(items)
	if visible > limit {
		visible = limit
	}
	for i := 0; i < visible; i++ {
		if err := s.fillTags(ctx, request.UserID, &items[i]); err != nil {
			return EventPage{}, err
		}
	}
	if len(items) <= limit {
		return EventPage{Items: items}, nil
	}
	next := encodeCursor(items[limit-1])
	return EventPage{Items: items[:limit], NextCursor: &next}, nil
}

// DateTo is exclusive. Either end of the range may be omitted.
func validDateRange(from, to string) bool {
	if from != "" && !domain.ValidDate(from) || to != "" && !domain.ValidDate(to) {
		return false
	}
	return from == "" || to == "" || from < to
}
