package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) CreateEvent(ctx context.Context, actor domain.Actor, input CreateInput, tagIDs []string) (domain.EventDetail, error) {
	if err := actor.RequireAdmin(); err != nil {
		return domain.EventDetail{}, err
	}
	if input.IdempotencyKey != nil && !domain.ValidIdempotencyKey(*input.IdempotencyKey) {
		return domain.EventDetail{}, domain.ErrInvalidQuery
	}
	if err := input.Validate(tagIDs); err != nil {
		return domain.EventDetail{}, err
	}
	params := CreateParams{
		EventDraft: input.EventDraft, AuthorID: actor.ID,
		IdempotencyKey: input.IdempotencyKey,
	}
	if input.IdempotencyKey != nil {
		// Keep the stored fingerprint compatible with requests created before this split.
		payload, err := json.Marshal(struct {
			Title, Description, Date string
			TagsPresent              bool
		}{input.Title, input.Description, input.Date, input.TagsPresent})
		if err != nil {
			return domain.EventDetail{}, fmt.Errorf("encode event creation payload: %w", err)
		}
		fingerprint := sha256.Sum256(payload)
		params.PayloadHash = fingerprint[:]
		// A stored response should be replayable even when Profile is unavailable.
		result, found, err := s.events.FindCreateResult(ctx, actor.ID, *input.IdempotencyKey, params.PayloadHash)
		if err != nil || found {
			return result, err
		}
	}
	if s.organizerName == nil {
		return domain.EventDetail{}, errors.New("organizer profile lookup is unavailable")
	}
	name, err := s.organizerName(ctx, actor.ID)
	if err != nil {
		return domain.EventDetail{}, fmt.Errorf("resolve organizer name: %w", err)
	}
	if !domain.ValidDisplayName(name) {
		return domain.EventDetail{}, domain.ErrAuthorNameUnavailable
	}
	params.AuthorName = name
	return s.events.CreateEvent(ctx, params)
}

func (s *Service) UpdateEvent(ctx context.Context, actor domain.Actor, eventID string, changes domain.EventChanges, tagIDs []string) (domain.EventDetail, error) {
	if err := actor.RequireAdmin(); err != nil {
		return domain.EventDetail{}, err
	}
	if !domain.ValidID(eventID) {
		return domain.EventDetail{}, domain.ErrEventNotFound
	}
	if err := changes.Validate(tagIDs); err != nil {
		return domain.EventDetail{}, err
	}
	return s.events.UpdateEvent(ctx, actor.ID, eventID, changes)
}
