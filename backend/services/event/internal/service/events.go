package service

import (
	"context"
	"errors"
	"regexp"
)

type EventDetail struct {
	EventCard
	Description string
}

type EventStore interface {
	ListEvents(ctx context.Context, query ListQuery) ([]EventCard, error)
	GetEvent(ctx context.Context, userID, eventID string) (EventDetail, error)
	JoinEvent(ctx context.Context, userID, eventID string) error
	LeaveEvent(ctx context.Context, userID, eventID string) error
	CreateEvent(ctx context.Context, input CreateInput) (EventDetail, error)
	UpdateEvent(ctx context.Context, authorID, eventID string, input UpdateInput) (EventDetail, error)
	ListMemberRecords(ctx context.Context, eventID string, query MemberQuery) ([]MemberRecord, error)
	CheckMemberChat(ctx context.Context, authorID, eventID, studentID string) error
}

type EventService struct {
	events   EventStore
	profiles MemberProfiles
}

var (
	ErrIdentityRequired = errors.New("verified user ID is required")
	ErrEventNotFound    = errors.New("event not found")
	ErrForbidden        = errors.New("operation forbidden")
	ErrConflict         = errors.New("idempotency key already used for a different payload")
	uuidPattern         = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func NewEventService(events EventStore, profiles MemberProfiles) *EventService {
	return &EventService{events: events, profiles: profiles}
}

func (s *EventService) GetEvent(ctx context.Context, userID, eventID string) (EventDetail, error) {
	if err := validateEventIDs(userID, eventID); err != nil {
		return EventDetail{}, err
	}
	return s.events.GetEvent(ctx, userID, eventID)
}

func (s *EventService) JoinEvent(ctx context.Context, userID, eventID string) error {
	if err := validateEventIDs(userID, eventID); err != nil {
		return err
	}
	return s.events.JoinEvent(ctx, userID, eventID)
}

func (s *EventService) LeaveEvent(ctx context.Context, userID, eventID string) error {
	if err := validateEventIDs(userID, eventID); err != nil {
		return err
	}
	return s.events.LeaveEvent(ctx, userID, eventID)
}

func validateEventIDs(userID, eventID string) error {
	if !uuidPattern.MatchString(userID) {
		return ErrIdentityRequired
	}
	if !uuidPattern.MatchString(eventID) {
		return ErrEventNotFound
	}
	return nil
}
