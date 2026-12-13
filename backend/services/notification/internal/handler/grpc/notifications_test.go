package grpc_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	notificationgrpc "github.com/lasagna67/mirea-match/backend/services/notification/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const userID = "d48b72dd-f191-4d2a-abb8-13213955e996"

func TestListNotificationsOverGRPC(t *testing.T) {
	const notificationID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95"
	createdAt := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	readAt := createdAt.Add(time.Minute)
	eventID := "692eb923-518b-4b6a-9c44-71ac6727497e"
	nextCursor, emptyContent := "next-page", ""
	handler := notificationgrpc.New(notificationServiceStub{list: func(_ context.Context, req service.ListRequest) (service.NotificationPage, error) {
		want := service.ListRequest{UserID: userID, UnreadOnly: true, Cursor: "first-page", Limit: 20}
		if req != want {
			return service.NotificationPage{}, fmt.Errorf("list request = %+v, want %+v", req, want)
		}
		return service.NotificationPage{
			NextCursor: &nextCursor,
			Items: []domain.Notification{
				{ID: notificationID, CategoryCode: "new_event", Title: "New event", CreatedAt: createdAt,
					Payload: domain.NotificationContext{EventID: &eventID}},
				{ID: "cdd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95", CategoryCode: "new_event", Title: "Earlier event",
					Content: &emptyContent, CreatedAt: createdAt, ReadAt: &readAt},
			},
		}, nil
	}})
	client := newNotificationTestClient(t, handler)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	response, err := client.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{
		UserId: userID, UnreadOnly: true, Cursor: "first-page",
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.NextCursor == nil || *response.NextCursor != nextCursor || len(response.Items) != 2 {
		t.Fatalf("unexpected page: %v", response)
	}
	first, second := response.Items[0], response.Items[1]
	if first.NotificationId != notificationID || first.CategoryCode != "new_event" || first.Title != "New event" ||
		first.Content != nil || first.ReadAt != nil || first.GetPayload().EventId == nil ||
		first.GetPayload().GetEventId() != eventID || !first.CreatedAt.AsTime().Equal(createdAt) {
		t.Fatalf("unexpected first notification: %v", first)
	}
	if second.Content == nil || *second.Content != "" || second.ReadAt == nil || !second.ReadAt.AsTime().Equal(readAt) {
		t.Fatalf("unexpected second notification: %v", second)
	}
}

func TestListNotificationsRejectsInvalidRequest(t *testing.T) {
	handler := notificationgrpc.New(notificationServiceStub{list: func(context.Context, service.ListRequest) (service.NotificationPage, error) {
		t.Fatal("invalid request reached the service")
		return service.NotificationPage{}, nil
	}})
	for _, tt := range []struct {
		name  string
		req   *notificationv1.ListNotificationsRequest
		code  codes.Code
		field string
	}{
		{"missing request", nil, codes.Unauthenticated, ""},
		{"invalid user ID", &notificationv1.ListNotificationsRequest{UserId: "bad-id"}, codes.Unauthenticated, ""},
		{"negative limit", &notificationv1.ListNotificationsRequest{UserId: userID, Limit: -1}, codes.InvalidArgument, "limit"},
		{"limit too large", &notificationv1.ListNotificationsRequest{UserId: userID, Limit: 101}, codes.InvalidArgument, "limit"},
		{"cursor too long", &notificationv1.ListNotificationsRequest{UserId: userID, Cursor: strings.Repeat("ё", 2049)}, codes.InvalidArgument, "cursor"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := handler.ListNotifications(t.Context(), tt.req)
			checkStatus(t, err, tt.code, tt.field)
		})
	}
}

func TestListNotificationsServiceErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		err   error
		code  codes.Code
		field string
	}{
		{"invalid cursor", fmt.Errorf("read page: %w", domain.ValidationError{Field: "cursor"}), codes.InvalidArgument, "cursor"},
		{"missing notification", domain.ErrNotificationNotFound, codes.NotFound, ""},
		{"missing category", domain.ErrCategoryNotFound, codes.NotFound, ""},
		{"missing subscription", domain.ErrPushSubscriptionNotFound, codes.NotFound, ""},
		{"subscription already belongs to another account", domain.ErrPushSubscriptionConflict, codes.AlreadyExists, ""},
		{"forbidden", domain.ErrForbidden, codes.PermissionDenied, ""},
		{"canceled", context.Canceled, codes.Canceled, ""},
		{"deadline", context.DeadlineExceeded, codes.DeadlineExceeded, ""},
		{"unknown failure", errors.New("private upstream error"), codes.Internal, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			handler := notificationgrpc.New(notificationServiceStub{list: func(context.Context, service.ListRequest) (service.NotificationPage, error) {
				return service.NotificationPage{}, tt.err
			}})
			_, err := handler.ListNotifications(t.Context(), &notificationv1.ListNotificationsRequest{UserId: userID, Limit: 100})
			checkStatus(t, err, tt.code, tt.field)
			if strings.Contains(status.Convert(err).Message(), "private upstream") {
				t.Fatal("upstream error was exposed")
			}
		})
	}
}

func newNotificationTestClient(t *testing.T, handler notificationv1.NotificationServiceServer) notificationv1.NotificationServiceClient {
	t.Helper()
	listener := bufconn.Listen(1024 * 1024)
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	notificationv1.RegisterNotificationServiceServer(server, handler)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///notification-test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return notificationv1.NewNotificationServiceClient(conn)
}

func checkStatus(t *testing.T, err error, code codes.Code, field string) {
	t.Helper()
	result := status.Convert(err)
	if result.Code() != code {
		t.Fatalf("gRPC status = %v, want %s", result, code)
	}
	if field == "" {
		return
	}
	details := result.Details()
	if len(details) != 1 {
		t.Fatalf("unexpected validation details: %v", details)
	}
	badRequest, ok := details[0].(*errdetails.BadRequest)
	if !ok || len(badRequest.GetFieldViolations()) != 1 || badRequest.GetFieldViolations()[0].GetField() != field {
		t.Fatalf("unexpected validation details: %v, want field %q", details, field)
	}
}

type notificationServiceStub struct {
	list     func(context.Context, service.ListRequest) (service.NotificationPage, error)
	markRead func(context.Context, string, string) error
}

func (s notificationServiceStub) ListNotifications(ctx context.Context, req service.ListRequest) (service.NotificationPage, error) {
	return s.list(ctx, req)
}

func (s notificationServiceStub) MarkNotificationRead(ctx context.Context, userID, notificationID string) error {
	return s.markRead(ctx, userID, notificationID)
}

func (notificationServiceStub) ListNotificationSettings(context.Context, string) ([]service.NotificationSetting, error) {
	panic("unexpected notification settings request")
}

func (notificationServiceStub) SetNotificationEnabled(context.Context, domain.CategorySetting) (service.NotificationSetting, error) {
	panic("unexpected notification setting update")
}

func (notificationServiceStub) UpsertPushSubscription(context.Context, domain.PushSubscription) (string, error) {
	panic("unexpected push subscription update")
}

func (notificationServiceStub) DeletePushSubscription(context.Context, string, string) error {
	panic("unexpected push subscription deletion")
}

func (notificationServiceStub) MarkAllNotificationsRead(context.Context, string) error {
	panic("unexpected read-all request")
}
