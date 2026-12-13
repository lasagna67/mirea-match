package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestNotificationListOverGRPC(t *testing.T) {
	notifications := &gatewayNotificationServer{calls: make(chan notificationListCall, 8)}
	app := newNotificationTestApp(t, notifications)
	call := func(query, session string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications"+query, nil)
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: session})
		}
		response := httptest.NewRecorder()
		app.infra.server.Mux().ServeHTTP(response, req)
		if response.Code != want {
			t.Fatalf("GET query %q: status = %d, want %d, body = %s", query, response.Code, want, response.Body)
		}
		return response
	}

	call("", "", http.StatusUnauthorized)
	call("", "invalid", http.StatusUnauthorized)
	for _, query := range []string{"?unread=1", "?unread=true&unread=false", "?cursor=", "?limit=0", "?limit=101"} {
		call(query, "test-session", http.StatusBadRequest)
	}
	if len(notifications.calls) != 0 {
		t.Fatal("invalid HTTP request reached Notification")
	}

	response := call("?unread=true&limit=1&userId="+testEventID, "test-session", http.StatusOK)
	got := <-notifications.calls
	if got.request.GetUserId() != eventActorID || !got.request.GetUnreadOnly() || got.request.GetLimit() != 1 || got.request.GetCursor() != "" ||
		got.requestID == "" || got.requestID != response.Header().Get("X-Request-ID") || !got.hasDeadline {
		t.Fatalf("unexpected Notification request: %v", got)
	}
	var page struct {
		Items       []map[string]json.RawMessage `json:"items"`
		NextCursor  *string                      `json:"nextCursor"`
		UnreadCount int64                        `json:"unreadCount"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.UnreadCount != 7 || len(page.Items) != 1 || page.NextCursor == nil || *page.NextCursor != "next-page" {
		t.Fatalf("unexpected page: %s", response.Body)
	}
	item := page.Items[0]
	if string(item["readAt"]) != "null" || item["content"] != nil ||
		string(item["createdAt"]) != `"2026-12-12T10:00:00Z"` || string(item["payload"]) != `{"eventId":"`+testEventID+`"}` {
		t.Fatalf("unexpected item: %s", response.Body)
	}

	response = call("?unread=false&cursor=next-page", "test-session", http.StatusOK)
	got = <-notifications.calls
	if got.request.GetUnreadOnly() || got.request.GetLimit() != 20 || got.request.GetCursor() != "next-page" {
		t.Fatalf("unexpected next page request: %v", got.request)
	}
	if response.Body.String() != "{\"items\":[],\"nextCursor\":null,\"unreadCount\":0}\n" {
		t.Fatalf("unexpected empty page: %s", response.Body)
	}
	call("?cursor=invalid", "test-session", http.StatusBadRequest)
	call("?cursor=unavailable", "test-session", http.StatusServiceUnavailable)
	call("?cursor=malformed", "test-session", http.StatusServiceUnavailable)
}

const (
	readableNotificationID    = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95"
	missingNotificationID     = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc96"
	foreignNotificationID     = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc97"
	unavailableNotificationID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc98"
)

func TestMarkNotificationReadOverGRPC(t *testing.T) {
	notifications := &gatewayNotificationServer{readCalls: make(chan notificationReadCall, 1)}
	app := newNotificationTestApp(t, notifications)
	for _, tt := range []struct {
		name    string
		id      string
		session string
		csrf    []string
		want    int
		wantRPC bool
	}{
		{"missing session", readableNotificationID, "", []string{"test-csrf"}, 401, false},
		{"invalid session", readableNotificationID, "invalid", []string{"test-csrf"}, 401, false},
		{"missing CSRF", readableNotificationID, "test-session", nil, 403, false},
		{"wrong CSRF", readableNotificationID, "test-session", []string{"wrong"}, 403, false},
		{"duplicate CSRF", readableNotificationID, "test-session", []string{"test-csrf", "test-csrf"}, 403, false},
		{"invalid UUID", "invalid", "test-session", []string{"test-csrf"}, 404, false},
		{"read", readableNotificationID, "test-session", []string{"test-csrf"}, 204, true},
		{"repeat", readableNotificationID, "test-session", []string{"test-csrf"}, 204, true},
		{"missing notification", missingNotificationID, "test-session", []string{"test-csrf"}, 404, true},
		{"foreign notification", foreignNotificationID, "test-session", []string{"test-csrf"}, 403, true},
		{"unavailable service", unavailableNotificationID, "test-session", []string{"test-csrf"}, 503, true},
		{"unimplemented RPC", testEventID, "test-session", []string{"test-csrf"}, 503, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/notifications/" + tt.id + "/read?userId=" + testEventID
			req := httptest.NewRequest(http.MethodPut, path, nil)
			if tt.session != "" {
				req.AddCookie(&http.Cookie{Name: "matcher_session", Value: tt.session})
			}
			for _, token := range tt.csrf {
				req.Header.Add("X-CSRF-Token", token)
			}
			response := httptest.NewRecorder()
			app.infra.server.Mux().ServeHTTP(response, req)
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tt.want, response.Body)
			}
			if tt.want == http.StatusNoContent && (response.Body.Len() != 0 || response.Header().Get("Cache-Control") != "no-store") {
				t.Fatalf("invalid 204 response: headers = %v, body = %s", response.Header(), response.Body)
			}
			select {
			case call := <-notifications.readCalls:
				if !tt.wantRPC || call.request.GetUserId() != eventActorID || call.request.GetNotificationId() != tt.id ||
					!call.hasDeadline || call.requestID == "" || call.requestID != response.Header().Get("X-Request-ID") {
					t.Fatalf("unexpected Notification request: %v", call)
				}
			default:
				if tt.wantRPC {
					t.Fatal("expected a Notification request")
				}
			}
		})
	}
}

func newNotificationTestApp(t *testing.T, notifications notificationv1.NotificationServiceServer) *App {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	authv1.RegisterAuthServiceServer(server, testSessionAuthServer{})
	notificationv1.RegisterNotificationServiceServer(server, notifications)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	t.Setenv("API_GATEWAY_AUTH_GRPC_ADDR", listener.Addr().String())
	t.Setenv("API_GATEWAY_NOTIFICATION_GRPC_ADDR", listener.Addr().String())
	return newTestApp(t, "127.0.0.1", "0")
}

type notificationListCall struct {
	request     *notificationv1.ListNotificationsRequest
	requestID   string
	hasDeadline bool
}

type notificationReadCall struct {
	request     *notificationv1.MarkNotificationReadRequest
	requestID   string
	hasDeadline bool
}

type gatewayNotificationServer struct {
	notificationv1.UnimplementedNotificationServiceServer
	calls     chan notificationListCall
	readCalls chan notificationReadCall
}

func (s *gatewayNotificationServer) ListNotifications(ctx context.Context, req *notificationv1.ListNotificationsRequest) (*notificationv1.ListNotificationsResponse, error) {
	_, deadline := ctx.Deadline()
	call := notificationListCall{request: req, hasDeadline: deadline}
	if ids := metadata.ValueFromIncomingContext(ctx, "x-request-id"); len(ids) == 1 {
		call.requestID = ids[0]
	}
	s.calls <- call

	switch req.GetCursor() {
	case "next-page":
		return &notificationv1.ListNotificationsResponse{}, nil
	case "invalid":
		invalid, err := status.New(codes.InvalidArgument, "invalid cursor").WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "cursor"}},
		})
		if err != nil {
			return nil, err
		}
		return nil, invalid.Err()
	case "unavailable":
		return nil, status.Error(codes.Unavailable, "unavailable")
	case "malformed":
		return &notificationv1.ListNotificationsResponse{Items: []*notificationv1.Notification{{}}}, nil
	}
	next := "next-page"
	id := testEventID
	return &notificationv1.ListNotificationsResponse{
		NextCursor: &next, UnreadCount: 7,
		Items: []*notificationv1.Notification{{
			NotificationId: "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc95", CategoryCode: "new_event", Title: "New event",
			CreatedAt: timestamppb.New(time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)),
			Payload:   &notificationv1.NotificationContext{EventId: &id},
		}},
	}, nil
}

func (s *gatewayNotificationServer) MarkNotificationRead(ctx context.Context, req *notificationv1.MarkNotificationReadRequest) (*notificationv1.MarkNotificationReadResponse, error) {
	_, deadline := ctx.Deadline()
	call := notificationReadCall{request: req, hasDeadline: deadline}
	if ids := metadata.ValueFromIncomingContext(ctx, "x-request-id"); len(ids) == 1 {
		call.requestID = ids[0]
	}
	s.readCalls <- call
	switch req.GetNotificationId() {
	case readableNotificationID:
		return &notificationv1.MarkNotificationReadResponse{}, nil
	case missingNotificationID:
		return nil, status.Error(codes.NotFound, "notification missing")
	case foreignNotificationID:
		return nil, status.Error(codes.PermissionDenied, "notification belongs to another account")
	case unavailableNotificationID:
		return nil, status.Error(codes.Unavailable, "unavailable")
	default:
		return s.UnimplementedNotificationServiceServer.MarkNotificationRead(ctx, req)
	}
}

func (s *gatewayNotificationServer) MarkAllNotificationsRead(ctx context.Context, req *notificationv1.MarkAllNotificationsReadRequest) (*notificationv1.MarkAllNotificationsReadResponse, error) {
	if req.GetUserId() != eventActorID {
		return nil, status.Error(codes.PermissionDenied, "wrong receiver")
	}
	return &notificationv1.MarkAllNotificationsReadResponse{}, nil
}

func TestMarkAllNotificationsReadOverGRPC(t *testing.T) {
	app := newNotificationTestApp(t, &gatewayNotificationServer{})
	for _, tc := range []struct {
		session, csrf string
		want          int
	}{
		{"", "", 401}, {"test-session", "", 403}, {"test-session", "test-csrf", 204},
	} {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/read-all?userId="+testEventID, nil)
		if tc.session != "" {
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: tc.session})
		}
		req.Header.Set("X-CSRF-Token", tc.csrf)
		resp := httptest.NewRecorder()
		app.infra.server.Mux().ServeHTTP(resp, req)
		if resp.Code != tc.want || (tc.want == 204 && resp.Body.Len() != 0) {
			t.Fatalf("want %d got %d %s", tc.want, resp.Code, resp.Body)
		}
	}
}
