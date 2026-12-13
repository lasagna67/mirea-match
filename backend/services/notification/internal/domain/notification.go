package domain

import "time"

type Notification struct {
	ID           string
	ReceiverID   string
	CategoryCode string
	Title        string
	Content      *string
	Payload      NotificationContext
	CreatedAt    time.Time
	ReadAt       *time.Time
}

func (n Notification) Validate() error {
	switch {
	case !ValidID(n.ID):
		return ValidationError{Field: "notificationId"}
	case !ValidID(n.ReceiverID):
		return ValidationError{Field: "receiverId"}
	case !validCategoryCode(n.CategoryCode):
		return ValidationError{Field: "categoryCode"}
	case n.Title == "" || !validTextLength(n.Title, 120):
		return ValidationError{Field: "title"}
	case n.Content != nil && !validTextLength(*n.Content, 500):
		return ValidationError{Field: "content"}
	case n.CreatedAt.IsZero():
		return ValidationError{Field: "createdAt"}
	case n.ReadAt != nil && (n.ReadAt.IsZero() || n.ReadAt.Before(n.CreatedAt)):
		return ValidationError{Field: "readAt"}
	default:
		return n.Payload.Validate()
	}
}

type NotificationContext struct {
	UserID    *string `json:"userId,omitempty"`
	EventID   *string `json:"eventId,omitempty"`
	MatchID   *string `json:"matchId,omitempty"`
	ChatID    *string `json:"chatId,omitempty"`
	MessageID *string `json:"messageId,omitempty"`
	ReportID  *string `json:"reportId,omitempty"`
}

func (c NotificationContext) Validate() error {
	for _, field := range []struct {
		name string
		id   *string
	}{
		{"payload.userId", c.UserID},
		{"payload.eventId", c.EventID},
		{"payload.matchId", c.MatchID},
		{"payload.chatId", c.ChatID},
		{"payload.messageId", c.MessageID},
		{"payload.reportId", c.ReportID},
	} {
		if field.id != nil && !ValidID(*field.id) {
			return ValidationError{Field: field.name}
		}
	}
	return nil
}
