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

func TestMessageHistory(t *testing.T) {
	tests := []struct {
		name, query string
		wantQuery   chat.MessageQuery
		err         error
		wantStatus  int
	}{
		{"initial page", "", chat.MessageQuery{Limit: 20}, nil, 200},
		{"older messages", "?before=a%2Bb&limit=5", chat.MessageQuery{Before: "a+b", Limit: 5}, nil, 200},
		{"poll for new messages", "?after=sync", chat.MessageQuery{After: "sync", Limit: 20}, nil, 200},
		{"both directions", "?before=older&after=newer", chat.MessageQuery{}, nil, 400},
		{"empty cursor", "?after=", chat.MessageQuery{}, nil, 400},
		{"foreign chat", "", chat.MessageQuery{Limit: 20}, status.Error(codes.PermissionDenied, "not a member"), 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeMessagesBackend{err: tt.err}
			resp := callMessages(backend, http.MethodGet, tt.query, "", "")
			if resp.Code != tt.wantStatus || backend.query != tt.wantQuery {
				t.Fatalf("status = %d, query = %+v, body = %s", resp.Code, backend.query, resp.Body)
			}
			if tt.wantStatus == 400 && backend.viewer != "" {
				t.Fatal("invalid cursor reached Chat")
			}
			if tt.wantStatus != 200 {
				return
			}
			if backend.viewer != viewerID || backend.chatID != chatID {
				t.Fatalf("unexpected viewer or chat ID: %q, %q", backend.viewer, backend.chatID)
			}
			var page map[string]json.RawMessage
			if err := json.Unmarshal(resp.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if string(page["items"]) != "[]" || string(page["nextCursor"]) != "null" || string(page["syncCursor"]) != `"sync-next"` {
				t.Fatalf("unexpected history page: %s", resp.Body)
			}
		})
	}
}

func callMessages(backend chat.Backend, method, query, body, csrf string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	chat.Handler{Backend: backend}.RegisterRoutes(mux)
	handler := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
		return middleware.Session{UserID: viewerID, CSRFToken: "csrf"}, nil
	}, mux)
	req := httptest.NewRequest(method, "/api/v1/chats/"+chatID+"/messages"+query, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	return resp
}

type fakeMessagesBackend struct {
	chat.Backend
	viewer, chatID string
	query          chat.MessageQuery
	err            error
}

func (b *fakeMessagesBackend) ListMessages(_ context.Context, userID, id string, query chat.MessageQuery) (chat.MessagePage, error) {
	b.viewer, b.chatID, b.query = userID, id, query
	return chat.MessagePage{SyncCursor: "sync-next"}, b.err
}
