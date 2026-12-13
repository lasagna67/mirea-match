package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

const (
	maxPhotoSize     = 10 * 1024 * 1024
	maxPhotoPosition = 3
	photoPrefixBytes = 512
	// Keep the upload available for confirmation retries after the signed PUT expires.
	photoCleanupDelay = 2 * minio.SignedURLTTL
)

func (s *ProfileService) GeneratePhotoUploadURL(ctx context.Context, userID string, position int, fileSize int64) (string, string, error) {
	if position < 1 || position > maxPhotoPosition {
		return "", "", profileerrors.ErrInvalidProfilePhoto
	}
	if fileSize < 1 || fileSize > maxPhotoSize {
		return "", "", profileerrors.ErrInvalidPhotoSize
	}
	photos, err := s.repository.GetProfilePhotos(ctx, userID)
	if err != nil {
		return "", "", err
	}
	if position > len(photos)+1 {
		return "", "", profileerrors.ErrPhotoPositionUnavailable
	}
	return s.signPhotoUpload(ctx, userID, position, fileSize, maxPhotoSize)
}

func (s *ProfileService) signPhotoUpload(ctx context.Context, userID string, position int, fileSize, maxSize int64) (string, string, error) {
	maxSize = min(maxSize, maxPhotoSize)
	if fileSize < 1 || fileSize > maxSize {
		return "", "", profileerrors.ErrInvalidPhotoSize
	}
	key := photoUploadPrefix(userID, position) + rand.Text()
	if err := s.checkMediaKey(avatarDirectory, userID, key); err != nil {
		return "", "", err
	}
	signed, err := s.minio.GenerateUploadURL(ctx, key, fileSize, maxSize)
	if err != nil {
		return "", "", err
	}
	if err := s.repository.SchedulePhotoCleanup(ctx, key, photoCleanupDelay); err != nil {
		return "", "", err
	}
	return key, signed, nil
}

func (s *ProfileService) UploadPhoto(ctx context.Context, userID string, position int, key string) error {
	if position < 1 || position > maxPhotoPosition {
		return profileerrors.ErrInvalidProfilePhoto
	}
	published, err := s.publishPhoto(ctx, userID, position, key)
	if err != nil {
		return err
	}
	_, err = s.repository.SaveProfilePhoto(ctx, userID, position, published)
	return err
}

func (s *ProfileService) RemovePhoto(ctx context.Context, userID string, position int) error {
	if position < 1 || position > maxPhotoPosition {
		return profileerrors.ErrInvalidProfilePhoto
	}
	return s.repository.DeleteProfilePhoto(ctx, userID, position)
}

// publishPhoto validates the uploaded version and gives it a key outside the upload URL's reach.
func (s *ProfileService) publishPhoto(ctx context.Context, userID string, position int, key string) (string, error) {
	if err := s.checkMediaKey(avatarDirectory, userID, key); err != nil {
		return "", err
	}
	token, scoped := strings.CutPrefix(key, photoUploadPrefix(userID, position))
	if !scoped || token == "" {
		return "", profileerrors.ErrInvalidMediaObjectKey
	}
	object, err := s.minio.ReadObjectPrefix(ctx, key, photoPrefixBytes)
	if err != nil {
		return "", photoStorageError(err)
	}
	if object.Size < 1 || object.Size > maxPhotoSize {
		return "", profileerrors.ErrInvalidPhotoSize
	}
	contentType := http.DetectContentType(object.Data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return "", profileerrors.ErrInvalidPhotoFormat
	}
	published := mediaKeyPrefix(avatarDirectory, userID) + "photo-" + rand.Text()
	if err := s.repository.SchedulePhotoCleanup(ctx, published, photoCleanupDelay); err != nil {
		return "", err
	}
	if err := s.minio.CopyObjectVersion(ctx, key, published, object.ETag, contentType); err != nil {
		return "", photoStorageError(err)
	}
	return published, nil
}

func photoStorageError(err error) error {
	switch {
	case errors.Is(err, minio.ErrObjectNotFound):
		return profileerrors.ErrMediaObjectNotFound
	case errors.Is(err, minio.ErrObjectChanged):
		return profileerrors.ErrPhotoObjectChanged
	default:
		return err
	}
}

func photoUploadPrefix(userID string, position int) string {
	return fmt.Sprintf("%supload-%d-", mediaKeyPrefix(avatarDirectory, userID), position)
}

func (s *ProfileService) photoURLs(ctx context.Context, profile dto.Profile) ([]dto.PhotoView, *string, error) {
	photos := make([]dto.PhotoView, 0, len(profile.Photos))
	var avatar *string
	for _, photo := range profile.Photos {
		signed, err := s.avatarURL(ctx, profile.UserID, &photo.ImageLink)
		if err != nil {
			return nil, nil, err
		}
		photos = append(photos, dto.PhotoView{ID: photo.ID, Position: photo.Position, URL: *signed})
		if photo.Position == 1 {
			avatar = signed
		}
	}
	if avatar == nil {
		var err error
		avatar, err = s.avatarURL(ctx, profile.UserID, profile.AvatarLink)
		if err != nil {
			return nil, nil, err
		}
	}
	return photos, avatar, nil
}
