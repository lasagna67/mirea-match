package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
)

func TestBatchGetPublicProfiles(t *testing.T) {
	avatar := "https://example.test/avatar.jpg"
	previews := []dto.Profile{
		{UserID: "viewer", FirstName: " Owner ", Privacy: dto.Privacy{ProfileAccess: "MATCHES_ONLY"}},
		{UserID: "linked", FirstName: " Anna ", LastName: " Petrova ", AvatarLink: &avatar, Privacy: dto.Privacy{ProfileAccess: "LINKS"}},
		{UserID: "private", FirstName: "Private", Privacy: dto.Privacy{ProfileAccess: "MATCHES_ONLY"}},
		{UserID: "matched", FirstName: "Matched", Privacy: dto.Privacy{ProfileAccess: "MATCHES_ONLY"}},
		{UserID: "unknown-match", FirstName: "Unknown", Privacy: dto.Privacy{ProfileAccess: "MATCHES_ONLY"}},
		{UserID: "no-name", FirstName: " ", Privacy: dto.Privacy{ProfileAccess: "LINKS"}},
	}
	repository := profileReaderStub{previews: previews}
	requested := []string{"viewer", "linked", "missing", "private", "matched", "unknown-match", "no-name"}
	want := []dto.PublicProfilePreview{
		{UserID: "viewer", DisplayName: "Owner"},
		{UserID: "linked", DisplayName: "Anna Petrova", AvatarURL: &avatar},
		{UserID: "matched", DisplayName: "Matched"},
	}
	withMatchCheck := NewServiceWithMatchChecker(repository, func(_ context.Context, viewerID, profileUserID string) (bool, error) {
		if viewerID != "viewer" || profileUserID == "unknown-match" {
			return false, errors.New("match lookup unavailable")
		}
		return profileUserID == "matched", nil
	})

	got, err := withMatchCheck.BatchGetPublicProfiles(t.Context(), "viewer", requested)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("BatchGetPublicProfiles() = %+v, %v; want %+v", got, err, want)
	}
	got, err = NewService(repository).BatchGetPublicProfiles(t.Context(), "viewer", requested)
	if err != nil || !slices.Equal(got, want[:2]) {
		t.Fatalf("BatchGetPublicProfiles() without match checks = %+v, %v; want %+v", got, err, want[:2])
	}
}
