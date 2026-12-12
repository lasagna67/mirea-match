package service

import (
	"context"
	"errors"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

const readNotificationID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95"

func TestMarkNotificationReadRejectsInvalidIDs(t *testing.T) {
	notifications := New(notificationRepoStub{markRead: func(context.Context, string, string) error {
		t.Fatal("invalid request reached the repository")
		return nil
	}})
	for _, tt := range []struct {
		userID         string
		notificationID string
		field          string
	}{
		{"", readNotificationID, "userId"},
		{"bad-id", readNotificationID, "userId"},
		{userID, "", "notificationId"},
		{userID, "bad-id", "notificationId"},
	} {
		err := notifications.MarkNotificationRead(t.Context(), tt.userID, tt.notificationID)
		var invalid domain.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != tt.field {
			t.Errorf("error = %v, want invalid field %q", err, tt.field)
		}
	}
}

func TestMarkNotificationReadRepositoryResult(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
	}{
		{"success", nil},
		{"missing notification", domain.ErrNotificationNotFound},
		{"other recipient", domain.ErrForbidden},
		{"deadline", context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			called := false
			notifications := New(notificationRepoStub{markRead: func(gotCtx context.Context, receiver, notification string) error {
				called = true
				if gotCtx != ctx || receiver != userID || notification != readNotificationID {
					t.Fatalf("unexpected repository call for user %q and notification %q", receiver, notification)
				}
				return tt.err
			}})
			err := notifications.MarkNotificationRead(ctx, userID, readNotificationID)
			if !called || !errors.Is(err, tt.err) {
				t.Fatalf("repository called = %t, error = %v, want %v", called, err, tt.err)
			}
		})
	}
}
