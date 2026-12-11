package service

import (
	"context"
	"crypto/rand"
	"net/url"
	"strings"

	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

const (
	avatarDirectory = "avatars"
	resumeDirectory = "resumes"
)

// GenerateAvatarUploadURL creates an object key and signs a PUT for that key.
func (s *ProfileService) GenerateAvatarUploadURL(ctx context.Context, userID string, fileSize, maxSize int64) (string, string, error) {
	return s.generateMediaUploadURL(ctx, avatarDirectory, userID, fileSize, maxSize)
}

func (s *ProfileService) GenerateAvatarDownloadURL(ctx context.Context, userID, objectKey string) (string, error) {
	return s.generateMediaURL(ctx, avatarDirectory, userID, objectKey, minio.Storage.GenerateDownloadURL)
}

func (s *ProfileService) GenerateAvatarDeleteURL(ctx context.Context, userID, objectKey string) (string, error) {
	return s.generateMediaURL(ctx, avatarDirectory, userID, objectKey, minio.Storage.GenerateDeleteURL)
}

func (s *ProfileService) GenerateResumeUploadURL(ctx context.Context, userID string, fileSize, maxSize int64) (string, string, error) {
	return s.generateMediaUploadURL(ctx, resumeDirectory, userID, fileSize, maxSize)
}

func (s *ProfileService) GenerateResumeDownloadURL(ctx context.Context, userID, objectKey string) (string, error) {
	return s.generateMediaURL(ctx, resumeDirectory, userID, objectKey, minio.Storage.GenerateDownloadURL)
}

func (s *ProfileService) GenerateResumeDeleteURL(ctx context.Context, userID, objectKey string) (string, error) {
	return s.generateMediaURL(ctx, resumeDirectory, userID, objectKey, minio.Storage.GenerateDeleteURL)
}

func (s *ProfileService) generateMediaUploadURL(ctx context.Context, directory, userID string, fileSize, maxSize int64) (string, string, error) {
	if strings.TrimSpace(userID) == "" {
		return "", "", profileerrors.ErrViewerRequired
	}
	if s.minio == nil {
		return "", "", profileerrors.ErrAvatarStorageUnavailable
	}

	key := mediaKeyPrefix(directory, userID) + rand.Text()
	uploadURL, err := s.minio.GenerateUploadURL(ctx, key, fileSize, maxSize)
	if err != nil {
		return "", "", err
	}
	return key, uploadURL, nil
}

func (s *ProfileService) generateMediaURL(ctx context.Context, directory, userID, key string, sign func(minio.Storage, context.Context, string) (string, error)) (string, error) {
	if err := s.checkMediaKey(directory, userID, key); err != nil {
		return "", err
	}
	return sign(s.minio, ctx, key)
}

func (s *ProfileService) confirmMediaUpload(ctx context.Context, directory, userID, key string, save func(context.Context, string, *string) error) (string, error) {
	if err := s.checkMediaKey(directory, userID, key); err != nil {
		return "", err
	}
	exists, err := s.minio.Exists(ctx, key)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", profileerrors.ErrMediaObjectNotFound
	}
	if err := save(ctx, userID, &key); err != nil {
		return "", err
	}
	return key, nil
}

func (s *ProfileService) checkMediaKey(directory, userID, key string) error {
	if strings.TrimSpace(userID) == "" {
		return profileerrors.ErrViewerRequired
	}
	name, ok := strings.CutPrefix(key, mediaKeyPrefix(directory, userID))
	if !ok || name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return profileerrors.ErrInvalidMediaObjectKey
	}
	if s.minio == nil {
		return profileerrors.ErrAvatarStorageUnavailable
	}
	return nil
}

func (s *ProfileService) ownProfileWithMedia(ctx context.Context, profile dto.Profile) (dto.OwnProfile, error) {
	result := ownProfile(profile)
	avatarURL, err := s.avatarURL(ctx, profile.UserID, profile.AvatarLink)
	if err != nil {
		return dto.OwnProfile{}, err
	}
	result.AvatarURL = avatarURL
	result.ResumeURL, err = s.resumeURL(ctx, profile.UserID, profile.ResumeLink)
	if err != nil {
		return dto.OwnProfile{}, err
	}
	return result, nil
}

func (s *ProfileService) resumeURL(ctx context.Context, userID string, stored *string) (*string, error) {
	if stored == nil || *stored == "" {
		return nil, nil
	}
	signedURL, err := s.GenerateResumeDownloadURL(ctx, userID, *stored)
	if err != nil {
		return nil, err
	}
	return &signedURL, nil
}

func (s *ProfileService) avatarURL(ctx context.Context, userID string, stored *string) (*string, error) {
	if stored == nil || !strings.HasPrefix(*stored, mediaKeyPrefix(avatarDirectory, userID)) {
		return stored, nil
	}
	signedURL, err := s.GenerateAvatarDownloadURL(ctx, userID, *stored)
	if err != nil {
		return nil, err
	}
	return &signedURL, nil
}

func mediaKeyPrefix(directory, userID string) string {
	return directory + "/user-" + url.PathEscape(userID) + "/"
}
