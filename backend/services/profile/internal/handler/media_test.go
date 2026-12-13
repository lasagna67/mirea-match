package handler

import (
	"context"
	"testing"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGeneratePhotoUploadURLForAvatar(t *testing.T) {
	called := false
	h := NewHandler(mediaServiceStub{upload: func(id string, size, limit int64) (string, string, error) {
		called = true
		if id != userID || size != 10 || limit != 20 {
			t.Fatalf("unexpected upload parameters: %s, %d, %d", id, size, limit)
		}
		return "avatar-key", "upload-url", nil
	}})

	_, err := h.GeneratePhotoUploadURL(t.Context(), &pb.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: 21, MaxSize: 20,
	})
	if status.Code(err) != codes.InvalidArgument || called {
		t.Fatalf("oversized upload reached service or returned the wrong status: %v", err)
	}

	got, err := h.GeneratePhotoUploadURL(t.Context(), &pb.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: 10, MaxSize: 20,
	})
	if err != nil || !called || got.GetObjectKey() != "avatar-key" || got.GetUploadUrl() != "upload-url" {
		t.Fatalf("unexpected upload response: %v, %v", got, err)
	}
}

func TestAvatarRPCsDispatchPhotoPosition(t *testing.T) {
	h := NewHandler(mediaServiceStub{photoError: profileerrors.ErrInvalidPhotoFormat})
	position := new(int32(2))
	got, err := h.GeneratePhotoUploadURL(t.Context(), &pb.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: 10, Position: position,
	})
	if err != nil || got.GetObjectKey() != "photo-key" {
		t.Fatalf("photo upload grant: %v, %v", got, err)
	}
	_, err = h.UploadAvatar(t.Context(), &pb.UploadAvatarRequest{UserId: userID, Position: position, ObjectKey: "photo-key"})
	if status.Code(err) != codes.InvalidArgument || len(status.Convert(err).Details()) != 1 {
		t.Fatalf("confirmation should return a field violation: %v", err)
	}
	if _, err := h.RemoveAvatar(t.Context(), &pb.RemoveAvatarRequest{UserId: userID, Position: position}); err != nil {
		t.Fatalf("delete photo: %v", err)
	}
}

type mediaServiceStub struct {
	service.Service
	upload     func(string, int64, int64) (string, string, error)
	photoError error
}

func (s mediaServiceStub) GeneratePhotoUploadURL(_ context.Context, id string, position int, size int64) (string, string, error) {
	if id != userID || position != 2 || size != 10 {
		return "", "", status.Error(codes.Internal, "unexpected profile photo parameters")
	}
	return "photo-key", "upload-url", nil
}

func (s mediaServiceStub) UploadPhoto(_ context.Context, id string, position int, key string) error {
	if id != userID || position != 2 || key != "photo-key" {
		return status.Error(codes.Internal, "unexpected profile photo confirmation")
	}
	return s.photoError
}

func (s mediaServiceStub) RemovePhoto(_ context.Context, id string, position int) error {
	if id != userID || position != 2 {
		return status.Error(codes.Internal, "unexpected profile photo removal")
	}
	return nil
}

func (s mediaServiceStub) GenerateAvatarUploadURL(_ context.Context, id string, size, limit int64) (string, string, error) {
	return s.upload(id, size, limit)
}
