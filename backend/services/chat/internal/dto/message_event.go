package dto

import "time"

type MessageEvent struct {
	MessageID       string    `json:"message_id"`
	ChatID          string    `json:"chat_id"`
	SenderID        string    `json:"sender_id"`
	ClientMessageID string    `json:"client_message_id"`
	ReplyToID       *string   `json:"reply_to_id,omitempty"`
	Text            string    `json:"text"`
	CreatedAt       time.Time `json:"created_at"`
}
