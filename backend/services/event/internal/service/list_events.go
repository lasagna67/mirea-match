package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

type Relation string

const (
	RelationCreated Relation = "created"
	RelationJoined  Relation = "joined"
)

type ListRequest struct {
	UserID   string
	Relation Relation
	TagIDs   []string
	DateFrom string
	DateTo   string
	Cursor   string
	Limit    int
}

type ListQuery struct {
	UserID   string
	Relation Relation
	DateFrom string
	DateTo   string
	After    Position
	Limit    int
}

type Position struct {
	Date    string
	EventID string
}

type EventCard struct {
	ID          string
	Title       string
	Summary     string
	Date        string
	AuthorID    string
	AuthorName  string
	MemberCount int32
	Joined      bool
}

type EventPage struct {
	Items      []EventCard
	NextCursor *string
}

var (
	ErrInvalidQuery    = errors.New("invalid event list query")
	ErrTagsUnavailable = errors.New("event tag filtering is unavailable")
)

func (s *EventService) ListEvents(ctx context.Context, request ListRequest) (EventPage, error) {
	if !uuidPattern.MatchString(request.UserID) {
		return EventPage{}, ErrIdentityRequired
	}
	if request.Relation != "" && request.Relation != RelationCreated && request.Relation != RelationJoined ||
		!optionalDate(request.DateFrom) || !optionalDate(request.DateTo) ||
		request.DateFrom != "" && request.DateTo != "" && request.DateFrom >= request.DateTo ||
		request.Limit < 0 || request.Limit > 100 {
		return EventPage{}, ErrInvalidQuery
	}
	after, err := decodeCursor(request.Cursor)
	if err != nil {
		return EventPage{}, err
	}
	if len(request.TagIDs) != 0 {
		return EventPage{}, ErrTagsUnavailable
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

func optionalDate(date string) bool {
	if date == "" {
		return true
	}
	_, err := time.Parse(time.DateOnly, date)
	return err == nil && !strings.HasPrefix(date, "0000-")
}

func decodeCursor(cursor string) (Position, error) {
	if cursor == "" {
		return Position{}, nil
	}
	const cursorSize = len("2006-01-02/00000000-0000-0000-0000-000000000000")
	if len(cursor) != base64.RawURLEncoding.EncodedLen(cursorSize) {
		return Position{}, ErrInvalidQuery
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return Position{}, ErrInvalidQuery
	}
	date, id, found := strings.Cut(string(raw), "/")
	if !found || date == "" || !optionalDate(date) || !uuidPattern.MatchString(id) {
		return Position{}, ErrInvalidQuery
	}
	return Position{Date: date, EventID: id}, nil
}
