package chat

import (
	"context"
	"net/http"
)

type Backend interface {
	ListChats(ctx context.Context, userID string, query ListQuery) (Page, error)
	GetChat(ctx context.Context, userID, chatID string) (Chat, error)
	ListMessages(ctx context.Context, userID, chatID string, query MessageQuery) (MessagePage, error)
}

type Handler struct {
	Backend Backend
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/chats", h.list)
	mux.HandleFunc("GET /api/v1/chats/{chatId}", h.get)
	mux.HandleFunc("GET /api/v1/chats/{chatId}/messages", h.listMessages)
}
