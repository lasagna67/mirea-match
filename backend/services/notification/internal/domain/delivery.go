package domain

import (
	"errors"
	"time"
)

var ErrInvalidPush = errors.New("invalid push subscription or payload")

type PushMessage struct {
	NotificationID string              `json:"notificationId"`
	CategoryCode   string              `json:"categoryCode"`
	Title          string              `json:"title"`
	Content        *string             `json:"content"`
	Payload        NotificationContext `json:"payload"`
}

type PushTarget struct {
	Subscription    PushSubscription
	Message         PushMessage
	EnabledOverride *bool
}

type PushDelivery struct {
	ID             string
	NotificationID string
	SubscriptionID string
	Attempt        int
	CreatedAt      time.Time
}

type DeliveryStatus string

const (
	DeliveryPending   DeliveryStatus = "pending"
	DeliverySent      DeliveryStatus = "sent"
	DeliveryFailed    DeliveryStatus = "failed"
	DeliveryCancelled DeliveryStatus = "cancelled"
)

type DeliveryResult struct {
	Status     DeliveryStatus
	RetryAfter time.Duration
}
