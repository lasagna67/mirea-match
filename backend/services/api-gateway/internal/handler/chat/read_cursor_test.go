package chat_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUpdateReadCursor(t *testing.T) {
	const previous = "7f4e3e1a-e2ec-4ec3-8ac1-a8fc55ce8254"
	const current = "3e3a459e-943e-4c7a-bb70-875006c6e617"
	const valid = `{"lastReadMessageId":"` + previous + `"}`
	for _, tt := range []struct {
		name, body             string
		enabled, session, csrf bool
		want, calls            int
		err                    error
	}{
		{"disabled", valid, false, true, true, 404, 0, nil},
		{"no session", valid, true, false, true, 401, 0, nil},
		{"no csrf", valid, true, true, false, 403, 0, nil},
		{"missing id", "{}", true, true, true, 400, 0, nil},
		{"invalid id", `{"lastReadMessageId":"bad"}`, true, true, true, 422, 0, nil},
		{"message missing from chat", valid, true, true, true, 404, 1, status.Error(codes.NotFound, "missing")},
		{"actual cursor", valid, true, true, true, 200, 1, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			handler := chat.Handler{}
			if tt.enabled {
				handler.ReadReceipts = readCursorFunc(func(_ context.Context, userID, id, messageID string) (chat.ReadCursor, error) {
					calls++
					if userID != viewerID || id != chatID || messageID != previous {
						t.Errorf("backend received user %q, chat %q, message %q", userID, id, messageID)
					}
					updated := time.Date(2026, 12, 9, 13, 0, 0, 0, time.FixedZone("MSK", 3*60*60))
					return chat.ReadCursor{LastReadMessageID: current, UpdatedAt: updated}, tt.err
				})
			}
			mux := http.NewServeMux()
			handler.RegisterRoutes(mux)
			protected := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
				return middleware.Session{UserID: viewerID, CSRFToken: "csrf"}, nil
			}, mux)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/chats/"+chatID+"/read-cursor", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.session {
				req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
			}
			if tt.csrf {
				req.Header.Set("X-CSRF-Token", "csrf")
			}
			resp := httptest.NewRecorder()
			protected.ServeHTTP(resp, req)
			if resp.Code != tt.want || calls != tt.calls {
				t.Fatalf("status = %d, calls = %d, response = %s", resp.Code, calls, resp.Body)
			}
			if tt.want == 200 && (!strings.Contains(resp.Body.String(), current) || !strings.Contains(resp.Body.String(), "2026-12-09T10:00:00Z")) {
				t.Fatalf("expected actual cursor and UTC timestamp: %s", resp.Body)
			}
		})
	}
}

type readCursorFunc func(context.Context, string, string, string) (chat.ReadCursor, error)

func (f readCursorFunc) UpdateReadCursor(ctx context.Context, userID, chatID, messageID string) (chat.ReadCursor, error) {
	return f(ctx, userID, chatID, messageID)
}
