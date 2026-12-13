package chat

import (
	"context"
	"net/http"

	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
)

type Backend interface {
	ListChats(ctx context.Context, userID string, query ListQuery) (Page, error)
	GetChat(ctx context.Context, userID, chatID string) (Chat, error)
	ListMessages(ctx context.Context, userID, chatID string, query MessageQuery) (MessagePage, error)
}

type Handler struct {
	Backend        Backend
	AllowedOrigins []string
	OpenEventChat  func(ctx context.Context, authorID, eventID, studentID string) (Chat, bool, error)
	streamClient   chatv1.ChatServiceClient
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/chats", h.list)
	mux.HandleFunc("GET /api/v1/chats/{chatId}", h.get)
	mux.HandleFunc("GET /api/v1/chats/{chatId}/messages", h.listMessages)
	mux.HandleFunc("GET /api/v1/ws/chat", h.connectWebSocket)
}
