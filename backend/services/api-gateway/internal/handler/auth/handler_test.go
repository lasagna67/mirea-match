package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAuthRoutes(t *testing.T) {
	const origin = "https://matcher.example.org"
	const body = `{"email":"anna@example.org","password":"password"}`
	tests := []struct {
		name, path, method, origin, body string
		cookies                          []http.Cookie
		wantStatus                       int
		wantCall                         string
		wantCookies                      bool
	}{
		{name: "login", path: "/auth/login", method: "POST", origin: origin, body: body, wantStatus: 200, wantCall: "login", wantCookies: true},
		{name: "bad origin", path: "/auth/login", method: "POST", origin: origin + ".other", body: body, wantStatus: 403},
		{name: "bad body", path: "/auth/login", method: "POST", origin: origin, body: body + "{}",
			wantStatus: 400},
		{name: "wrong property casing", path: "/auth/login", method: "POST", origin: origin,
			body: `{"Email":"anna@example.org","password":"password"}`, wantStatus: 400},
		{name: "duplicate property", path: "/auth/login", method: "POST", origin: origin,
			body: `{"email":"anna@example.org","password":"wrong","password":"password"}`, wantStatus: 400},
		{name: "invalid credentials", path: "/auth/login", method: "POST", origin: origin,
			body: `{"email":"anna@example.org","password":"wrong"}`, wantStatus: 401, wantCall: "login"},
		{name: "refresh without access cookie", path: "/auth/refresh", method: "POST", origin: origin,
			cookies: []http.Cookie{{Name: "matcher_refresh", Value: "refresh"}}, wantStatus: 200, wantCall: "refresh", wantCookies: true},
		{name: "refresh requires refresh cookie", path: "/auth/refresh", method: "POST", origin: origin,
			cookies: []http.Cookie{{Name: "matcher_session", Value: "access"}}, wantStatus: 401},
		{name: "logout with refresh only", path: "/auth/logout", method: "POST", origin: origin,
			cookies: []http.Cookie{{Name: "matcher_refresh", Value: "refresh"}}, wantStatus: 204, wantCall: "logout", wantCookies: true},
		{name: "me", path: "/me", method: "GET", cookies: []http.Cookie{{Name: "matcher_session", Value: "access"}},
			wantStatus: 200, wantCall: "me"},
		{name: "me requires access cookie", path: "/me", method: "GET", wantStatus: 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeAuthBackend{t: t}
			mux := http.NewServeMux()
			auth.Handler{Backend: backend, AllowedOrigins: []string{origin}}.RegisterRoutes(mux)
			req := httptest.NewRequest(tt.method, "/api/v1"+tt.path, strings.NewReader(tt.body))
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			for i := range tt.cookies {
				req.AddCookie(&tt.cookies[i])
			}
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, req)
			if res.Code != tt.wantStatus || len(backend.calls) > 1 ||
				strings.Join(backend.calls, ",") != tt.wantCall || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status = %d, backend calls = %v, headers = %v, response = %s", res.Code, backend.calls, res.Header(), res.Body)
			}
			if tt.wantStatus == 204 && res.Body.Len() != 0 {
				t.Fatalf("logout should not return a body: %s", res.Body)
			}
			if tt.wantStatus == 200 {
				var response map[string]json.RawMessage
				if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				if len(response) != 3 || response["account"] == nil || response["csrfToken"] == nil || response["accessExpiresIn"] == nil {
					t.Fatalf("unexpected session response: %s", res.Body)
				}
			}
			cookies := res.Result().Cookies()
			if !tt.wantCookies {
				if len(cookies) != 0 {
					t.Fatal("unexpected response cookies")
				}
				return
			}
			if len(res.Header().Values("Set-Cookie")) != 2 || len(cookies) != 2 ||
				cookies[0].Name != "matcher_session" || cookies[0].Path != "/api/v1" ||
				cookies[1].Name != "matcher_refresh" || cookies[1].Path != "/api/v1/auth" {
				t.Fatalf("unexpected response cookies: %v", cookies)
			}
			for _, cookie := range cookies {
				if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode ||
					(tt.wantStatus == 204 && (cookie.MaxAge != -1 || cookie.Value != "")) ||
					(tt.wantStatus != 204 && (cookie.MaxAge < 1 || cookie.Value == "")) {
					t.Fatalf("unexpected cookie flags: %v", cookie)
				}
			}
		})
	}
}

type fakeAuthBackend struct {
	t     *testing.T
	calls []string
}

func (b *fakeAuthBackend) Login(_ context.Context, email, password string) (auth.IssuedSession, error) {
	b.calls = append(b.calls, "login")
	if email != "anna@example.org" || password != "password" {
		return auth.IssuedSession{}, status.Error(codes.Unauthenticated, "rejected")
	}
	return testIssuedSession(), nil
}

func (b *fakeAuthBackend) Refresh(_ context.Context, refreshToken string) (auth.IssuedSession, error) {
	b.calls = append(b.calls, "refresh")
	if refreshToken != "refresh" {
		b.t.Error("refresh cookie did not reach Auth")
	}
	return testIssuedSession(), nil
}

func (b *fakeAuthBackend) Logout(_ context.Context, accessToken, refreshToken string) error {
	b.calls = append(b.calls, "logout")
	if accessToken != "" || refreshToken != "refresh" {
		b.t.Error("expected logout to receive only the refresh token")
	}
	return nil
}

func (b *fakeAuthBackend) CurrentSession(_ context.Context, accessToken string) (auth.SessionInfo, error) {
	b.calls = append(b.calls, "me")
	if accessToken != "access" {
		b.t.Error("access cookie did not reach Auth")
	}
	return testIssuedSession().Info, nil
}

func testIssuedSession() auth.IssuedSession {
	return auth.IssuedSession{
		AccessToken: "access", RefreshToken: "refresh", RefreshExpiresIn: 3600,
		Info: auth.SessionInfo{
			Account: auth.Account{
				UserID:       "d48b72dd-f191-4d2a-abb8-13213955e996",
				Email:        "anna@example.org",
				Roles:        []string{"STUDENT"},
				ProfileState: "COMPLETE",
			},
			CSRFToken:       "test-csrf-token",
			AccessExpiresIn: 900,
		},
	}
}
