package service

import "github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"

type ListRequest struct {
	UserID     string
	UnreadOnly bool
	Cursor     string
	Limit      int
}

type NotificationPage struct {
	Items      []domain.Notification
	NextCursor *string
}

type NotificationSetting struct {
	domain.Category
	Enabled bool
}
