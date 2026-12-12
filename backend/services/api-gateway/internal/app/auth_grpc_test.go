package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestAuthOverGRPC(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	profiles := &authProfileServer{}
	authv1.RegisterAuthServiceServer(server, gatewayAuthServer{})
	profilev1.RegisterProfileServiceServer(server, profiles)
	eventv1.RegisterEventServiceServer(server, authEventServer{})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	const origin = "https://frontend.example.org"
	t.Setenv("API_GATEWAY_AUTH_GRPC_ADDR", listener.Addr().String())
	t.Setenv("API_GATEWAY_PROFILE_GRPC_ADDR", listener.Addr().String())
	t.Setenv("API_GATEWAY_EVENT_GRPC_ADDR", listener.Addr().String())
	t.Setenv("API_GATEWAY_AUTH_ALLOWED_ORIGINS", origin)
	app := newTestApp(t, "127.0.0.1", "0")

	call := func(method, path, body, access, refresh string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-CSRF-Token", "teacher-csrf")
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if access != "" {
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: access})
		}
		if refresh != "" {
			req.AddCookie(&http.Cookie{Name: "matcher_refresh", Value: refresh})
		}
		res := httptest.NewRecorder()
		app.infra.server.Mux().ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: got %d %s, want %d", method, path, res.Code, res.Body, want)
		}
		return res
	}

	checkAccount := func(res *httptest.ResponseRecorder) {
		t.Helper()
		var info auth.SessionInfo
		if err := json.Unmarshal(res.Body.Bytes(), &info); err != nil {
			t.Fatal(err)
		}
		if info.Account.UserID != eventActorID || !slices.Equal(info.Account.Roles, []string{"TEACHER"}) ||
			info.Account.ProfileState != "COMPLETE" || info.CSRFToken != "teacher-csrf" {
			t.Fatalf("unexpected account: %s", res.Body)
		}
	}

	login := call(http.MethodPost, "/auth/login", `{"email":"teacher@example.org","password":"example-password"}`, "", "", 200)
	checkAccount(login)
	cookies := login.Result().Cookies()
	if len(cookies) != 2 || cookies[0].Name != "matcher_session" || cookies[0].Value != "initial-access" ||
		!cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].MaxAge <= 0 ||
		cookies[1].Name != "matcher_refresh" || cookies[1].Value != "initial-refresh" {
		t.Fatalf("unexpected session cookies: %v", cookies)
	}
	checkAccount(call(http.MethodGet, "/me", "", "initial-access", "", 200))
	call(http.MethodGet, "/me", "", "invalid-access", "", 401)
	call(http.MethodGet, "/admin/reports", "", "initial-access", "", 403)

	// Authorization for Event uses Auth even while Profile is unavailable.
	profiles.unavailable.Store(true)
	call(http.MethodPatch, "/events/"+testEventID, `{"title":"Updated"}`, "initial-access", "", 404)
	call(http.MethodGet, "/me", "", "initial-access", "", 503)
	profiles.unavailable.Store(false)

	refreshed := call(http.MethodPost, "/auth/refresh", "", "", "initial-refresh", 200)
	checkAccount(refreshed)
	rotated := refreshed.Result().Cookies()
	if len(rotated) != 2 || rotated[0].Value != "rotated-access" || rotated[1].Value != "rotated-refresh" {
		t.Fatalf("unexpected rotated cookies: %v", rotated)
	}
	logout := call(http.MethodPost, "/auth/logout", "", "rotated-access", "rotated-refresh", 204)
	cleared := logout.Result().Cookies()
	if len(cleared) != 2 || cleared[0].MaxAge >= 0 || cleared[1].MaxAge >= 0 {
		t.Fatalf("expected logout to clear both cookies: %v", cleared)
	}
}

type gatewayAuthServer struct {
	authv1.UnimplementedAuthServiceServer
}

type testSessionAuthServer struct {
	authv1.UnimplementedAuthServiceServer
}

func (testSessionAuthServer) CurrentSession(_ context.Context, req *authv1.CurrentSessionRequest) (*authv1.CurrentSessionResponse, error) {
	var role authv1.Role
	switch req.GetAccessToken() {
	case "test-session", "STUDENT":
		role = authv1.Role_ROLE_STUDENT
	case "ADMIN":
		role = authv1.Role_ROLE_ADMIN
	default:
		return nil, status.Error(codes.Unauthenticated, "invalid test access token")
	}
	return &authv1.CurrentSessionResponse{Session: &authv1.Session{
		User:            &authv1.User{Id: eventActorID, Email: "account@example.org", Role: role},
		CsrfToken:       "test-csrf",
		AccessExpiresAt: timestamppb.New(time.Now().Add(time.Minute)),
	}}, nil
}

func (gatewayAuthServer) Login(_ context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	if req.GetEmail() != "teacher@example.org" || req.GetPassword() != "example-password" {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}
	return &authv1.LoginResponse{IssuedSession: testIssuedAuthSession("initial")}, nil
}

func (gatewayAuthServer) Refresh(_ context.Context, req *authv1.RefreshRequest) (*authv1.RefreshResponse, error) {
	if req.GetRefreshToken() != "initial-refresh" {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	return &authv1.RefreshResponse{IssuedSession: testIssuedAuthSession("rotated")}, nil
}

func (gatewayAuthServer) Logout(_ context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	if req.GetAccessToken() != "rotated-access" || req.GetRefreshToken() != "rotated-refresh" {
		return nil, status.Error(codes.Unauthenticated, "invalid session")
	}
	return &authv1.LogoutResponse{}, nil
}

func (gatewayAuthServer) CurrentSession(_ context.Context, req *authv1.CurrentSessionRequest) (*authv1.CurrentSessionResponse, error) {
	if req.GetAccessToken() != "initial-access" {
		return nil, status.Error(codes.Unauthenticated, "invalid access token")
	}
	return &authv1.CurrentSessionResponse{Session: testIssuedAuthSession("initial").Session}, nil
}

func testIssuedAuthSession(prefix string) *authv1.IssuedSession {
	now := time.Now()
	return &authv1.IssuedSession{
		AccessToken: prefix + "-access", RefreshToken: prefix + "-refresh",
		Session: &authv1.Session{
			User:      &authv1.User{Id: eventActorID, Email: "teacher@example.org", Role: authv1.Role_ROLE_TEACHER},
			CsrfToken: "teacher-csrf", AccessExpiresAt: timestamppb.New(now.Add(15 * time.Minute)),
			RefreshExpiresAt: timestamppb.New(now.Add(30 * 24 * time.Hour)),
		},
	}
}

type authProfileServer struct {
	profilev1.UnimplementedProfileServiceServer
	unavailable atomic.Bool
}

func (s *authProfileServer) GetOwnProfile(_ context.Context, req *profilev1.GetOwnProfileRequest) (*profilev1.GetOwnProfileResponse, error) {
	if s.unavailable.Load() || req.GetUserId() != eventActorID {
		return nil, status.Error(codes.Unavailable, "profile unavailable")
	}
	return &profilev1.GetOwnProfileResponse{
		Profile: &profilev1.OwnProfile{UserId: eventActorID, State: "COMPLETE", Privacy: &profilev1.Privacy{}},
	}, nil
}

type authEventServer struct {
	eventv1.UnimplementedEventServiceServer
}

func (authEventServer) UpdateEvent(_ context.Context, req *eventv1.UpdateEventRequest) (*eventv1.UpdateEventResponse, error) {
	if req.GetAuthorId() != eventActorID || !slices.Equal(req.GetAuthorRoles(), []string{"TEACHER"}) {
		return nil, status.Error(codes.PermissionDenied, "missing organizer permissions")
	}
	return nil, status.Error(codes.NotFound, "event missing")
}
