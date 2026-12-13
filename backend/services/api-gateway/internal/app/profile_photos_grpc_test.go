package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	testPhotoID  = "f48b72dd-f191-4d2a-abb8-13213955e997"
	testPhotoKey = "avatars/user-" + eventActorID + "/upload-2-token"
	testPhotoURL = "https://minio.example.org/media/photo.jpg"
)

func TestProfilePhotosOverGRPC(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, photosProfileGRPCServer{})
	call := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
		req.Header.Set("X-CSRF-Token", "test-csrf")
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		return res
	}

	const base = "/me/profile/photos"
	res := call(http.MethodPost, base+"/upload-url", `{"sizeBytes":256,"position":2}`)
	var grant profile.AvatarUploadURL
	if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &grant) != nil ||
		grant.UploadURL != testPhotoURL || grant.ObjectKey != testPhotoKey {
		t.Fatalf("upload grant: %d %s", res.Code, res.Body)
	}
	for _, tt := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodPost, base + "/upload-url", `{"sizeBytes":256,"position":4}`, http.StatusUnprocessableEntity},
		{http.MethodPost, base + "/upload-url", `{"sizeBytes":256,"position":3}`, http.StatusConflict},
		{http.MethodPut, base + "/2", `{"objectKey":"` + grant.ObjectKey + `"}`, http.StatusNoContent},
		{http.MethodPut, base + "/2", `{"objectKey":"missing"}`, http.StatusNotFound},
		{http.MethodDelete, base + "/4", "", http.StatusBadRequest},
		{http.MethodDelete, base + "/2", "", http.StatusNoContent},
	} {
		res := call(tt.method, tt.path, tt.body)
		if res.Code != tt.want || tt.want == http.StatusNoContent && res.Body.Len() != 0 {
			t.Errorf("%s %s: %d %s, want %d", tt.method, tt.path, res.Code, res.Body, tt.want)
		}
	}
	for _, path := range []string{"/me/profile", "/profiles/" + eventActorID} {
		res := call(http.MethodGet, path, "")
		var result struct {
			AvatarURL string          `json:"avatarUrl"`
			Photos    []profile.Photo `json:"photos"`
		}
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &result) != nil ||
			result.AvatarURL != testPhotoURL || len(result.Photos) != 1 ||
			result.Photos[0] != (profile.Photo{ID: testPhotoID, URL: testPhotoURL, Position: 1}) {
			t.Errorf("GET %s: %d %s", path, res.Code, res.Body)
		}
	}
}

type photosProfileGRPCServer struct {
	profilev1.UnimplementedProfileServiceServer
}

func (photosProfileGRPCServer) GeneratePhotoUploadURL(_ context.Context, req *profilev1.GenerateAvatarUploadURLRequest) (*profilev1.GenerateAvatarUploadURLResponse, error) {
	if req.GetPosition() == 3 {
		return nil, status.Error(codes.FailedPrecondition, "position unavailable")
	}
	if req.GetUserId() != eventActorID || req.GetPosition() != 2 || req.GetFileSize() != 256 || req.GetMaxSize() != 10485760 {
		return nil, status.Error(codes.Internal, "unexpected photo upload request")
	}
	return &profilev1.GenerateAvatarUploadURLResponse{ObjectKey: testPhotoKey, UploadUrl: testPhotoURL}, nil
}

func (photosProfileGRPCServer) UploadAvatar(_ context.Context, req *profilev1.UploadAvatarRequest) (*profilev1.UploadAvatarResponse, error) {
	if req.GetUserId() != eventActorID || req.GetPosition() != 2 {
		return nil, status.Error(codes.Internal, "unexpected photo confirmation")
	}
	if req.GetObjectKey() != testPhotoKey {
		return nil, status.Error(codes.NotFound, "photo upload not found")
	}
	return &profilev1.UploadAvatarResponse{ObjectKey: testPhotoKey}, nil
}

func (photosProfileGRPCServer) RemoveAvatar(_ context.Context, req *profilev1.RemoveAvatarRequest) (*profilev1.RemoveAvatarResponse, error) {
	if req.GetUserId() != eventActorID || req.GetPosition() != 2 {
		return nil, status.Error(codes.Internal, "unexpected photo removal")
	}
	return &profilev1.RemoveAvatarResponse{}, nil
}

func (photosProfileGRPCServer) GetOwnProfile(context.Context, *profilev1.GetOwnProfileRequest) (*profilev1.GetOwnProfileResponse, error) {
	return &profilev1.GetOwnProfileResponse{Profile: &profilev1.OwnProfile{
		UserId: eventActorID, State: "INCOMPLETE", Privacy: &profilev1.Privacy{ProfileAccess: "LINKS"},
		AvatarUrl: new(testPhotoURL), Photos: []*profilev1.ProfilePhoto{{Id: testPhotoID, Url: testPhotoURL, Position: 1}},
	}}, nil
}

func (photosProfileGRPCServer) GetPublicProfile(context.Context, *profilev1.GetPublicProfileRequest) (*profilev1.GetPublicProfileResponse, error) {
	return &profilev1.GetPublicProfileResponse{Profile: &profilev1.PublicProfile{
		UserId: eventActorID, DisplayName: "Anna", AvatarUrl: new(testPhotoURL),
		Photos: []*profilev1.ProfilePhoto{{Id: testPhotoID, Url: testPhotoURL, Position: 1}},
	}}, nil
}
