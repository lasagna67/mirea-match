package service

import (
	"context"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

type ProfileProvider interface {
	ResolveTags(ctx context.Context, userID, eventID string, ids []string) ([]domain.Tag, error)
	ValidateTags(ctx context.Context, userID, eventID string, ids []string) error
	OrganizerName(ctx context.Context, userID string) (string, error)
	// VisibleProfiles returns only the public projections this viewer may see.
	VisibleProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfile, error)
}

type PublicProfile struct {
	DisplayName string
	AvatarURL   *string
}

func (s *Service) resolveOrganizerName(ctx context.Context, authorID string) (string, error) {
	if s.profiles == nil {
		return "", ErrProfilesUnavailable
	}
	name, err := s.profiles.OrganizerName(ctx, authorID)
	if err != nil {
		return "", fmt.Errorf("resolve organizer name: %w", err)
	}
	if !domain.ValidDisplayName(name) {
		return "", domain.ErrAuthorNameUnavailable
	}
	return name, nil
}

func (s *Service) fillTags(ctx context.Context, userID string, event *domain.EventCard) error {
	if len(event.TagIDs) == 0 {
		return nil
	}
	if s.profiles == nil {
		return ErrProfilesUnavailable
	}
	tags, err := s.profiles.ResolveTags(ctx, userID, event.ID, event.TagIDs)
	if err != nil {
		return err
	}
	event.Tags = tags
	return nil
}
