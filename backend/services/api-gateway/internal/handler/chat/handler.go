package chat

import (
	"context"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"net/http"
)

type Backend interface {
	ListChats(ctx context.Context, userID string, query ListQuery) (Page, error)
	GetChat(ctx context.Context, userID, chatID string) (Chat, error)
	ListMessages(ctx context.Context, userID, chatID string, query MessageQuery) (MessagePage, error)
	SendMessage(ctx context.Context, userID, chatID string, input SendMessageInput) (result Message, created bool, err error)
	CreateChatForMatch(ctx context.Context, userID, matchID string) (result Chat, created bool, err error)
}

type ReadCursorBackend interface {
	// UpdateReadCursor returns the stored cursor, which can only advance.
	UpdateReadCursor(ctx context.Context, userID, chatID, lastReadMessageID string) (ReadCursor, error)
}

type Handler struct {
	Backend      Backend
	ReadReceipts ReadCursorBackend
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/chats", h.list)
	mux.HandleFunc("POST /api/v1/chats", middleware.RequireCSRF(h.createForMatch))
	mux.HandleFunc("GET /api/v1/chats/{chatId}", h.get)
	mux.HandleFunc("GET /api/v1/chats/{chatId}/messages", h.listMessages)
	mux.HandleFunc("POST /api/v1/chats/{chatId}/messages", middleware.RequireCSRF(h.sendMessage))
	if h.ReadReceipts != nil {
		mux.HandleFunc("PUT /api/v1/chats/{chatId}/read-cursor", middleware.RequireCSRF(h.updateReadCursor))
	}
}
