package service

import (
	"context"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) CreateEvent(ctx context.Context, actor domain.Actor, input CreateInput) (domain.EventDetail, error) {
	if err := actor.RequireOrganizer(); err != nil {
		return domain.EventDetail{}, err
	}
	if err := input.Validate(); err != nil {
		return domain.EventDetail{}, err
	}

	params := CreateParams{EventDraft: input.EventDraft, AuthorID: actor.ID}
	if key := input.IdempotencyKey; key != nil {
		hash, err := createFingerprint(input.EventDraft)
		if err != nil {
			return domain.EventDetail{}, err
		}
		// A stored response should be replayable even when Profile is unavailable.
		result, found, err := s.events.FindCreateResult(ctx, actor.ID, *key, hash)
		if err != nil || found {
			return result, err
		}
		params.IdempotencyKey = key
		params.PayloadHash = hash
	}

	if len(input.TagIDs) > 0 {
		if s.profiles == nil {
			return domain.EventDetail{}, ErrProfilesUnavailable
		}
		if err := s.profiles.ValidateTags(ctx, actor.ID, "", input.TagIDs); err != nil {
			return domain.EventDetail{}, err
		}
	}
	name, err := s.resolveOrganizerName(ctx, actor.ID)
	if err != nil {
		return domain.EventDetail{}, err
	}
	params.AuthorName = name
	return s.events.CreateEvent(ctx, params)
}

func (s *Service) UpdateEvent(ctx context.Context, actor domain.Actor, eventID string, changes domain.EventChanges) (domain.EventDetail, error) {
	if err := actor.RequireOrganizer(); err != nil {
		return domain.EventDetail{}, err
	}
	if !domain.ValidID(eventID) {
		return domain.EventDetail{}, domain.ErrEventNotFound
	}
	if err := changes.Validate(); err != nil {
		return domain.EventDetail{}, err
	}
	if len(changes.TagIDs) > 0 {
		if s.profiles == nil {
			return domain.EventDetail{}, ErrProfilesUnavailable
		}
		if err := s.profiles.ValidateTags(ctx, actor.ID, eventID, changes.TagIDs); err != nil {
			return domain.EventDetail{}, err
		}
	}
	return s.events.UpdateEvent(ctx, actor.ID, eventID, changes)
}

func (s *Service) DeleteEvent(ctx context.Context, actor domain.Actor, eventID string) error {
	if err := actor.RequireOrganizer(); err != nil {
		return err
	}
	if !domain.ValidID(eventID) {
		return domain.ErrEventNotFound
	}
	return s.events.DeleteEvent(ctx, actor.ID, eventID)
}
