package service

import (
	"context"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func (s *Service) ListNotifications(ctx context.Context, request ListRequest) (NotificationPage, error) {
	if !domain.ValidID(request.UserID) {
		return NotificationPage{}, domain.ValidationError{Field: "userId"}
	}
	limit := request.Limit
	switch {
	case limit < 0 || limit > maxLimit:
		return NotificationPage{}, domain.ValidationError{Field: "limit"}
	case limit == 0:
		limit = defaultLimit
	}
	after, err := decodeCursor(request.Cursor)
	if err != nil {
		return NotificationPage{}, err
	}

	items, unreadCount, err := s.repo.ListNotifications(ctx, ListQuery{
		ReceiverID: request.UserID, UnreadOnly: request.UnreadOnly, After: after, Limit: limit + 1,
	})
	if err != nil {
		return NotificationPage{}, fmt.Errorf("list notifications: %w", err)
	}
	if items == nil {
		items = []domain.Notification{}
	}
	if len(items) <= limit {
		return NotificationPage{UnreadCount: unreadCount, Items: items}, nil
	}

	last := items[limit-1]
	next := encodeCursor(ListPosition{CreatedAt: last.CreatedAt, ID: last.ID})
	return NotificationPage{UnreadCount: unreadCount, Items: items[:limit], NextCursor: &next}, nil
}
