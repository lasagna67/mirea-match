package dto

import "time"

type ChatType string

const (
	ChatTypeDirect ChatType = "DIRECT"
	ChatTypeGroup  ChatType = "GROUP"
)

type CreateChatInput struct {
	// UserID is the participant on whose behalf the chat is created.
	UserID       string
	FirstUserID  string
	SecondUserID string
	Type         ChatType
	MatchID      *string
	EventID      *string
}

type Chat struct {
	ID        string
	Type      ChatType
	MatchID   *string
	EventID   *string
	CreatedAt time.Time
}

type ChatMember struct {
	ChatID            string
	UserID            string
	JoinedAt          time.Time
	LastReadMessageID *string
}

type Message struct {
	ID              string
	ChatID          string
	SenderID        string
	ClientMessageID string
	ReplyToID       *string
	Text            string
	CreatedAt       time.Time
}

type ChatDetails struct {
	Chat
	MemberIDs             []string
	Participant           *Participant
	LastMessage           *MessagePreview
	UnreadCount           int64
	PeerLastReadMessageID *string
}

type Participant struct {
	UserID      string
	DisplayName string
	AvatarURL   *string
}

type MessagePreview struct {
	ID        string
	SenderID  string
	Text      string
	CreatedAt time.Time
}

type PagePosition struct {
	CreatedAt time.Time
	ID        string
}
