package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNotificationSettingsOverGRPC(t *testing.T) {
	server := &gatewayNotificationSettingsServer{calls: make(chan string, 1)}
	app := newNotificationTestApp(t, server)
	call := func(token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/api/v1/me/notification-settings?userId="+testEventID, nil)
		if token != "" {
			request.AddCookie(&http.Cookie{Name: "matcher_session", Value: token})
		}
		response := httptest.NewRecorder()
		app.infra.server.Mux().ServeHTTP(response, request)
		if response.Code != want {
			t.Fatalf("status = %d, want %d, body = %s", response.Code, want, response.Body)
		}
		return response
	}

	call("", http.StatusUnauthorized)
	call("invalid", http.StatusUnauthorized)
	if len(server.calls) != 0 {
		t.Fatal("unauthenticated request reached Notification")
	}

	response := call("test-session", http.StatusOK)
	select {
	case userID := <-server.calls:
		if userID != eventActorID {
			t.Fatalf("request user ID = %q, want %q", userID, eventActorID)
		}
	default:
		t.Fatal("expected a Notification request")
	}
	var body struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("unexpected settings response: %s", response.Body)
	}
	item := body.Items[0]
	if string(item["categoryCode"]) != `"new_message"` || string(item["title"]) != `"New messages"` ||
		string(item["enabled"]) != "false" || string(item["defaultEnabled"]) != "true" {
		t.Fatalf("unexpected setting: %s", response.Body)
	}
}

func TestNotificationSettingsBackendUnavailable(t *testing.T) {
	server := &gatewayNotificationSettingsServer{}
	app := newNotificationTestApp(t, server)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/me/notification-settings", nil)
	request.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
	response := httptest.NewRecorder()
	app.infra.server.Mux().ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503, body = %s", response.Code, response.Body)
	}
}

func TestSetNotificationEnabledOverGRPC(t *testing.T) {
	server := &gatewayNotificationSettingsServer{updates: make(chan *notificationv1.SetNotificationEnabledRequest, 1)}
	app := newNotificationTestApp(t, server)
	for _, tt := range []struct {
		name, category, body, session, csrf string
		status                              int
		wantRPC                             bool
	}{
		{"missing session", "new_message", `{"enabled":false}`, "", "test-csrf", 401, false},
		{"missing CSRF", "new_message", `{"enabled":false}`, "test-session", "", 403, false},
		{"invalid code", "-bad", `{"enabled":false}`, "test-session", "test-csrf", 422, false},
		{"missing enabled", "new_message", `{}`, "test-session", "test-csrf", 422, false},
		{"null enabled", "new_message", `{"enabled":null}`, "test-session", "test-csrf", 422, false},
		{"malformed JSON", "new_message", `{"enabled":`, "test-session", "test-csrf", 400, false},
		{"wrong type", "new_message", `{"enabled":"false"}`, "test-session", "test-csrf", 400, false},
		{"unknown category", "unknown", `{"enabled":false}`, "test-session", "test-csrf", 404, true},
		{"successful update", "new_message", `{"enabled":false}`, "test-session", "test-csrf", 200, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/me/notification-settings/" + tt.category + "?userId=" + testEventID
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
			case sent := <-server.updates:
				if !tt.wantRPC || sent.GetUserId() != eventActorID || sent.GetCategoryCode() != tt.category ||
					sent.Enabled == nil || sent.GetEnabled() {
					t.Fatalf("unexpected Notification request: %v", sent)
				}
			default:
				if tt.wantRPC {
					t.Fatal("expected a Notification request")
				}
			}
			if tt.status == http.StatusOK && response.Body.String() !=
				"{\"categoryCode\":\"new_message\",\"title\":\"New messages\",\"enabled\":false,\"defaultEnabled\":true}\n" {
				t.Fatalf("unexpected settings response: %s", response.Body)
			}
		})
	}
}

type gatewayNotificationSettingsServer struct {
	notificationv1.UnimplementedNotificationServiceServer
	calls   chan string
	updates chan *notificationv1.SetNotificationEnabledRequest
}

func (s *gatewayNotificationSettingsServer) SetNotificationEnabled(_ context.Context, req *notificationv1.SetNotificationEnabledRequest) (*notificationv1.SetNotificationEnabledResponse, error) {
	s.updates <- req
	if req.GetCategoryCode() == "unknown" {
		return nil, status.Error(codes.NotFound, "unknown category")
	}
	return &notificationv1.SetNotificationEnabledResponse{Setting: &notificationv1.NotificationSetting{
		CategoryCode: req.GetCategoryCode(), Title: "New messages", Enabled: req.GetEnabled(), DefaultEnabled: true,
	}}, nil
}

func (s *gatewayNotificationSettingsServer) ListNotificationSettings(_ context.Context, req *notificationv1.ListNotificationSettingsRequest) (*notificationv1.ListNotificationSettingsResponse, error) {
	if s.calls == nil {
		return nil, status.Error(codes.Unavailable, "unavailable")
	}
	s.calls <- req.GetUserId()
	return &notificationv1.ListNotificationSettingsResponse{Items: []*notificationv1.NotificationSetting{
		{CategoryCode: "new_message", Title: "New messages", Enabled: false, DefaultEnabled: true},
	}}, nil
}
