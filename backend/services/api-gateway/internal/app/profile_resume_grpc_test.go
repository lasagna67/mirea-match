package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	testResumeKey         = "resumes/user-" + eventActorID + "/resume-token"
	testResumeUploadURL   = "https://minio.example.org/" + testResumeKey + "?X-Amz-Signature=upload"
	testResumeDownloadURL = "https://minio.example.org/" + testResumeKey + "?X-Amz-Signature=download"
)

func TestProfileResumeOverGRPC(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, &resumeProfileGRPCServer{})
	call := func(method, path, body, session, csrf string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/me/profile"+path, strings.NewReader(body))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: session})
		}
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		return res
	}

	for _, tt := range []struct {
		name, method, path, body, session, csrf string
		want                                    int
	}{
		{"no session", "POST", "/resume/upload-url", `{"sizeBytes":10485760}`, "", "test-csrf", 401},
		{"no csrf", "DELETE", "/resume", "", "test-session", "", 403},
		{"unknown field", "POST", "/resume/upload-url", `{"sizeBytes":1,"userId":"other"}`, "test-session", "test-csrf", 400},
		{"too large", "POST", "/resume/upload-url", `{"sizeBytes":10485761}`, "test-session", "test-csrf", 422},
		{"empty key", "PUT", "/resume", `{"objectKey":""}`, "test-session", "test-csrf", 422},
		{"missing object", "PUT", "/resume", `{"objectKey":"missing"}`, "test-session", "test-csrf", 404},
		{"conflict", "PUT", "/resume", `{"objectKey":"conflict"}`, "test-session", "test-csrf", 409},
		{"file rejected", "PUT", "/resume", `{"objectKey":"invalid-file"}`, "test-session", "test-csrf", 422},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := call(tt.method, tt.path, tt.body, tt.session, tt.csrf)
			if res.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", res.Code, tt.want, res.Body)
			}
		})
	}

	res := call(http.MethodPost, "/resume/upload-url", `{"sizeBytes":10485760}`, "test-session", "test-csrf")
	if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("issue upload URL: %d %v %s", res.Code, res.Header(), res.Body)
	}
	var upload profile.AvatarUploadURL
	if err := json.Unmarshal(res.Body.Bytes(), &upload); err != nil {
		t.Fatal(err)
	}
	if upload.UploadURL != testResumeUploadURL || upload.ObjectKey != testResumeKey {
		t.Fatalf("unexpected upload grant: %s", res.Body)
	}

	checkOwn := func(want string) {
		t.Helper()
		res := call(http.MethodGet, "", "", "test-session", "")
		if res.Code != http.StatusOK {
			t.Fatalf("get own profile: %d %s", res.Code, res.Body)
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if got := string(body["resumeUrl"]); got != want {
			t.Fatalf("resumeUrl = %s, want %s", got, want)
		}
	}

	res = call(http.MethodPut, "/resume", `{"objectKey":"`+upload.ObjectKey+`"}`, "test-session", "test-csrf")
	if res.Code != http.StatusNoContent || res.Body.Len() != 0 {
		t.Fatalf("confirm upload: %d %s", res.Code, res.Body)
	}
	checkOwn(`"` + testResumeDownloadURL + `"`)

	for range 2 {
		res = call(http.MethodDelete, "/resume", "", "test-session", "test-csrf")
		if res.Code != http.StatusNoContent || res.Body.Len() != 0 {
			t.Fatalf("remove resume: %d %s", res.Code, res.Body)
		}
	}
	checkOwn("null")
}

type resumeProfileGRPCServer struct {
	profilev1.UnimplementedProfileServiceServer
	hasResume atomic.Bool
}

func (*resumeProfileGRPCServer) GenerateResumeUploadURL(_ context.Context, req *profilev1.GenerateResumeUploadURLRequest) (*profilev1.GenerateResumeUploadURLResponse, error) {
	if req.GetUserId() != eventActorID || req.GetFileSize() != 10485760 || req.GetMaxSize() != 10485760 {
		return nil, status.Error(codes.Internal, "unexpected resume upload request")
	}
	return &profilev1.GenerateResumeUploadURLResponse{ObjectKey: testResumeKey, UploadUrl: testResumeUploadURL}, nil
}

func (s *resumeProfileGRPCServer) UploadResume(_ context.Context, req *profilev1.UploadResumeRequest) (*profilev1.UploadResumeResponse, error) {
	if req.GetUserId() != eventActorID {
		return nil, status.Error(codes.Internal, "unexpected profile user")
	}
	switch req.GetObjectKey() {
	case testResumeKey:
		s.hasResume.Store(true)
		return &profilev1.UploadResumeResponse{ObjectKey: testResumeKey}, nil
	case "missing":
		return nil, status.Error(codes.NotFound, "object missing")
	case "conflict":
		return nil, status.Error(codes.AlreadyExists, "conflict")
	case "invalid-file":
		invalid, err := status.New(codes.InvalidArgument, "invalid file").WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "objectKey"}},
		})
		if err != nil {
			return nil, err
		}
		return nil, invalid.Err()
	default:
		return nil, status.Error(codes.Internal, "unexpected object key")
	}
}

func (s *resumeProfileGRPCServer) RemoveResume(_ context.Context, req *profilev1.RemoveResumeRequest) (*profilev1.RemoveResumeResponse, error) {
	if req.GetUserId() != eventActorID {
		return nil, status.Error(codes.Internal, "unexpected profile user")
	}
	s.hasResume.Store(false)
	return &profilev1.RemoveResumeResponse{}, nil
}

func (s *resumeProfileGRPCServer) GetOwnProfile(_ context.Context, req *profilev1.GetOwnProfileRequest) (*profilev1.GetOwnProfileResponse, error) {
	item := &profilev1.OwnProfile{
		UserId: req.GetUserId(), State: "INCOMPLETE", Privacy: &profilev1.Privacy{ProfileAccess: "MATCHES_ONLY"},
	}
	if s.hasResume.Load() {
		item.ResumeUrl = new(testResumeDownloadURL)
	}
	return &profilev1.GetOwnProfileResponse{Profile: item}, nil
}
