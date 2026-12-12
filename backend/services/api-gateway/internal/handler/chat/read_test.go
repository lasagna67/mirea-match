package chat_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	viewerID = "d48b72dd-f191-4d2a-abb8-13213955e996"
	chatID   = "16d9d59d-b262-4aaa-8256-012f477cf109"
	matchID  = "78823658-a9dd-4f75-b38a-a4309ec0116a"
	eventID  = "692eb923-518b-4b6a-9c44-71ac6727497e"
)

func TestListChats(t *testing.T) {
	tests := []struct {
		name, path string
		query      chat.ListQuery
		status     int
	}{
		{"defaults", "/api/v1/chats", chat.ListQuery{Pagination: httpinput.Pagination{Limit: 20}}, 200},
		{"search and pagination", "/api/v1/chats?q=Anna&limit=5&cursor=a%2Bb&userId=untrusted",
			chat.ListQuery{Search: "Anna", Pagination: httpinput.Pagination{Limit: 5, Cursor: "a+b"}}, 200},
		{"repeated search", "/api/v1/chats?q=Anna&q=Maria", chat.ListQuery{}, 400},
		{"invalid limit", "/api/v1/chats?limit=101", chat.ListQuery{}, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeChatBackend{}
			res := callChat(backend, tt.path)
			if res.Code != tt.status || backend.query != tt.query {
				t.Fatalf("status = %d, query = %+v, body = %s", res.Code, backend.query, res.Body)
			}
			if res.Code != 200 {
				if backend.viewer != "" {
					t.Fatal("invalid request reached Chat")
				}
				return
			}
			var page map[string]json.RawMessage
			if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if backend.viewer != viewerID || string(page["items"]) != "[]" || string(page["nextCursor"]) != "null" {
				t.Fatalf("unexpected viewer or page: %q, %s", backend.viewer, res.Body)
			}
		})
	}
}

func TestGetChat(t *testing.T) {
	matched := newChat()
	id := matchID
	matched.MatchID = &id
	fromEvent := newChat()
	fromEvent.EventID = eventID
	fromEvent.LastMessage = &chat.LastMessagePreview{
		MessageID: "32b240ae-3c83-4d5e-a9a8-e18a1c906657", SenderUserID: viewerID,
		Text: "Привет!", SentAt: fromEvent.CreatedAt,
	}
	invalidReadCount := matched
	negative := -1
	invalidReadCount.UnreadCount = &negative
	tests := []struct {
		name, id string
		item     chat.Chat
		err      error
		status   int
	}{
		{"match chat", chatID, matched, nil, 200},
		{"event chat without match", chatID, fromEvent, nil, 200},
		{"unknown chat", chatID, chat.Chat{}, status.Error(codes.NotFound, "missing"), 404},
		{"private chat", chatID, chat.Chat{}, status.Error(codes.PermissionDenied, "not a member"), 404},
		{"invalid ID", "wrong", chat.Chat{}, nil, 404},
		{"no match or event", chatID, newChat(), nil, 200},
		{"negative unread count", chatID, invalidReadCount, nil, 503},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeChatBackend{item: tt.item, err: tt.err}
			res := callChat(backend, "/api/v1/chats/"+tt.id)
			if res.Code != tt.status {
				t.Fatalf("status = %d, want %d, body = %s", res.Code, tt.status, res.Body)
			}
			if tt.id == chatID && (backend.viewer != viewerID || backend.target != chatID) || tt.id != chatID && backend.target != "" {
				t.Fatalf("unexpected backend call: viewer = %q, chat ID = %q", backend.viewer, backend.target)
			}
			if tt.status != 200 {
				return
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if string(body["createdAt"]) != `"2026-12-09T10:00:00Z"` {
				t.Fatalf("expected UTC timestamp: %s", res.Body)
			}
			if tt.item.MatchID != nil {
				if string(body["matchId"]) != `"`+matchID+`"` || string(body["lastMessage"]) != "null" || body["eventId"] != nil {
					t.Fatalf("unexpected match chat: %s", res.Body)
				}
				return
			}
			if tt.item.EventID == "" {
				if string(body["matchId"]) != "null" || body["eventId"] != nil {
					t.Fatalf("unexpected chat without a source: %s", res.Body)
				}
				return
			}
			if string(body["matchId"]) != "null" || string(body["eventId"]) != `"`+eventID+`"` ||
				body["lastMessage"] == nil || string(body["lastMessage"]) == "null" {
				t.Fatalf("unexpected event chat: %s", res.Body)
			}
		})
	}
}

func newChat() chat.Chat {
	return chat.Chat{
		ChatID:      chatID,
		Participant: httpdto.UserPreview{UserID: "86241c13-8213-4477-bc3b-52145d026e82", DisplayName: "Анна"},
		CreatedAt:   time.Date(2026, 12, 9, 13, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}
}

func callChat(backend chat.Backend, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	chat.Handler{Backend: backend}.RegisterRoutes(mux)
	handler := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
		return middleware.Session{UserID: viewerID}, nil
	}, mux)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

type fakeChatBackend struct {
	chat.Backend
	viewer, target string
	query          chat.ListQuery
	item           chat.Chat
	err            error
}

func (b *fakeChatBackend) ListChats(_ context.Context, userID string, query chat.ListQuery) (chat.Page, error) {
	b.viewer, b.query = userID, query
	return chat.Page{}, b.err
}

func (b *fakeChatBackend) GetChat(_ context.Context, userID, id string) (chat.Chat, error) {
	b.viewer, b.target = userID, id
	return b.item, b.err
}
