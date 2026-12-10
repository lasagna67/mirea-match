package chat

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MessageQuery struct {
	Before string
	After  string
	Limit  int
}

type MessagePage struct {
	Items      []Message `json:"items"`
	NextCursor *string   `json:"nextCursor"`
	SyncCursor string    `json:"syncCursor"`
}

type Message struct {
	MessageID       string    `json:"messageId"`
	ChatID          string    `json:"chatId"`
	SenderUserID    string    `json:"senderUserId"`
	ClientMessageID string    `json:"clientMessageId,omitempty"`
	Text            string    `json:"text"`
	ReplyToID       *string   `json:"replyToId"`
	SentAt          time.Time `json:"sentAt"`
}

type SendMessageInput struct {
	ClientMessageID string  `json:"clientMessageId"`
	Text            string  `json:"text"`
	ReplyToID       *string `json:"replyToId"`
}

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

func (h Handler) sendMessage(w http.ResponseWriter, r *http.Request) {
	chatID := r.PathValue("chatId")
	if !httpinput.IsUUID(chatID) {
		httpresponse.BadRequest(w, r, "chatId должен быть UUID.")
		return
	}
	input, ok := readSendMessage(w, r)
	if !ok {
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	userID := middleware.UserID(r.Context())
	result, created, err := h.Backend.SendMessage(r.Context(), userID, chatID, input)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusTooManyRequests)
		return
	}
	result, ok = result.forResponse(chatID)
	if !ok || !strings.EqualFold(result.SenderUserID, userID) ||
		(result.ClientMessageID != "" && !strings.EqualFold(result.ClientMessageID, input.ClientMessageID)) {
		httpresponse.Unavailable(w, r)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpresponse.JSON(w, status, result)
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

func readSendMessage(w http.ResponseWriter, r *http.Request) (SendMessageInput, bool) {
	var input SendMessageInput
	fields, err := httpinput.DecodeObject(w, r, 16*1024, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return SendMessageInput{}, false
	}
	for name := range fields {
		switch name {
		case "clientMessageId", "text", "replyToId":
		default:
			httpresponse.BadRequest(w, r, "Запрос содержит неизвестное поле.")
			return SendMessageInput{}, false
		}
	}
	var invalid []string
	if !httpinput.IsUUID(input.ClientMessageID) {
		invalid = append(invalid, "clientMessageId")
	}
	if strings.TrimSpace(input.Text) == "" || utf8.RuneCountInString(input.Text) > 1000 {
		invalid = append(invalid, "text")
	}
	if _, exists := fields["replyToId"]; exists && (input.ReplyToID == nil || !httpinput.IsUUID(*input.ReplyToID)) {
		invalid = append(invalid, "replyToId")
	}
	if len(invalid) != 0 {
		httpresponse.ValidationError(w, r, invalid...)
		return SendMessageInput{}, false
	}
	return input, true
}
