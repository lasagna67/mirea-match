package profile

import (
	"context"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (b grpcProfile) CreatePhotoUploadURL(ctx context.Context, userID string, position int, sizeBytes int64) (AvatarUploadURL, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.GeneratePhotoUploadURL(ctx, &profilev1.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: sizeBytes, MaxSize: maxAvatarSize, Position: new(int32(position)),
	})
	if err != nil {
		return AvatarUploadURL{}, err
	}
	return AvatarUploadURL{UploadURL: response.GetUploadUrl(), ObjectKey: response.GetObjectKey()}, nil
}

func (b grpcProfile) ConfirmPhotoUpload(ctx context.Context, userID string, position int, objectKey string) error {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	_, err := b.client.UploadAvatar(ctx, &profilev1.UploadAvatarRequest{
		UserId: userID, ObjectKey: objectKey, Position: new(int32(position)),
	})
	return err
}

func (b grpcProfile) RemovePhoto(ctx context.Context, userID string, position int) error {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	_, err := b.client.RemoveAvatar(ctx, &profilev1.RemoveAvatarRequest{UserId: userID, Position: new(int32(position))})
	return err
}

func fromGRPCPhotos(items []*profilev1.ProfilePhoto) ([]Photo, error) {
	if len(items) > maxPhotoPosition {
		return nil, status.Error(codes.Internal, "Profile returned too many photos")
	}
	photos := make([]Photo, 0, len(items))
	for i, item := range items {
		if !httpinput.IsUUID(item.GetId()) || item.GetUrl() == "" || int(item.GetPosition()) != i+1 {
			return nil, status.Error(codes.Internal, "Profile returned an invalid photo")
		}
		photos = append(photos, Photo{ID: item.GetId(), URL: item.GetUrl(), Position: int(item.GetPosition())})
	}
	return photos, nil
}
