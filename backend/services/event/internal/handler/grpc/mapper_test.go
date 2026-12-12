package grpc

import (
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

func TestMemberPreviewOmitsUnknownVerification(t *testing.T) {
	avatar := "https://example.org/avatar"
	member := service.Member{
		UserID:  "00000000-0000-0000-0000-000000000001",
		Profile: service.PublicProfile{DisplayName: "Anna", AvatarURL: &avatar},
	}
	response := toMemberList(service.MemberPage{Items: []service.Member{member}})
	if len(response.Items) != 1 {
		t.Fatalf("got %d members, want 1", len(response.Items))
	}
	user := response.Items[0].GetUser()
	if user.GetUserId() != member.UserID || user.GetDisplayName() != member.Profile.DisplayName || user.GetAvatarUrl() != avatar {
		t.Fatalf("unexpected member preview: %v", user)
	}
	if user.UniversityVerified != nil {
		t.Fatal("unknown verification status must be omitted")
	}
}
