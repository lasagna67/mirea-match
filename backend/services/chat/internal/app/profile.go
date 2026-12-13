package app

import (
	"context"
	"errors"
	"strings"
	"time"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
)

type profileClient struct {
	client profilev1.ProfileServiceClient
}

// VisibleProfiles indexes the batch by ID because Profile omits hidden users.
func (p profileClient) VisibleProfiles(ctx context.Context, viewerID string, ids []string) (map[string]dto.Participant, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := p.client.BatchGetPublicProfiles(ctx, &profilev1.BatchGetPublicProfilesRequest{
		ViewerId: viewerID, UserIds: ids,
	})
	if err != nil {
		return nil, err
	}
	if response == nil {
		return nil, errors.New("missing profile batch")
	}
	visible := make(map[string]dto.Participant, len(response.Profiles))
	for _, profile := range response.Profiles {
		id := strings.ToLower(profile.GetUserId())
		if _, duplicate := visible[id]; duplicate || id == "" || strings.TrimSpace(profile.GetDisplayName()) == "" {
			return nil, errors.New("invalid participant profile")
		}
		visible[id] = dto.Participant{UserID: id, DisplayName: profile.GetDisplayName(), AvatarURL: profile.AvatarUrl}
	}
	return visible, nil
}
