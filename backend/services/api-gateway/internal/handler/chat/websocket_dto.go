package chat

import "time"

type socketEvent struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id,omitempty"`
	Payload   any    `json:"payload"`
}

type socketMessage struct {
	ChatID          string    `json:"chatId"`
	MessageID       string    `json:"messageId"`
	SenderUserID    string    `json:"senderUserId"`
	ClientMessageID string    `json:"client_message_id"`
	Text            string    `json:"text"`
	SentAt          time.Time `json:"sentAt"`
	ReplyToID       *string   `json:"replyToId,omitempty"`
}

type socketTyping struct {
	ChatID string `json:"chatId"`
	UserID string `json:"userId"`
}

type socketChatLifecycle struct {
	ChatID string `json:"chatId"`
}

type socketRead struct {
	ChatID            string    `json:"chatId"`
	UserID            string    `json:"userId"`
	LastReadMessageID string    `json:"lastReadMessageId"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type socketErrorPayload struct {
	Error socketErrorDetails `json:"error"`
}

type socketErrorDetails struct {
	Code      string             `json:"code"`
	Message   string             `json:"message"`
	RequestID string             `json:"requestId"`
	Fields    []socketErrorField `json:"fields,omitempty"`
}

type socketErrorField struct {
	Field   string  `json:"field"`
	Code    string  `json:"code"`
	Message *string `json:"message,omitempty"`
}
