package profile

import (
	"context"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
)

func (b grpcProfile) CreateResumeUploadURL(ctx context.Context, userID string, sizeBytes int64) (AvatarUploadURL, error) {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	response, err := b.client.GenerateResumeUploadURL(ctx, &profilev1.GenerateResumeUploadURLRequest{
		UserId: userID, FileSize: sizeBytes, MaxSize: maxResumeSize,
	})
	if err != nil {
		return AvatarUploadURL{}, err
	}
	return AvatarUploadURL{UploadURL: response.GetUploadUrl(), ObjectKey: response.GetObjectKey()}, nil
}

func (b grpcProfile) ConfirmResumeUpload(ctx context.Context, userID, objectKey string) error {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	_, err := b.client.UploadResume(ctx, &profilev1.UploadResumeRequest{UserId: userID, ObjectKey: objectKey})
	return err
}

func (b grpcProfile) RemoveResume(ctx context.Context, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, profileRPCTimeout)
	defer cancel()
	_, err := b.client.RemoveResume(ctx, &profilev1.RemoveResumeRequest{UserId: userID})
	return err
}
