package handler

import (
	"context"
	"testing"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGenerateAvatarUploadURL(t *testing.T) {
	called := false
	h := NewHandler(mediaServiceStub{upload: func(id string, size, limit int64) (string, string, error) {
		called = true
		if id != userID || size != 10 || limit != 20 {
			t.Fatalf("unexpected upload parameters: %s, %d, %d", id, size, limit)
		}
		return "avatar-key", "upload-url", nil
	}})

	_, err := h.GenerateAvatarUploadURL(t.Context(), &pb.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: 21, MaxSize: 20,
	})
	if status.Code(err) != codes.InvalidArgument || called {
		t.Fatalf("oversized upload reached service or returned the wrong status: %v", err)
	}

	got, err := h.GenerateAvatarUploadURL(t.Context(), &pb.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: 10, MaxSize: 20,
	})
	if err != nil || !called || got.GetObjectKey() != "avatar-key" || got.GetUploadUrl() != "upload-url" {
		t.Fatalf("unexpected upload response: %v, %v", got, err)
	}
}

type mediaServiceStub struct {
	service.Service
	upload func(string, int64, int64) (string, string, error)
}

func (s mediaServiceStub) GenerateAvatarUploadURL(_ context.Context, id string, size, limit int64) (string, string, error) {
	return s.upload(id, size, limit)
}
