package chat_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCreateChatForMatch(t *testing.T) {
	const payload = `{"matchId":"` + matchID + `"}`
	tests := []struct {
		name         string
		body         string
		csrf         bool
		created      bool
		eventOnly    bool
		err          error
		wantStatus   int
		callsBackend bool
	}{
		{name: "created", body: payload, csrf: true, created: true, wantStatus: 201, callsBackend: true},
		{name: "already exists", body: payload, csrf: true, wantStatus: 200, callsBackend: true},
		{name: "foreign match", body: payload, csrf: true, err: status.Error(codes.PermissionDenied, "not a member"), wantStatus: 404, callsBackend: true},
		{name: "canceled match", body: payload, csrf: true, err: status.Error(codes.FailedPrecondition, "canceled"), wantStatus: 409, callsBackend: true},
		{name: "no match in response", body: payload, csrf: true, eventOnly: true, wantStatus: 503, callsBackend: true},
		{name: "invalid UUID", body: `{"matchId":"wrong"}`, csrf: true, wantStatus: 400},
		{name: "no unexpected fields", body: `{"matchId":"` + matchID + `","userId":"untrusted"}`, csrf: true, wantStatus: 400},
		{name: "missing CSRF", body: payload, wantStatus: 403},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeCreateBackend{created: tt.created, eventOnly: tt.eventOnly, err: tt.err}
			mux := http.NewServeMux()
			chat.Handler{Backend: backend}.RegisterRoutes(mux)
			handler := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
				return middleware.Session{UserID: viewerID, CSRFToken: "csrf"}, nil
			}, mux)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/chats", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
			if tt.csrf {
				req.Header.Set("X-CSRF-Token", "csrf")
			}
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if resp.Code != tt.wantStatus || (backend.viewer != "") != tt.callsBackend {
				t.Fatalf("status = %d, backend viewer = %q, response = %s", resp.Code, backend.viewer, resp.Body)
			}
			if tt.callsBackend && (backend.viewer != viewerID || backend.matchID != matchID) {
				t.Fatalf("unexpected viewer or match ID: %q, %q", backend.viewer, backend.matchID)
			}
			if tt.wantStatus == 200 || tt.wantStatus == 201 {
				var item chat.Chat
				if err := json.Unmarshal(resp.Body.Bytes(), &item); err != nil {
					t.Fatal(err)
				}
				if item.ChatID != chatID || item.MatchID == nil || *item.MatchID != matchID {
					t.Fatalf("unexpected chat: %s", resp.Body)
				}
			}
		})
	}
}

type fakeCreateBackend struct {
	chat.Backend
	viewer, matchID    string
	created, eventOnly bool
	err                error
}

func (b *fakeCreateBackend) CreateChatForMatch(_ context.Context, userID, id string) (chat.Chat, bool, error) {
	b.viewer, b.matchID = userID, id
	item := newChat()
	if b.eventOnly {
		item.EventID = eventID
	} else {
		item.MatchID = &id
	}
	return item, b.created, b.err
}
