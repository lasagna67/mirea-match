package service

import (
	"context"
	"slices"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) GetEvent(ctx context.Context, userID, eventID string) (domain.EventDetail, error) {
	if err := validateEventIDs(userID, eventID); err != nil {
		return domain.EventDetail{}, err
	}
	event, err := s.events.GetEvent(ctx, userID, eventID)
	if err != nil {
		return domain.EventDetail{}, err
	}
	if err := s.fillTags(ctx, userID, &event.EventCard); err != nil {
		return domain.EventDetail{}, err
	}
	return event, nil
}

func (s *Service) JoinEvent(ctx context.Context, actor domain.Actor, eventID string) error {
	userID := actor.ID
	if err := validateEventIDs(userID, eventID); err != nil {
		return err
	}
	if !slices.Contains(actor.Roles, "STUDENT") {
		return domain.ErrForbidden
	}
	return s.events.JoinEvent(ctx, userID, eventID)
}

func (s *Service) LeaveEvent(ctx context.Context, actor domain.Actor, eventID string) error {
	userID := actor.ID
	if err := validateEventIDs(userID, eventID); err != nil {
		return err
	}
	if !slices.Contains(actor.Roles, "STUDENT") {
		return domain.ErrForbidden
	}
	return s.events.LeaveEvent(ctx, userID, eventID)
}

func (s *Service) RejectEventMember(ctx context.Context, actor domain.Actor, eventID, studentID string) error {
	if !domain.ValidID(actor.ID) {
		return domain.ErrIdentityRequired
	}
	if !slices.Contains(actor.Roles, "TEACHER") {
		return domain.ErrForbidden
	}
	if !domain.ValidID(eventID) || !domain.ValidID(studentID) {
		return domain.ErrInvalidRequest
	}
	return s.events.RejectEventMember(ctx, actor.ID, eventID, studentID)
}

func validateEventIDs(userID, eventID string) error {
	if !domain.ValidID(userID) {
		return domain.ErrIdentityRequired
	}
	if !domain.ValidID(eventID) {
		return domain.ErrEventNotFound
	}
	return nil
}
