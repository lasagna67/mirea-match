package service

import (
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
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

type EventPage struct {
	Items      []domain.EventCard
	NextCursor *string
}

type CreateInput struct {
	domain.EventDraft
	IdempotencyKey *string
}

func (input CreateInput) Validate() error {
	if input.IdempotencyKey != nil && !domain.ValidIdempotencyKey(*input.IdempotencyKey) {
		return domain.ErrInvalidRequest
	}
	return input.EventDraft.Validate()
}

type Member struct {
	UserID   string
	Profile  PublicProfile
	JoinedAt time.Time
}

type MemberPage struct {
	Items      []Member
	NextCursor *string
}
