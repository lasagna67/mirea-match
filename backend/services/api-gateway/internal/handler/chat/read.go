package chat

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Backend interface {
	ListChats(ctx context.Context, userID string, query ListQuery) (Page, error)
	GetChat(ctx context.Context, userID, chatID string) (Chat, error)
	ListMessages(ctx context.Context, userID, chatID string, query MessageQuery) (MessagePage, error)
	SendMessage(ctx context.Context, userID, chatID string, input SendMessageInput) (result Message, created bool, err error)
	CreateChatForMatch(ctx context.Context, userID, matchID string) (result Chat, created bool, err error)
}

type Handler struct {
	Backend      Backend
	ReadReceipts ReadCursorBackend
}

type ListQuery struct {
	Search     string
	Pagination httpinput.Pagination
}

type Page struct {
	Items      []Chat  `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

type Chat = httpdto.Chat
type LastMessagePreview = httpdto.LastMessagePreview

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

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	query, err := readListQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListChats(r.Context(), middleware.UserID(r.Context()), query)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized)
		return
	}
	items := make([]Chat, 0, len(page.Items))
	for _, item := range page.Items {
		normalized, ok := item.ForResponse()
		if !ok {
			httpresponse.Unavailable(w, r)
			return
		}
		items = append(items, normalized)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	chatID := r.PathValue("chatId")
	if !httpinput.IsUUID(chatID) {
		httpresponse.NotFound(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	item, err := h.Backend.GetChat(r.Context(), middleware.UserID(r.Context()), chatID)
	if status.Code(err) == codes.PermissionDenied {
		httpresponse.NotFound(w, r)
		return
	}
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusNotFound)
		return
	}
	item, ok := item.ForResponse()
	if !ok || !strings.EqualFold(item.ChatID, chatID) {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, item)
}

func readListQuery(raw string) (ListQuery, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return ListQuery{}, errors.New("Некорректная строка запроса.")
	}
	pagination, err := httpinput.ParsePagination(values)
	if err != nil {
		return ListQuery{}, err
	}
	if q, exists := values["q"]; exists && (len(q) != 1 || q[0] == "" ||
		!utf8.ValidString(q[0]) || utf8.RuneCountInString(q[0]) > 80) {
		return ListQuery{}, errors.New("q должен иметь одно значение длиной от 1 до 80 символов.")
	}
	return ListQuery{Search: values.Get("q"), Pagination: pagination}, nil
}
