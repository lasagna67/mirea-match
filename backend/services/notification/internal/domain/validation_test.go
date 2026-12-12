package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const userID = "d48b72dd-f191-4d2a-abb8-13213955e996"

func TestNotificationValidation(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	before := now.Add(-time.Second)
	empty, longContent := "", strings.Repeat("ё", 501)
	content := strings.Repeat("ё", 500)

	for _, tt := range []struct {
		name  string
		edit  func(*Notification)
		field string
	}{
		{"maximum lengths and unread", func(*Notification) {}, ""},
		{"empty optional content", func(n *Notification) { n.Content = &empty }, ""},
		{"omitted optional content", func(n *Notification) { n.Content = nil }, ""},
		{"invalid notification ID", func(n *Notification) { n.ID = "bad-id" }, "notificationId"},
		{"missing receiver", func(n *Notification) { n.ReceiverID = "" }, "receiverId"},
		{"empty title", func(n *Notification) { n.Title = "" }, "title"},
		{"long title", func(n *Notification) { n.Title += "ё" }, "title"},
		{"long content", func(n *Notification) { n.Content = &longContent }, "content"},
		{"invalid UTF-8", func(n *Notification) { n.Title = "\xff" }, "title"},
		{"missing creation time", func(n *Notification) { n.CreatedAt = time.Time{} }, "createdAt"},
		{"read at creation time", func(n *Notification) { n.ReadAt = &now }, ""},
		{"read before creation", func(n *Notification) { n.ReadAt = &before }, "readAt"},
		{"present but empty context ID", func(n *Notification) { n.Payload.EventID = &empty }, "payload.eventId"},
		{"valid optional context ID", func(n *Notification) {
			eventID := "692eb923-518b-4b6a-9c44-71ac6727497e"
			n.Payload.EventID = &eventID
		}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			notification := Notification{
				ID: "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95", ReceiverID: userID, CategoryCode: "new_event",
				Title: strings.Repeat("ё", 120), Content: &content, CreatedAt: now,
			}
			tt.edit(&notification)
			checkValidationField(t, notification.Validate(), tt.field)
		})
	}
}

func TestCategoryValidation(t *testing.T) {
	for _, tt := range []struct {
		code  string
		field string
	}{
		{"A", ""},
		{"a_" + strings.Repeat("9", 62), ""},
		{strings.Repeat("x", 65), "categoryCode"},
		{"", "categoryCode"},
		{"-bad", "categoryCode"},
		{"new event", "categoryCode"},
	} {
		t.Run(tt.code, func(t *testing.T) {
			checkValidationField(t, (Category{Code: tt.code, Title: "События"}).Validate(), tt.field)
			checkValidationField(t, (CategorySetting{UserID: userID, CategoryCode: tt.code}).Validate(), tt.field)
		})
	}
	checkValidationField(t, (CategorySetting{CategoryCode: "new_event"}).Validate(), "userId")
}

func TestPushSubscriptionValidation(t *testing.T) {
	for _, tt := range []struct {
		name  string
		edit  func(*PushSubscription)
		field string
	}{
		{"new subscription", func(*PushSubscription) {}, ""},
		{"existing subscription", func(s *PushSubscription) { s.ID = userID }, ""},
		{"invalid subscription ID", func(s *PushSubscription) { s.ID = "bad-id" }, "subscriptionId"},
		{"missing owner", func(s *PushSubscription) { s.UserID = "" }, "userId"},
		{"insecure endpoint", func(s *PushSubscription) { s.Endpoint = "http://push.example.test/a" }, "endpoint"},
		{"missing host", func(s *PushSubscription) { s.Endpoint = "https:///a" }, "endpoint"},
		{"unescaped space", func(s *PushSubscription) { s.Endpoint += " " }, "endpoint"},
		{"malformed URI", func(s *PushSubscription) { s.Endpoint = "https://push.example.test/%" }, "endpoint"},
		{"padded key", func(s *PushSubscription) { s.Keys.P256DH += "=" }, ""},
		{"standard base64 alphabet", func(s *PushSubscription) { s.Keys.P256DH = "+/8=" }, "keys.p256dh"},
		{"empty secret", func(s *PushSubscription) { s.Keys.Auth = "" }, "keys.auth"},
		{"newline in secret", func(s *PushSubscription) { s.Keys.Auth += "\n" }, "keys.auth"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			subscription := PushSubscription{
				UserID: userID, Endpoint: "https://push.example.test/subscription?id=123",
				Keys: PushSubscriptionKeys{P256DH: "-_8", Auth: "YWJjZA"},
			}
			tt.edit(&subscription)
			checkValidationField(t, subscription.Validate(), tt.field)
		})
	}
}

func checkValidationField(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" && err == nil {
		return
	}
	var invalid ValidationError
	if want == "" || !errors.As(err, &invalid) || invalid.Field != want {
		t.Fatalf("validation error = %v, want field %q", err, want)
	}
}
