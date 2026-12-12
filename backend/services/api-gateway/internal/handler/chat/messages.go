package chat

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	chatID := r.PathValue("chatId")
	if !httpinput.IsUUID(chatID) {
		httpresponse.BadRequest(w, r, "chatId должен быть UUID.")
		return
	}
	query, err := readMessageQuery(r.URL.RawQuery)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	page, err := h.Backend.ListMessages(r.Context(), middleware.UserID(r.Context()), chatID, query)
	if status.Code(err) == codes.PermissionDenied {
		httpresponse.NotFound(w, r)
		return
	}
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound)
		return
	}
	if page.SyncCursor == "" {
		httpresponse.Unavailable(w, r)
		return
	}
	items := make([]Message, 0, len(page.Items))
	for _, item := range page.Items {
		normalized, ok := item.forResponse(chatID)
		if !ok {
			httpresponse.Unavailable(w, r)
			return
		}
		items = append(items, normalized)
	}
	page.Items = items
	httpresponse.JSON(w, http.StatusOK, page)
}

func (m Message) forResponse(chatID string) (Message, bool) {
	if !httpinput.IsUUID(m.MessageID) || !strings.EqualFold(m.ChatID, chatID) ||
		!httpinput.IsUUID(m.SenderUserID) || m.SentAt.IsZero() {
		return Message{}, false
	}
	if m.ClientMessageID != "" && !httpinput.IsUUID(m.ClientMessageID) ||
		m.ReplyToID != nil && !httpinput.IsUUID(*m.ReplyToID) {
		return Message{}, false
	}
	if n := utf8.RuneCountInString(m.Text); n < 1 || n > 1000 {
		return Message{}, false
	}
	m.SentAt = m.SentAt.UTC()
	return m, true
}

func readMessageQuery(raw string) (MessageQuery, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return MessageQuery{}, errors.New("Некорректная строка запроса.")
	}
	before, err := httpinput.ParseCursor(values, "before")
	if err != nil {
		return MessageQuery{}, err
	}
	after, err := httpinput.ParseCursor(values, "after")
	if err != nil {
		return MessageQuery{}, err
	}
	if before != "" && after != "" {
		return MessageQuery{}, errors.New("Нельзя передавать before и after одновременно.")
	}
	limit, err := httpinput.ParseLimit(values)
	return MessageQuery{Before: before, After: after, Limit: limit}, err
}
