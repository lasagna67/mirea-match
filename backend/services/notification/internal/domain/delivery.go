package domain

import "time"

type PushDelivery struct {
	ID             string
	NotificationID string
	SubscriptionID string
	Attempt        int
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
