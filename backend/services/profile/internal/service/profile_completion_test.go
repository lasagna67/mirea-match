package service

import (
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
)

func TestOwnProfileCompletion(t *testing.T) {
	bothTypes := []dto.TagType{dto.TagInterest, dto.TagSkill}
	for _, tt := range []struct {
		name        string
		photos      int
		bio         *string
		globalTypes []dto.TagType
		want        string
	}{
		{"one photo and both tag types", 1, new("Looking for a team"), bothTypes, "COMPLETE"},
		{"three photos and both tag types", 3, new("Looking for a team"), bothTypes, "COMPLETE"},
		{"without photos", 0, new("Looking for a team"), bothTypes, "INCOMPLETE"},
		{"too many photos", 4, new("Looking for a team"), bothTypes, "INCOMPLETE"},
		{"without bio", 1, nil, bothTypes, "INCOMPLETE"},
		{"whitespace bio", 1, new("   \t\n"), bothTypes, "INCOMPLETE"},
		{"without global skill", 1, new("Looking for a team"), []dto.TagType{dto.TagInterest}, "INCOMPLETE"},
		{"without global interest", 1, new("Looking for a team"), []dto.TagType{dto.TagSkill}, "INCOMPLETE"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			photos := make([]dto.ProfilePhoto, tt.photos)
			for i := range photos {
				photos[i] = dto.ProfilePhoto{Position: i + 1, ImageLink: "/avatars/profile.png"}
			}
			const userID = "owner"
			svc := NewService(profileReaderStub{profile: dto.Profile{
				UserID: userID, Description: tt.bio, Photos: photos,
				TagIDs: []string{"interest", "skill"}, GlobalTagTypes: tt.globalTypes,
			}})
			ctx := t.Context()
			got, err := svc.GetOwnProfile(ctx, userID)
			if err != nil || got.State != tt.want {
				t.Fatalf("GET state = %q, error = %v; want %q", got.State, err, tt.want)
			}
			got, _, err = svc.ReplaceOwnProfile(ctx, userID, dto.Changes{})
			if err != nil || got.State != tt.want {
				t.Fatalf("PUT state = %q, error = %v; want %q", got.State, err, tt.want)
			}
			got, err = svc.UpdateOwnProfile(ctx, userID, dto.Changes{})
			if err != nil || got.State != tt.want {
				t.Fatalf("PATCH state = %q, error = %v; want %q", got.State, err, tt.want)
			}
		})
	}
}
