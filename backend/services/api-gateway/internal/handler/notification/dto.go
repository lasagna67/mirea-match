package notification

import (
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
)

type ListQuery struct {
	UserID     string
	UnreadOnly bool
	Pagination httpinput.Pagination
}

type Page struct {
	Items       []Notification `json:"items"`
	NextCursor  *string        `json:"nextCursor"`
	UnreadCount int64          `json:"unreadCount"`
}

type Notification struct {
	NotificationID string              `json:"notificationId"`
	CategoryCode   string              `json:"categoryCode"`
	Title          string              `json:"title"`
	Content        *string             `json:"content,omitempty"`
	Payload        NotificationContext `json:"payload"`
	CreatedAt      time.Time           `json:"createdAt"`
	ReadAt         *time.Time          `json:"readAt"`
}

type NotificationContext struct {
	UserID    *string `json:"userId,omitempty"`
	EventID   *string `json:"eventId,omitempty"`
	MatchID   *string `json:"matchId,omitempty"`
	ChatID    *string `json:"chatId,omitempty"`
	MessageID *string `json:"messageId,omitempty"`
	ReportID  *string `json:"reportId,omitempty"`
}

type Settings struct {
	Items []Setting `json:"items"`
}

type Setting struct {
	CategoryCode   string `json:"categoryCode"`
	Title          string `json:"title"`
	Enabled        bool   `json:"enabled"`
	DefaultEnabled bool   `json:"defaultEnabled"`
}

type PushSubscriptionInput struct {
	Endpoint string                `json:"endpoint"`
	Keys     *PushSubscriptionKeys `json:"keys"`
}

type PushSubscriptionKeys struct {
	P256DH string `json:"p256dh"`
	Auth   string `json:"auth"`
}

type PushSubscriptionReceipt struct {
	SubscriptionID string `json:"subscriptionId"`
}
