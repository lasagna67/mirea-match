package service

import (
	"context"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) GetEvent(ctx context.Context, userID, eventID string) (domain.EventDetail, error) {
	if err := validateEventIDs(userID, eventID); err != nil {
		return domain.EventDetail{}, err
	}
	return s.events.GetEvent(ctx, userID, eventID)
}

func (s *Service) JoinEvent(ctx context.Context, userID, eventID string) error {
	if err := validateEventIDs(userID, eventID); err != nil {
		return err
	}
	return s.events.JoinEvent(ctx, userID, eventID)
}

func (s *Service) LeaveEvent(ctx context.Context, userID, eventID string) error {
	if err := validateEventIDs(userID, eventID); err != nil {
		return err
	}
	return s.events.LeaveEvent(ctx, userID, eventID)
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
