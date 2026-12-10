package httpdto

import (
	"time"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
)

// Chat is the public OpenAPI representation shared by the chat and event endpoints.
type Chat struct {
	ChatID                string              `json:"chatId"`
	MatchID               *string             `json:"matchId"`
	EventID               string              `json:"eventId,omitempty"`
	Participant           UserPreview         `json:"participant"`
	CreatedAt             time.Time           `json:"createdAt"`
	LastMessage           *LastMessagePreview `json:"lastMessage"`
	UnreadCount           *int                `json:"unreadCount,omitempty"`
	PeerLastReadMessageID *string             `json:"peerLastReadMessageId,omitempty"`
	ReadOnly              *bool               `json:"readOnly,omitempty"`
}

type LastMessagePreview struct {
	MessageID    string    `json:"messageId"`
	SenderUserID string    `json:"senderUserId"`
	Text         string    `json:"text"`
	SentAt       time.Time `json:"sentAt"`
}

// ForResponse validates the common Chat representation and normalizes its timestamps.
func (c Chat) ForResponse() (Chat, bool) {
	if !httpinput.IsUUID(c.ChatID) || !httpinput.IsUUID(c.Participant.UserID) || c.Participant.DisplayName == "" || c.CreatedAt.IsZero() {
		return Chat{}, false
	}
	if c.MatchID != nil && !httpinput.IsUUID(*c.MatchID) {
		return Chat{}, false
	}
	if (c.MatchID == nil || c.EventID != "") && !httpinput.IsUUID(c.EventID) {
		return Chat{}, false
	}
	if c.UnreadCount != nil && *c.UnreadCount < 0 ||
		c.PeerLastReadMessageID != nil && !httpinput.IsUUID(*c.PeerLastReadMessageID) {
		return Chat{}, false
	}
	if c.LastMessage != nil {
		message := *c.LastMessage
		if !httpinput.IsUUID(message.MessageID) || !httpinput.IsUUID(message.SenderUserID) ||
			message.SentAt.IsZero() || utf8.RuneCountInString(message.Text) > 250 {
			return Chat{}, false
		}
		message.SentAt = message.SentAt.UTC()
		c.LastMessage = &message
	}
	c.CreatedAt = c.CreatedAt.UTC()
	return c, true
}
