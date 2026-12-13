package match_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestIncomingLikeDismissal(t *testing.T) {
	const fromID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	dismiss := "/api/v1/me/incoming-likes/" + fromID + "/dismissal"
	for _, tt := range []struct {
		name          string
		dismiss, csrf bool
		want, calls   int
		err           error
	}{
		{name: "dismiss disabled", want: 404},
		{name: "no csrf", dismiss: true, want: 403},
		{name: "dismiss", dismiss: true, csrf: true, want: 204, calls: 1},
		{name: "no incoming like", dismiss: true, csrf: true, want: 404, calls: 1, err: status.Error(codes.NotFound, "missing")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeMatchMutations{err: tt.err}
			handler := match.Handler{}
			if tt.dismiss {
				handler.Dismissals = backend
			}
			mux := http.NewServeMux()
			handler.RegisterRoutes(mux)
			protected := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
				return middleware.Session{UserID: viewerID, CSRFToken: "csrf", Roles: []string{"STUDENT"}}, nil
			}, mux)
			req := httptest.NewRequest(http.MethodPut, dismiss, nil)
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
			if tt.calls != 0 && (backend.userID != viewerID || backend.resourceID != fromID) {
				t.Fatalf("backend received user %q, resource %q", backend.userID, backend.resourceID)
			}
			if tt.want == 204 && resp.Body.Len() != 0 {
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
