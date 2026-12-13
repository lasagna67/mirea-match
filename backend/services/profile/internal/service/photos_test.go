package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/minio"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestPhotoUpload(t *testing.T) {
	const userID = "alice"
	const presignedURL = "https://minio.example/upload"
	ctx := t.Context()
	for _, tt := range []struct {
		name, data, mime string
		size             int64
		want             error
	}{
		{"JPEG", "\xff\xd8\xff\xe0", "image/jpeg", 1024, nil},
		{"PNG", "\x89PNG\r\n\x1a\n", "image/png", 1024, nil},
		{"WebP", "RIFF\x00\x00\x00\x00WEBPVP8 ", "image/webp", 1024, nil},
		{"HTML", "<html>", "", 1024, profileerrors.ErrInvalidPhotoFormat},
		{"oversized", "\xff\xd8\xff\xe0", "", maxPhotoSize + 1, profileerrors.ErrInvalidPhotoSize},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var uploadKey, published string
			var queued []string
			saved := false
			storage := mediaStorageStub{
				upload: func(key string, size, maximum int64) (string, error) {
					if !strings.HasPrefix(key, "avatars/user-alice/upload-2-") || size != 1024 || maximum != maxPhotoSize {
						t.Fatalf("unexpected upload key or size: %q, %d/%d", key, size, maximum)
					}
					uploadKey = key
					return presignedURL, nil
				},
				prefix: func(key string, length int64) (minio.ObjectPrefix, error) {
					if key != uploadKey || length != photoPrefixBytes {
						t.Fatalf("unexpected read: %s (%d bytes)", key, length)
					}
					return minio.ObjectPrefix{Data: []byte(tt.data), Size: tt.size, ETag: "revision"}, nil
				},
				copy: func(source, destination, etag, contentType string) error {
					if source != uploadKey || !strings.HasPrefix(destination, "avatars/user-alice/photo-") ||
						etag != "revision" || contentType != tt.mime {
						t.Fatalf("unexpected publish: %q -> %q, %q, %q", source, destination, etag, contentType)
					}
					published = destination
					return nil
				},
			}
			svc := NewServiceWithStorage(profileReaderStub{
				photos: []dto.ProfilePhoto{{Position: 1}},
				schedulePhoto: func(key string, delay time.Duration) error {
					if delay != photoCleanupDelay {
						t.Fatalf("unexpected cleanup delay: %v", delay)
					}
					queued = append(queued, key)
					return nil
				},
				savePhoto: func(owner string, position int, key string) (dto.ProfilePhoto, error) {
					if owner != userID || position != 2 || key == "" || key != published {
						t.Fatalf("unexpected saved photo: %q, %d, %q", owner, position, key)
					}
					saved = true
					return dto.ProfilePhoto{}, nil
				},
			}, storage)
			if _, _, err := svc.GeneratePhotoUploadURL(ctx, userID, 3, 1024); !errors.Is(err, profileerrors.ErrPhotoPositionUnavailable) {
				t.Fatalf("skipped slot: %v", err)
			}
			key, signed, err := svc.GeneratePhotoUploadURL(ctx, userID, 2, 1024)
			if err != nil || key != uploadKey || signed != presignedURL {
				t.Fatalf("generate upload URL: %q %q %v", key, signed, err)
			}
			if err := svc.UploadPhoto(ctx, userID, 1, key); !errors.Is(err, profileerrors.ErrInvalidMediaObjectKey) {
				t.Fatalf("wrong slot: %v", err)
			}
			if _, err := svc.UploadAvatar(ctx, userID, key); !errors.Is(err, profileerrors.ErrInvalidMediaObjectKey) {
				t.Fatalf("slot 2 key accepted as an avatar: %v", err)
			}
			if err := svc.UploadPhoto(ctx, userID, 2, key); !errors.Is(err, tt.want) || saved != (tt.want == nil) {
				t.Fatalf("confirm: saved=%t, err=%v, want %v", saved, err, tt.want)
			}
			if len(queued) == 0 || queued[0] != key || saved && (len(queued) != 2 || queued[1] != published) ||
				!saved && len(queued) != 1 {
				t.Fatalf("unexpected photo cleanup jobs: %v", queued)
			}
		})
	}
}

func TestPhotoURLsInProfiles(t *testing.T) {
	profile := dto.Profile{
		UserID: "alice", FirstName: "Alice", Privacy: dto.Privacy{ProfileAccess: "LINKS"},
		Photos: []dto.ProfilePhoto{
			{ID: "first", Position: 1, ImageLink: "avatars/user-alice/photo-first"},
			{ID: "second", Position: 2, ImageLink: "https://storage.example/legacy.jpg"},
		},
	}
	svc := NewServiceWithStorage(profileReaderStub{profile: profile}, mediaStorageStub{
		download: func(key string) (string, error) { return "https://minio.example/" + key, nil },
	})
	own, err := svc.GetOwnProfile(t.Context(), profile.UserID)
	if err != nil || len(own.Photos) != 2 || own.AvatarURL == nil || *own.AvatarURL != own.Photos[0].URL ||
		own.Photos[0].URL != "https://minio.example/avatars/user-alice/photo-first" ||
		own.Photos[1].URL != profile.Photos[1].ImageLink {
		t.Fatalf("own profile photos: %+v, %v", own, err)
	}
	public, err := svc.GetPublicProfile(t.Context(), "bob", profile.UserID)
	if err != nil || len(public.Photos) != 2 || public.AvatarURL == nil || *public.AvatarURL != public.Photos[0].URL ||
		public.Photos[0] != own.Photos[0] || public.Photos[1] != own.Photos[1] {
		t.Fatalf("public profile photos: %+v, %v", public, err)
	}
}
