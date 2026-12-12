package grpc_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	notificationgrpc "github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/grpc"
	"google.golang.org/grpc/codes"
)

const readableNotificationID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95"

func TestMarkNotificationReadOverGRPC(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		code codes.Code
	}{
		{"success", nil, codes.OK},
		{"missing notification", fmt.Errorf("mark read: %w", domain.ErrNotificationNotFound), codes.NotFound},
		{"foreign notification", domain.ErrForbidden, codes.PermissionDenied},
		{"timeout", context.DeadlineExceeded, codes.DeadlineExceeded},
		{"unknown failure", errors.New("private upstream error"), codes.Internal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			handler := notificationgrpc.New(notificationServiceStub{markRead: func(_ context.Context, user, notification string) error {
				if user != userID || notification != readableNotificationID {
					return fmt.Errorf("unexpected user and notification: %s, %s", user, notification)
				}
				return tt.err
			}})
			client := newNotificationTestClient(t, handler)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			result, err := client.MarkNotificationRead(ctx, &notificationv1.MarkNotificationReadRequest{
				UserId: userID, NotificationId: readableNotificationID,
			})
			checkStatus(t, err, tt.code, "")
			if tt.err == nil && result == nil {
				t.Fatal("expected an empty protobuf response")
			}
		})
	}
}

func TestMarkNotificationReadRejectsInvalidRequest(t *testing.T) {
	handler := notificationgrpc.New(notificationServiceStub{markRead: func(context.Context, string, string) error {
		t.Fatal("invalid request reached the service")
		return nil
	}})
	for _, tt := range []struct {
		name  string
		req   *notificationv1.MarkNotificationReadRequest
		code  codes.Code
		field string
	}{
		{"missing request", nil, codes.Unauthenticated, ""},
		{"invalid user", &notificationv1.MarkNotificationReadRequest{UserId: "bad-id", NotificationId: readableNotificationID}, codes.Unauthenticated, ""},
		{"missing notification", &notificationv1.MarkNotificationReadRequest{UserId: userID}, codes.InvalidArgument, "notificationId"},
		{"invalid notification", &notificationv1.MarkNotificationReadRequest{UserId: userID, NotificationId: "bad-id"}, codes.InvalidArgument, "notificationId"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := handler.MarkNotificationRead(t.Context(), tt.req)
			checkStatus(t, err, tt.code, tt.field)
		})
	}
}
