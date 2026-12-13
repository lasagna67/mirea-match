package handler

import (
	"context"
	"slices"
	"testing"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestBatchGetPublicProfilesRPC(t *testing.T) {
	const otherID = "00000000-0000-0000-0000-000000000002"
	avatar := "https://example.test/avatar.jpg"
	server := NewHandler(profilePreviewServiceStub{
		lookup: func(_ context.Context, viewerID string, ids []string) ([]dto.PublicProfilePreview, error) {
			if viewerID != userID || !slices.Equal(ids, []string{userID, otherID}) {
				t.Fatalf("unexpected batch: %q, %v", viewerID, ids)
			}
			return []dto.PublicProfilePreview{{UserID: otherID, DisplayName: "Anna Petrova", AvatarURL: &avatar}}, nil
		},
	})
	got, err := server.BatchGetPublicProfiles(t.Context(), &pb.BatchGetPublicProfilesRequest{
		ViewerId: userID, UserIds: []string{userID, otherID},
	})
	if err != nil || len(got.GetProfiles()) != 1 {
		t.Fatalf("unexpected batch response: %v, %v", got, err)
	}
	profile := got.GetProfiles()[0]
	if profile.GetUserId() != otherID || profile.GetDisplayName() != "Anna Petrova" || profile.GetAvatarUrl() != avatar {
		t.Fatalf("unexpected profile: %v", profile)
	}
}

func TestBatchGetPublicProfilesRPCValidation(t *testing.T) {
	server := NewHandler(nil)
	for _, tt := range []struct {
		viewerID string
		userIDs  []string
		want     codes.Code
	}{
		{viewerID: "", want: codes.Unauthenticated},
		{viewerID: "invalid", want: codes.InvalidArgument},
		{viewerID: userID, userIDs: []string{"invalid"}, want: codes.InvalidArgument},
		{viewerID: userID, userIDs: slices.Repeat([]string{userID}, 101), want: codes.InvalidArgument},
	} {
		_, err := server.BatchGetPublicProfiles(t.Context(), &pb.BatchGetPublicProfilesRequest{ViewerId: tt.viewerID, UserIds: tt.userIDs})
		if status.Code(err) != tt.want {
			t.Errorf("unexpected validation error: %v, want %v", err, tt.want)
		}
	}
}

type profilePreviewServiceStub struct {
	service.Service
	lookup func(context.Context, string, []string) ([]dto.PublicProfilePreview, error)
}

func (s profilePreviewServiceStub) BatchGetPublicProfiles(ctx context.Context, viewerID string, userIDs []string) ([]dto.PublicProfilePreview, error) {
	return s.lookup(ctx, viewerID, userIDs)
}
