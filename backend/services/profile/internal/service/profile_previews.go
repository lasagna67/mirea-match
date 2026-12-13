package service

import (
	"context"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func (s *ProfileService) BatchGetPublicProfiles(ctx context.Context, viewerID string, userIDs []string) ([]dto.PublicProfilePreview, error) {
	if viewerID == "" {
		return nil, profileerrors.ErrViewerRequired
	}
	if len(userIDs) == 0 {
		return []dto.PublicProfilePreview{}, nil
	}
	profiles, err := s.repository.GetProfilePreviews(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}

	previews := make([]dto.PublicProfilePreview, 0, len(profiles))
	for _, profile := range profiles {
		if _, err := s.checkPublicAccess(ctx, viewerID, profile); err != nil {
			continue
		}
		name := profileDisplayName(profile)
		if name == "" {
			continue
		}
		// A failed avatar lookup should still leave a usable name and user ID.
		avatar, _ := s.avatarURL(ctx, profile.UserID, profile.AvatarLink)
		previews = append(previews, dto.PublicProfilePreview{UserID: profile.UserID, DisplayName: name, AvatarURL: avatar})
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return previews, nil
}

func profileDisplayName(profile dto.Profile) string {
	return strings.TrimSpace(strings.TrimSpace(profile.FirstName) + " " + strings.TrimSpace(profile.LastName))
}
