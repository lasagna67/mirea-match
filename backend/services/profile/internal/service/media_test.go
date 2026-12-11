package service

import (
	"context"
	"errors"
	"testing"

	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

type mediaStorageStub struct {
	minio.Storage
	exists   bool
	download func(string) (string, error)
}

func (s mediaStorageStub) Exists(context.Context, string) (bool, error) {
	return s.exists, nil
}

func (s mediaStorageStub) GenerateDownloadURL(_ context.Context, key string) (string, error) {
	return s.download(key)
}

func TestGetOwnProfileResumeURL(t *testing.T) {
	const userID = "alice"
	key := "resumes/user-alice/file"
	const signedURL = "https://minio.example/resume?signature=test"
	storage := mediaStorageStub{download: func(got string) (string, error) {
		if got != key {
			t.Fatalf("signed key = %q, want %q", got, key)
		}
		return signedURL, nil
	}}
	svc := NewServiceWithStorage(profileReaderStub{profile: dto.Profile{UserID: userID, ResumeLink: &key}}, storage)
	result, err := svc.GetOwnProfile(t.Context(), userID)
	if err != nil || result.ResumeURL == nil || *result.ResumeURL != signedURL {
		t.Fatalf("expected signed resume URL, got %v, %v", result.ResumeURL, err)
	}

	svc = NewService(profileReaderStub{profile: dto.Profile{UserID: userID}})
	result, err = svc.GetOwnProfile(t.Context(), userID)
	if err != nil || result.ResumeURL != nil {
		t.Fatalf("expected absent resume URL, got %v, %v", result.ResumeURL, err)
	}
}

func TestGetPublicProfileResumeURL(t *testing.T) {
	const userID = "alice"
	key := "resumes/user-alice/file"
	const signedURL = "https://minio.example/resume?signature=test"
	profile := dto.Profile{
		UserID: userID, FirstName: "Alice", ResumeLink: &key,
		Privacy: dto.Privacy{ProfileAccess: "LINKS"},
	}
	storage := mediaStorageStub{download: func(got string) (string, error) {
		if got != key {
			t.Fatalf("signed key = %q, want %q", got, key)
		}
		return signedURL, nil
	}}
	svc := NewServiceWithStorage(profileReaderStub{profile: profile}, storage)
	result, err := svc.GetPublicProfile(t.Context(), "bob", userID)
	if err != nil || result.ResumeURL == nil || *result.ResumeURL != signedURL {
		t.Fatalf("expected signed resume URL, got %v, %v", result.ResumeURL, err)
	}

	profile.Privacy.ProfileAccess = "MATCHES_ONLY"
	svc = NewServiceWithStorage(profileReaderStub{profile: profile}, mediaStorageStub{})
	if _, err := svc.GetPublicProfile(t.Context(), "bob", userID); !errors.Is(err, profileerrors.ErrMatchCheckUnavailable) {
		t.Fatalf("expected access check before signing, got %v", err)
	}
}

func TestUploadResumeRejectsMissingObject(t *testing.T) {
	svc := NewServiceWithStorage(profileReaderStub{}, mediaStorageStub{})
	_, err := svc.UploadResume(t.Context(), "alice", "resumes/user-alice/file")
	if !errors.Is(err, profileerrors.ErrMediaObjectNotFound) {
		t.Fatalf("expected missing object error, got %v", err)
	}
}

func TestMediaURLsRejectForeignObjectKeys(t *testing.T) {
	svc := NewService(nil)
	for _, generate := range []func() (string, error){
		func() (string, error) {
			return svc.GenerateAvatarDownloadURL(t.Context(), "alice", "avatars/user-bob/file")
		},
		func() (string, error) {
			return svc.GenerateResumeDeleteURL(t.Context(), "alice", "avatars/user-alice/file")
		},
		func() (string, error) {
			return svc.GenerateAvatarDeleteURL(t.Context(), "alice", "avatars/user-alice/../user-bob/file")
		},
	} {
		if _, err := generate(); !errors.Is(err, profileerrors.ErrInvalidMediaObjectKey) {
			t.Fatalf("expected invalid media object key, got %v", err)
		}
	}
}
