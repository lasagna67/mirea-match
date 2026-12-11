package chat

import (
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"time"
)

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

type ReadCursor struct {
	LastReadMessageID string    `json:"lastReadMessageId"`
	UpdatedAt         time.Time `json:"updatedAt"`
}
