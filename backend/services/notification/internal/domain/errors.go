package domain

import "errors"

var (
	ErrNotificationNotFound     = errors.New("notification not found")
	ErrCategoryNotFound         = errors.New("notification category not found")
	ErrPushSubscriptionNotFound = errors.New("push subscription not found")
	ErrPushSubscriptionConflict = errors.New("push subscription belongs to another account")
	ErrForbidden                = errors.New("notification operation forbidden")
)

type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field " + e.Field }
