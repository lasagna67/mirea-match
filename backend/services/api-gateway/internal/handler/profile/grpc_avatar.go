package profile

import (
	"context"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
)

func (b grpcProfile) CreateAvatarUploadURL(ctx context.Context, userID string, sizeBytes int64) (AvatarUploadURL, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.GenerateAvatarUploadURL(ctx, &profilev1.GenerateAvatarUploadURLRequest{
		UserId: userID, FileSize: sizeBytes, MaxSize: maxAvatarSize,
	})
	if err != nil {
		return AvatarUploadURL{}, err
	}
	return AvatarUploadURL{UploadURL: response.GetUploadUrl(), ObjectKey: response.GetObjectKey()}, nil
}

func (b grpcProfile) ConfirmAvatarUpload(ctx context.Context, userID, objectKey string) error {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	_, err := b.client.UploadAvatar(ctx, &profilev1.UploadAvatarRequest{UserId: userID, ObjectKey: objectKey})
	return err
}

func (b grpcProfile) RemoveAvatar(ctx context.Context, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	_, err := b.client.RemoveAvatar(ctx, &profilev1.RemoveAvatarRequest{UserId: userID})
	return err
}
