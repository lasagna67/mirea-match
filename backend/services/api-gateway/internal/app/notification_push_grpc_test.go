package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUpsertPushSubscriptionOverGRPC(t *testing.T) {
	server := &gatewayNotificationPushServer{calls: make(chan *notificationv1.UpsertPushSubscriptionRequest, 1)}
	app := newNotificationTestApp(t, server)
	const input = `{"endpoint":"https://push.example.test/device","keys":{"p256dh":"YWJj","auth":"ZGVm"}}`
	for _, tt := range []struct {
		name, body, session, csrf string
		status                    int
		wantRPC                   bool
	}{
		{"missing session", input, "", "test-csrf", 401, false},
		{"missing CSRF", input, "test-session", "", 403, false},
		{"missing keys", `{"endpoint":"https://push.example.test/device"}`, "test-session", "test-csrf", 422, false},
		{"unknown property", `{"endpoint":"https://push.example.test/device","keys":{},"userId":"foreign"}`, "test-session", "test-csrf", 400, false},
		{"unknown key property", `{"endpoint":"https://push.example.test/device","keys":{"unknown":"key"}}`, "test-session", "test-csrf", 400, false},
		{"invalid keys type", `{"endpoint":"https://push.example.test/device","keys":true}`, "test-session", "test-csrf", 400, false},
		{"invalid subscription", strings.Replace(input, "https://", "http://", 1), "test-session", "test-csrf", 422, true},
		{"endpoint conflict", strings.Replace(input, "/device", "/foreign", 1), "test-session", "test-csrf", 409, true},
		{"successful upsert", input, "test-session", "test-csrf", 200, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/me/push-subscriptions?userId=" + testEventID
			request := httptest.NewRequest(http.MethodPut, path, strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			if tt.session != "" {
				request.AddCookie(&http.Cookie{Name: "matcher_session", Value: tt.session})
			}
			if tt.csrf != "" {
				request.Header.Set("X-CSRF-Token", tt.csrf)
			}
			response := httptest.NewRecorder()
			app.infra.server.Mux().ServeHTTP(response, request)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tt.status, response.Body)
			}
			select {
			case sent := <-server.calls:
				if !tt.wantRPC || sent.GetUserId() != eventActorID || sent.GetEndpoint() == "" ||
					sent.GetKeys().GetP256Dh() != "YWJj" || sent.GetKeys().GetAuth() != "ZGVm" {
					t.Fatal("unexpected push subscription RPC request")
				}
			default:
				if tt.wantRPC {
					t.Fatal("expected a push subscription RPC request")
				}
			}
			if tt.status == http.StatusOK && response.Body.String() != "{\"subscriptionId\":\""+testEventID+"\"}\n" {
				t.Fatalf("unexpected subscription receipt: %s", response.Body)
			}
		})
	}
}

const (
	foreignPushSubscriptionID     = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc97"
	unavailablePushSubscriptionID = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc98"
)

func TestDeletePushSubscriptionOverGRPC(t *testing.T) {
	server := &gatewayNotificationPushServer{deletes: make(chan *notificationv1.DeletePushSubscriptionRequest, 1)}
	app := newNotificationTestApp(t, server)
	for _, tt := range []struct {
		name, id, session, csrf string
		status                  int
		wantRPC                 bool
	}{
		{"missing session", testEventID, "", "test-csrf", 401, false},
		{"missing CSRF", testEventID, "test-session", "", 403, false},
		{"malformed ID", "bad-id", "test-session", "test-csrf", 404, false},
		{"foreign subscription", foreignPushSubscriptionID, "test-session", "test-csrf", 403, true},
		{"unavailable backend", unavailablePushSubscriptionID, "test-session", "test-csrf", 503, true},
		{"delete", testEventID, "test-session", "test-csrf", 204, true},
		{"repeat", testEventID, "test-session", "test-csrf", 204, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/me/push-subscriptions/" + tt.id + "?userId=" + testEventID
			request := httptest.NewRequest(http.MethodDelete, path, nil)
			if tt.session != "" {
				request.AddCookie(&http.Cookie{Name: "matcher_session", Value: tt.session})
			}
			if tt.csrf != "" {
				request.Header.Set("X-CSRF-Token", tt.csrf)
			}
			response := httptest.NewRecorder()
			app.infra.server.Mux().ServeHTTP(response, request)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tt.status, response.Body)
			}
			if tt.status == http.StatusNoContent && (response.Body.Len() != 0 || response.Header().Get("Cache-Control") != "no-store") {
				t.Fatalf("invalid 204 response: headers = %v, body = %s", response.Header(), response.Body)
			}
			select {
			case sent := <-server.deletes:
				if !tt.wantRPC || sent.GetUserId() != eventActorID || sent.GetSubscriptionId() != tt.id {
					t.Fatalf("unexpected Notification request: %v", sent)
				}
			default:
				if tt.wantRPC {
					t.Fatal("expected a push subscription RPC request")
				}
			}
		})
	}
}

type gatewayNotificationPushServer struct {
	notificationv1.UnimplementedNotificationServiceServer
	calls   chan *notificationv1.UpsertPushSubscriptionRequest
	deletes chan *notificationv1.DeletePushSubscriptionRequest
}

func (s *gatewayNotificationPushServer) UpsertPushSubscription(_ context.Context, req *notificationv1.UpsertPushSubscriptionRequest) (*notificationv1.UpsertPushSubscriptionResponse, error) {
	s.calls <- req
	if strings.HasSuffix(req.GetEndpoint(), "/foreign") {
		return nil, status.Error(codes.AlreadyExists, "subscription belongs to another account")
	}
	if strings.HasPrefix(req.GetEndpoint(), "http://") {
		invalid, err := status.New(codes.InvalidArgument, "invalid endpoint").WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "endpoint"}},
		})
		if err != nil {
			return nil, err
		}
		return nil, invalid.Err()
	}
	return &notificationv1.UpsertPushSubscriptionResponse{SubscriptionId: testEventID}, nil
}

func (s *gatewayNotificationPushServer) DeletePushSubscription(_ context.Context, req *notificationv1.DeletePushSubscriptionRequest) (*notificationv1.DeletePushSubscriptionResponse, error) {
	s.deletes <- req
	switch req.GetSubscriptionId() {
	case foreignPushSubscriptionID:
		return nil, status.Error(codes.PermissionDenied, "subscription belongs to another account")
	case unavailablePushSubscriptionID:
		return nil, status.Error(codes.Unavailable, "unavailable")
	default:
		return &notificationv1.DeletePushSubscriptionResponse{}, nil
	}
}
