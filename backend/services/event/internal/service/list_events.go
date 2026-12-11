package service

import (
	"context"
	"encoding/base64"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) ListEvents(ctx context.Context, request ListRequest) (EventPage, error) {
	if !domain.ValidID(request.UserID) {
		return EventPage{}, domain.ErrIdentityRequired
	}
	if request.Relation != "" && request.Relation != RelationCreated && request.Relation != RelationJoined ||
		request.DateFrom != "" && !domain.ValidDate(request.DateFrom) ||
		request.DateTo != "" && !domain.ValidDate(request.DateTo) ||
		request.DateFrom != "" && request.DateTo != "" && request.DateFrom >= request.DateTo ||
		request.Limit < 0 || request.Limit > 100 {
		return EventPage{}, domain.ErrInvalidQuery
	}
	after, err := decodeCursor(request.Cursor)
	if err != nil {
		return EventPage{}, err
	}
	if len(request.TagIDs) != 0 {
		return EventPage{}, domain.ErrTagsUnavailable
	}
	limit := request.Limit
	if limit == 0 {
		limit = 20
	}
	items, err := s.events.ListEvents(ctx, ListQuery{
		UserID: request.UserID, Relation: request.Relation, DateFrom: request.DateFrom,
		DateTo: request.DateTo, After: after, Limit: limit + 1,
	})
	if err != nil {
		return EventPage{}, err
	}
	if len(items) <= limit {
		return EventPage{Items: items}, nil
	}
	last := items[limit-1]
	next := base64.RawURLEncoding.EncodeToString([]byte(last.Date + "/" + last.ID))
	return EventPage{Items: items[:limit], NextCursor: &next}, nil
}
