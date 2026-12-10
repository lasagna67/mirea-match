package match_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMatchAlternatives(t *testing.T) {
	const fromID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	dismiss := "/api/v1/me/incoming-likes/" + fromID + "/dismissal"
	cancel := "/api/v1/matches/" + matchID
	for _, tt := range []struct {
		name, method, path, body string
		dismiss, cancel, csrf    bool
		want, calls              int
		err                      error
	}{
		{name: "dismiss disabled", method: "PUT", path: dismiss, want: 404},
		{name: "cancel disabled", method: "PATCH", path: cancel, dismiss: true, want: 405},
		{name: "no csrf", method: "PUT", path: dismiss, dismiss: true, want: 403},
		{name: "dismiss", method: "PUT", path: dismiss, dismiss: true, csrf: true, want: 204, calls: 1},
		{name: "no incoming like", method: "PUT", path: dismiss, dismiss: true, csrf: true, want: 404, calls: 1, err: status.Error(codes.NotFound, "missing")},
		{name: "cancel", method: "PATCH", path: cancel, body: `{"status":"CANCELED"}`, cancel: true, csrf: true, want: 200, calls: 1},
		{name: "invalid status", method: "PATCH", path: cancel, body: `{"status":"CONFIRMED"}`, cancel: true, csrf: true, want: 422},
		{name: "duplicate key", method: "PATCH", path: cancel, body: `{"status":"CONFIRMED","status":"CANCELED"}`, cancel: true, csrf: true, want: 400},
		{name: "conflict", method: "PATCH", path: cancel, body: `{"status":"CANCELED"}`, cancel: true, csrf: true, want: 409, calls: 1, err: status.Error(codes.FailedPrecondition, "conflict")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeMatchMutations{err: tt.err}
			handler := match.Handler{}
			if tt.dismiss {
				handler.Dismissals = backend
			}
			if tt.cancel {
				handler.Cancellations = backend
			}
			mux := http.NewServeMux()
			handler.RegisterRoutes(mux)
			protected := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
				return middleware.Session{UserID: viewerID, CSRFToken: "csrf"}, nil
			}, mux)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
			req.Header.Set("Content-Type", "application/json")
			if tt.csrf {
				req.Header.Set("X-CSRF-Token", "csrf")
			}
			resp := httptest.NewRecorder()
			protected.ServeHTTP(resp, req)
			if resp.Code != tt.want || backend.calls != tt.calls {
				t.Fatalf("status = %d, calls = %d, response = %s", resp.Code, backend.calls, resp.Body)
			}
			if tt.calls != 0 && (backend.userID != viewerID || !strings.Contains(tt.path, "/"+backend.resourceID)) {
				t.Fatalf("backend received user %q, resource %q", backend.userID, backend.resourceID)
			}
			if tt.want == 204 && resp.Body.Len() != 0 ||
				tt.want == 200 && !strings.Contains(resp.Body.String(), `"status":"CANCELED"`) {
				t.Fatalf("unexpected response: %s", resp.Body)
			}
		})
	}
}

type fakeMatchMutations struct {
	calls              int
	userID, resourceID string
	err                error
}

func (b *fakeMatchMutations) DismissIncomingLike(_ context.Context, userID, fromUserID string) error {
	b.calls++
	b.userID, b.resourceID = userID, fromUserID
	return b.err
}

func (b *fakeMatchMutations) CancelMatch(_ context.Context, userID, matchID string) (match.Match, error) {
	b.calls++
	b.userID, b.resourceID = userID, matchID
	result := pendingMatch()
	result.Status = "CANCELED"
	return result, b.err
}
