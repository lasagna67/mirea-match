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
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	testAvatarKey = "avatars/user-" + eventActorID + "/avatar-token"
	testAvatarURL = "https://minio.example.org/media/" + testAvatarKey + "?X-Amz-Expires=900&X-Amz-Signature=example"
)

func TestProfileAvatarOverGRPC(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, avatarProfileGRPCServer{})
	call := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/me/profile/avatar"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
		req.Header.Set("X-CSRF-Token", "test-csrf")
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		return res
	}

	res := call(http.MethodPost, "/upload-url", `{"sizeBytes":10485760}`)
	if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("issue upload URL: %d %v %s", res.Code, res.Header(), res.Body)
	}
	var upload profile.AvatarUploadURL
	if err := json.Unmarshal(res.Body.Bytes(), &upload); err != nil {
		t.Fatal(err)
	}
	if upload.UploadURL != testAvatarURL || upload.ObjectKey != testAvatarKey {
		t.Fatalf("unexpected upload grant: %s", res.Body)
	}

	for _, tt := range []struct {
		name, method, body string
		want               int
	}{
		{"confirm upload", http.MethodPut, `{"objectKey":"` + upload.ObjectKey + `"}`, 204},
		{"object missing", http.MethodPut, `{"objectKey":"missing"}`, 404},
		{"invalid file format", http.MethodPut, `{"objectKey":"invalid-format"}`, 422},
		{"storage unavailable", http.MethodPut, `{"objectKey":"unavailable"}`, 503},
		{"remove avatar", http.MethodDelete, "", 204},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := call(tt.method, "", tt.body)
			if res.Code != tt.want || (tt.want == http.StatusNoContent && res.Body.Len() != 0) {
				t.Fatalf("got %d, want %d: %s", res.Code, tt.want, res.Body)
			}
		})
	}
}

type avatarProfileGRPCServer struct {
	profilev1.UnimplementedProfileServiceServer
}

func (avatarProfileGRPCServer) GenerateAvatarUploadURL(_ context.Context, req *profilev1.GenerateAvatarUploadURLRequest) (*profilev1.GenerateAvatarUploadURLResponse, error) {
	if req.GetUserId() != eventActorID || req.GetFileSize() != 10485760 || req.GetMaxSize() != 10485760 {
		return nil, status.Error(codes.Internal, "unexpected upload request")
	}
	return &profilev1.GenerateAvatarUploadURLResponse{ObjectKey: testAvatarKey, UploadUrl: testAvatarURL}, nil
}

func (avatarProfileGRPCServer) UploadAvatar(_ context.Context, req *profilev1.UploadAvatarRequest) (*profilev1.UploadAvatarResponse, error) {
	if req.GetUserId() != eventActorID {
		return nil, status.Error(codes.Internal, "unexpected profile user")
	}
	switch req.GetObjectKey() {
	case testAvatarKey:
		return &profilev1.UploadAvatarResponse{ObjectKey: testAvatarKey}, nil
	case "missing":
		return nil, status.Error(codes.NotFound, "object missing")
	case "invalid-format":
		invalid, err := status.New(codes.InvalidArgument, "invalid image format").WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "objectKey", Description: "unsupported image format"}},
		})
		if err != nil {
			return nil, err
		}
		return nil, invalid.Err()
	case "unavailable":
		return nil, status.Error(codes.Unavailable, "storage unavailable")
	default:
		return nil, status.Error(codes.Internal, "unexpected object key")
	}
}

func (avatarProfileGRPCServer) RemoveAvatar(_ context.Context, req *profilev1.RemoveAvatarRequest) (*profilev1.RemoveAvatarResponse, error) {
	if req.GetUserId() != eventActorID {
		return nil, status.Error(codes.Internal, "unexpected profile user")
	}
	return &profilev1.RemoveAvatarResponse{}, nil
}
