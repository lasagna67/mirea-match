package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func TestAPIGroup(t *testing.T) {
	api := http.NewServeMux()
	for _, path := range []string{
		"/api/v1/auth/login",
		"/api/v1/auth/refresh",
		"/api/v1/auth/logout",
	} {
		api.HandleFunc("POST "+path, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	}
	api.HandleFunc("GET /api/v1/events", func(w http.ResponseWriter, _ *http.Request) {
		t.Error("protected handler ran without a session")
		w.WriteHeader(http.StatusNoContent)
	})
	api.HandleFunc("GET /api/v1/me", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	group := apiGroup(api, nil)

	tests := []struct {
		method, path string
		status       int
		code         string
		allow        string
	}{
		{"POST", "/api/v1/auth/login", 204, "", ""},
		{"POST", "/api/v1/auth/refresh", 204, "", ""},
		{"POST", "/api/v1/auth/logout", 204, "", ""},
		{"GET", "/api/v1/me", 204, "", ""},
		{"GET", "/api/v1/events", 401, "UNAUTHENTICATED", ""},
		{"GET", "/api/v1/unknown", 404, "NOT_FOUND", ""},
		{"PUT", "/api/v1/events", 405, "METHOD_NOT_ALLOWED", "GET, HEAD"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			resp := httptest.NewRecorder()
			group.ServeHTTP(resp, httptest.NewRequest(tt.method, tt.path, nil))
			if resp.Code != tt.status || resp.Header().Get("Allow") != tt.allow {
				t.Fatalf("status = %d, Allow = %q, want %d and %q", resp.Code, resp.Header().Get("Allow"), tt.status, tt.allow)
			}
			if tt.code != "" && (resp.Header().Get("Content-Type") != "application/json" || !strings.Contains(resp.Body.String(), tt.code)) {
				t.Fatalf("expected JSON error %s, got %s", tt.code, resp.Body)
			}
		})
	}
}

func TestProtectedRouteWhenAuthIsNotConfigured(t *testing.T) {
	mux := http.NewServeMux()
	registerRoutes(mux, routeDependencies{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "unverified"})
	resp := httptest.NewRecorder()

	mux.ServeHTTP(resp, req)

	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503, response = %s", resp.Code, resp.Body)
	}
}

func TestReadiness(t *testing.T) {
	tests := []struct {
		name string
		deps routeDependencies
		want int
	}{
		{name: "unconfigured", want: http.StatusServiceUnavailable},
		{
			name: "unavailable dependency",
			deps: readyDependencies(func(context.Context) error { return errors.New("event unavailable") }),
			want: http.StatusServiceUnavailable,
		},
		{
			name: "ready",
			deps: readyDependencies(func(ctx context.Context) error {
				if _, ok := ctx.Deadline(); !ok {
					return errors.New("probe context has no deadline")
				}
				return nil
			}),
			want: http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			registerRoutes(mux, tt.deps)
			resp := httptest.NewRecorder()
			mux.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/ready", nil))
			if resp.Code != tt.want {
				t.Fatalf("status = %d, want %d, response = %s", resp.Code, tt.want, resp.Body)
			}
		})
	}
}

func TestRouteProtection(t *testing.T) {
	mux := http.NewServeMux()
	registerRoutes(mux, routeDependencies{
		verifySession: func(context.Context, string) (middleware.Session, error) {
			return middleware.Session{UserID: "user", CSRFToken: "expected-csrf-token"}, nil
		},
	})
	tests := []struct {
		method, path string
		session      bool
		status       int
	}{
		{http.MethodGet, "/api/v1/me/profile", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/profiles/692eb923-518b-4b6a-9c44-71ac6727497e", false, http.StatusUnauthorized},
		{http.MethodPut, "/api/v1/me/profile", true, http.StatusForbidden},
		{http.MethodPatch, "/api/v1/me/profile", true, http.StatusForbidden},
		{http.MethodPatch, "/api/v1/me/profile/privacy", true, http.StatusForbidden},
		{http.MethodPost, "/api/v1/me/profile/avatar/upload-url", false, http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/me/profile/avatar/upload-url", true, http.StatusForbidden},
		{http.MethodPut, "/api/v1/me/profile/avatar", false, http.StatusUnauthorized},
		{http.MethodPut, "/api/v1/me/profile/avatar", true, http.StatusForbidden},
		{http.MethodDelete, "/api/v1/me/profile/avatar", true, http.StatusForbidden},
		{http.MethodPost, "/api/v1/tags", true, http.StatusForbidden},
		{http.MethodPost, "/api/v1/goals", true, http.StatusForbidden},
		{http.MethodGet, "/api/v1/matches", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/matches/78823658-a9dd-4f75-b38a-a4309ec0116a", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/discovery", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/me/incoming-likes", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/chats", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/chats/16d9d59d-b262-4aaa-8256-012f477cf109", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/chats/16d9d59d-b262-4aaa-8256-012f477cf109/messages", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/ws/chat", false, http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/reports", true, http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/reports", false, http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/admin/reports", true, http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/reports/cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94", true, http.StatusForbidden},
		{http.MethodPatch, "/api/v1/admin/reports/cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94", true, http.StatusForbidden},
		{http.MethodPut, "/api/v1/me/swipes/d48b72dd-f191-4d2a-abb8-13213955e996", true, http.StatusForbidden},
		{http.MethodGet, "/api/v1/events/692eb923-518b-4b6a-9c44-71ac6727497e", false, http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/events", true, http.StatusForbidden},
		{http.MethodPatch, "/api/v1/events/692eb923-518b-4b6a-9c44-71ac6727497e", true, http.StatusForbidden},
		{http.MethodPut, "/api/v1/events/692eb923-518b-4b6a-9c44-71ac6727497e/members/me", true, http.StatusForbidden},
		{http.MethodPost, "/api/v1/events/692eb923-518b-4b6a-9c44-71ac6727497e/members/d48b72dd-f191-4d2a-abb8-13213955e996/chat", true, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.session {
				req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
			}
			resp := httptest.NewRecorder()
			mux.ServeHTTP(resp, req)
			if resp.Code != tt.status {
				t.Fatalf("status = %d, want %d, response = %s", resp.Code, tt.status, resp.Body)
			}
		})
	}
}

func TestAlternativeRoutesAreOffByDefault(t *testing.T) {
	mux := http.NewServeMux()
	registerRoutes(mux, routeDependencies{})
	for _, tt := range []struct {
		method, path string
		want         int
	}{
		{http.MethodPut, "/api/v1/me/incoming-likes/d48b72dd-f191-4d2a-abb8-13213955e996/dismissal", http.StatusNotFound},
		{http.MethodPatch, "/api/v1/matches/78823658-a9dd-4f75-b38a-a4309ec0116a", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/v1/chats", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/v1/chats/16d9d59d-b262-4aaa-8256-012f477cf109/messages", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/v1/chats/16d9d59d-b262-4aaa-8256-012f477cf109/read-cursor", http.StatusNotFound},
	} {
		resp := httptest.NewRecorder()
		mux.ServeHTTP(resp, httptest.NewRequest(tt.method, tt.path, nil))
		if resp.Code != tt.want || resp.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s %s: unexpected response %d %s", tt.method, tt.path, resp.Code, resp.Body)
		}
	}
}

// These assembly tests require Profile to be configured, but never invoke it.
type unusedProfileBackend struct {
	profile.AvatarBackend
	profile.ProfileBackend
	profile.CatalogBackend
}
type unusedMatchBackend struct{ match.Backend }
type unusedChatBackend struct{ chat.Backend }
type unusedModerationBackend struct{ moderation.Backend }
type unusedEventBackend struct{ event.Backend }

func readyDependencies(check func(context.Context) error) routeDependencies {
	return routeDependencies{
		verifySession: func(context.Context, string) (middleware.Session, error) {
			return middleware.Session{UserID: "user"}, nil
		},
		profiles:   profile.Handler{Profile: unusedProfileBackend{}, Catalog: unusedProfileBackend{}, Avatar: unusedProfileBackend{}},
		matches:    match.Handler{Backend: unusedMatchBackend{}},
		chats:      chat.Handler{Backend: unusedChatBackend{}},
		moderation: moderation.Handler{Backend: unusedModerationBackend{}},
		events: event.Handler{
			ListHandler: event.ListHandler{
				ListEvents: func(context.Context, event.ListQuery) (event.Page, error) { return event.Page{}, nil },
			},
			Backend: unusedEventBackend{},
		},
		checkReady: check,
	}
}
