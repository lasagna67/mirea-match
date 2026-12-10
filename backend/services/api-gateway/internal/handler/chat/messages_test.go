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

const (
	messageID       = "7f4e3e1a-e2ec-4ec3-8ac1-a8fc55ce8254"
	clientMessageID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc90"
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

func TestSendMessage(t *testing.T) {
	const payload = `{"clientMessageId":"` + clientMessageID + `","text":" Привет! ","replyToId":"` + messageID + `"}`
	tests := []struct {
		name, body, csrf string
		created          bool
		err              error
		wantStatus       int
		wantCall         bool
	}{
		{"created", payload, "csrf", true, nil, 201, true},
		{"safe retry", payload, "csrf", false, nil, 200, true},
		{"reuse with other text", payload, "csrf", false, status.Error(codes.AlreadyExists, "different text"), 409, true},
		{"missing CSRF", payload, "", false, nil, 403, false},
		{"blank text", strings.Replace(payload, " Привет! ", "   ", 1), "csrf", false, nil, 422, false},
		{"null reply", strings.Replace(payload, `"`+messageID+`"`, "null", 1), "csrf", false, nil, 422, false},
		{"unexpected sender property", strings.Replace(payload, "{", `{"senderUserId":"untrusted",`, 1), "csrf", false, nil, 400, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := &fakeMessagesBackend{created: tt.created, err: tt.err}
			resp := callMessages(backend, http.MethodPost, "", tt.body, tt.csrf)
			if resp.Code != tt.wantStatus || (backend.viewer != "") != tt.wantCall {
				t.Fatalf("status = %d, viewer = %q, body = %s", resp.Code, backend.viewer, resp.Body)
			}
			if !tt.wantCall {
				return
			}
			if backend.viewer != viewerID || backend.chatID != chatID || backend.input.ClientMessageID != clientMessageID ||
				backend.input.ReplyToID == nil || *backend.input.ReplyToID != messageID || backend.input.Text != " Привет! " {
				t.Fatalf("unexpected request to Chat: viewer = %q, chat = %q, input = %+v", backend.viewer, backend.chatID, backend.input)
			}
			if tt.wantStatus == 409 {
				return
			}
			var result chat.Message
			if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.MessageID != messageID || result.SenderUserID != viewerID || result.SentAt.Format("Z07:00") != "Z" {
				t.Fatalf("unexpected response: %s", resp.Body)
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
	input          chat.SendMessageInput
	err            error
	created        bool
}

func (b *fakeMessagesBackend) ListMessages(_ context.Context, userID, id string, query chat.MessageQuery) (chat.MessagePage, error) {
	b.viewer, b.chatID, b.query = userID, id, query
	return chat.MessagePage{SyncCursor: "sync-next"}, b.err
}

func (b *fakeMessagesBackend) SendMessage(_ context.Context, userID, id string, input chat.SendMessageInput) (chat.Message, bool, error) {
	b.viewer, b.chatID, b.input = userID, id, input
	return chat.Message{
		MessageID: messageID, ChatID: id, SenderUserID: userID, ClientMessageID: input.ClientMessageID,
		Text: input.Text, ReplyToID: input.ReplyToID, SentAt: newChat().CreatedAt,
	}, b.created, b.err
}
