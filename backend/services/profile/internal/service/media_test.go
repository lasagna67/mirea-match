package service

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

type mediaStorageStub struct {
	minio.Storage
	exists   bool
	download func(string) (string, error)
	upload   func(string, int64, int64) (string, error)
	prefix   func(string, int64) (minio.ObjectPrefix, error)
	copy     func(string, string, string, string) error
}

func (s mediaStorageStub) GenerateUploadURL(_ context.Context, key string, size, maximum int64) (string, error) {
	return s.upload(key, size, maximum)
}

func (s mediaStorageStub) ReadObjectPrefix(_ context.Context, key string, length int64) (minio.ObjectPrefix, error) {
	if s.prefix != nil {
		return s.prefix(key, length)
	}
	if !s.exists {
		return minio.ObjectPrefix{}, minio.ErrObjectNotFound
	}
	return minio.ObjectPrefix{Data: []byte("\xff\xd8\xff"), Size: 42, ETag: "revision"}, nil
}

func (s mediaStorageStub) CopyObjectVersion(_ context.Context, source, destination, etag, contentType string) error {
	if s.copy != nil {
		return s.copy(source, destination, etag, contentType)
	}
	return nil
}

func (s mediaStorageStub) Exists(context.Context, string) (bool, error) {
	return s.exists, nil
}

func (s mediaStorageStub) GenerateDownloadURL(_ context.Context, key string) (string, error) {
	return s.download(key)
}

type resumeStorage struct {
	minio.Storage
	data string
}

func (s resumeStorage) ReadObjectPrefix(_ context.Context, _ string, count int64) (minio.ObjectPrefix, error) {
	return minio.ObjectPrefix{Data: []byte(s.data)[:min(int64(len(s.data)), count)]}, nil
}

func TestResumeDownloadHeaders(t *testing.T) {
	storage, err := minio.NewMinIOWithPublicEndpoint("minio:9000", "localhost:9000", "test-user", "test-password", "test-bucket", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ data, disposition, contentType string }{
		{"%PDF-1.4", `attachment; filename="resume.pdf"`, "application/pdf"},
		{"other", "", ""},
	} {
		svc := NewServiceWithStorage(profileReaderStub{}, resumeStorage{storage, tt.data})
		raw, err := svc.GenerateResumeDownloadURL(t.Context(), "alice", "resumes/user-alice/ZUUPOZ2LHB")
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		if q.Get("X-Amz-Signature") == "" || q.Get("response-content-disposition") != tt.disposition || q.Get("response-content-type") != tt.contentType {
			t.Errorf("unexpected signed download headers for %q: %q, %q", tt.data, q.Get("response-content-disposition"), q.Get("response-content-type"))
		}
	}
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
	const userID = "owner"
	key := "resumes/user-owner/file"
	const signedURL = "https://minio.example/resume?signature=test"
	for _, tt := range []struct {
		name, viewer, access string
		match                MatchCheck
		wantURL              bool
		wantErr              error
	}{
		{name: "owner", viewer: userID, access: "LINKS", wantURL: true},
		{name: "active match without contact fields", viewer: "viewer", access: "LINKS", match: matchCheckerStub(true), wantURL: true},
		{name: "active match on restricted profile", viewer: "viewer", access: "MATCHES_ONLY", match: matchCheckerStub(true), wantURL: true},
		{name: "unmatched", viewer: "viewer", access: "LINKS", match: matchCheckerStub(false)},
		{name: "checker missing", viewer: "viewer", access: "LINKS"},
		{name: "checker missing on restricted profile", viewer: "viewer", access: "MATCHES_ONLY", wantErr: profileerrors.ErrMatchCheckUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			profile := dto.Profile{
				UserID: userID, FirstName: "Alice", ResumeLink: &key,
				Privacy: dto.Privacy{ProfileAccess: tt.access},
			}
			storage := mediaStorageStub{download: func(got string) (string, error) {
				if got != key || !tt.wantURL {
					t.Fatalf("unexpected key signing: %q", got)
				}
				return signedURL, nil
			}}
			svc := NewServiceWithStorageAndMatchChecker(profileReaderStub{profile: profile}, storage, tt.match)
			result, err := svc.GetPublicProfile(t.Context(), tt.viewer, userID)
			if !errors.Is(err, tt.wantErr) || (result.ResumeURL != nil) != tt.wantURL ||
				result.ResumeURL != nil && *result.ResumeURL != signedURL {
				t.Fatalf("resume URL = %v, error = %v", result.ResumeURL, err)
			}
		})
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
