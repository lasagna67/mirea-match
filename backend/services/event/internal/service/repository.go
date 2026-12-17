package service

import (
	"context"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

type Repository interface {
	ListEvents(ctx context.Context, query ListQuery) ([]domain.EventCard, error)
	GetEvent(ctx context.Context, userID, eventID string) (domain.EventDetail, error)
	JoinEvent(ctx context.Context, userID, eventID string) error
	LeaveEvent(ctx context.Context, userID, eventID string) error
	RejectEventMember(ctx context.Context, authorID, eventID, studentID string) error
	FindCreateResult(ctx context.Context, authorID, key string, payloadHash []byte) (domain.EventDetail, bool, error)
	CreateEvent(ctx context.Context, params CreateParams) (domain.EventDetail, error)
	DeleteEvent(ctx context.Context, authorID, eventID string) error
	UpdateEvent(ctx context.Context, authorID, eventID string, changes domain.EventChanges) (domain.EventDetail, error)
	ListMemberships(ctx context.Context, eventID string, query MemberQuery) ([]domain.Membership, error)
	GetMemberChatState(ctx context.Context, eventID, studentID string) (MemberChatState, error)
}

type ListQuery struct {
	TagIDs   []string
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

type CreateParams struct {
	domain.EventDraft
	AuthorID       string
	AuthorName     string
	IdempotencyKey *string
	PayloadHash    []byte
}

type MemberPosition struct {
	ID       string
	JoinedAt time.Time
}

type MemberQuery struct {
	ExcludeUserID string
	After         MemberPosition
	Limit         int
}

type MemberChatState struct {
	OwnerID string
	Joined  bool
}
