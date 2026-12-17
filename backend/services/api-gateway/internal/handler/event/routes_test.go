package event_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	eventID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	adminID = "d48b72dd-f191-4d2a-abb8-13213955e996"
)

func TestEventWriteInput(t *testing.T) {
	const valid = `{"title":"Хакатон","description":"После пар","date":"2027-01-20"}`
	for _, tt := range []struct {
		name, method, body string
		keys               []string
		want               int
	}{
		{"valid create", "POST", valid, []string{"event-key"}, 503},
		{"duplicate key", "POST", valid, []string{"one", "two"}, 400},
		{"unknown property", "POST", `{"authorId":"untrusted"}`, nil, 400},
		{"missing required fields", "POST", `{"date":"2027-01-20"}`, nil, 422},
		{"invalid date", "PATCH", `{"date":"2027-02-29"}`, nil, 422},
		{"empty patch", "PATCH", `{}`, nil, 422},
		{"null tags", "PATCH", `{"tagIds":null}`, nil, 422},
		{"empty tags", "PATCH", `{"tagIds":[]}`, nil, 503},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/events"
			if tt.method == http.MethodPatch {
				path += "/" + eventID
			}
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-CSRF-Token", "csrf")
			for _, key := range tt.keys {
				req.Header.Add("Idempotency-Key", key)
			}
			resp := callEventRoute(event.Handler{}, req, "ADMIN")
			if resp.Code != tt.want {
				t.Fatalf("unexpected response: %d %s", resp.Code, resp.Body)
			}
		})
	}
}

func TestOpenEventMemberChat(t *testing.T) {
	const studentID = "78823658-a9dd-4f75-b38a-a4309ec0116a"
	const chatID = "16d9d59d-b262-4aaa-8256-012f477cf109"
	path := "/api/v1/events/" + eventID + "/members/" + studentID + "/chat"
	for _, tt := range []struct {
		name, role, csrf string
		created, wired   bool
		err              error
		want             int
	}{
		{"student", "STUDENT", "csrf", false, true, nil, 403},
		{"no csrf", "ADMIN", "", false, true, nil, 403},
		{"no adapter", "ADMIN", "csrf", false, false, nil, 503},
		{"another organizer", "ADMIN", "csrf", false, true, status.Error(codes.PermissionDenied, "forbidden"), 403},
		{"not a member", "ADMIN", "csrf", false, true, status.Error(codes.NotFound, "missing"), 404},
		{"new chat", "ADMIN", "csrf", true, true, nil, 201},
		{"existing chat", "ADMIN", "csrf", false, true, nil, 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			handler := event.Handler{}
			if tt.wired {
				handler.MemberChat = memberChatFunc(func(_ context.Context, author, resource, student string) (httpdto.Chat, bool, error) {
					called = true
					if author != adminID || resource != eventID || student != studentID {
						t.Errorf("unexpected chat arguments: %q %q %q", author, resource, student)
					}
					return httpdto.Chat{
						ChatID: chatID, EventID: eventID, CreatedAt: time.Date(2027, 1, 20, 10, 0, 0, 0, time.UTC),
						Participant: httpdto.UserPreview{UserID: studentID, DisplayName: "Студент"},
					}, tt.created, tt.err
				})
			}
			req := httptest.NewRequest(http.MethodPost, path, nil)
			req.Header.Set("X-CSRF-Token", tt.csrf)
			resp := callEventRoute(handler, req, tt.role)
			wantCall := tt.wired && tt.role == "ADMIN" && tt.csrf != ""
			if resp.Code != tt.want || called != wantCall ||
				tt.created && resp.Header().Get("Location") != "/api/v1/chats/"+chatID {
				t.Fatalf("unexpected response (backend call: %t): %d %v %s", called, resp.Code, resp.Header(), resp.Body)
			}
			if resp.Code == http.StatusOK || resp.Code == http.StatusCreated {
				var body map[string]json.RawMessage
				if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if string(body["unreadCount"]) != "0" || string(body["peerLastReadMessageId"]) != "null" {
					t.Fatalf("unexpected read state: %s", resp.Body)
				}
			}
		})
	}
}

type memberChatFunc func(context.Context, string, string, string) (httpdto.Chat, bool, error)

func (f memberChatFunc) OpenMemberChat(ctx context.Context, admin, event, student string) (httpdto.Chat, bool, error) {
	return f(ctx, admin, event, student)
}

func callEventRoute(handler event.Handler, req *http.Request, role string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "access"})
	route := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
		return middleware.Session{UserID: adminID, Roles: []string{role}, CSRFToken: "csrf"}, nil
	}, mux)
	resp := httptest.NewRecorder()
	route.ServeHTTP(resp, req)
	return resp
}

type deleteBackend struct {
	event.Backend
	called bool
	err    error
}

func (b *deleteBackend) DeleteEvent(_ context.Context, author, id string) error {
	b.called = true
	if author != adminID || id != eventID {
		return status.Error(codes.Internal, "unexpected IDs")
	}
	return b.err
}

func TestDeleteEvent(t *testing.T) {
	for _, tt := range []struct {
		role, csrf, id string
		err            error
		want           int
		called         bool
	}{
		{"ADMIN", "csrf", eventID, nil, 204, true},
		{"TEACHER", "csrf", eventID, nil, 204, true},
		{"STUDENT", "csrf", eventID, nil, 403, false},
		{"ADMIN", "", eventID, nil, 403, false},
		{"ADMIN", "csrf", "invalid", nil, 400, false},
		{"ADMIN", "csrf", eventID, status.Error(codes.PermissionDenied, "forbidden"), 403, true},
		{"TEACHER", "csrf", eventID, status.Error(codes.NotFound, "missing"), 404, true},
	} {
		b := &deleteBackend{err: tt.err}
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/events/"+tt.id, nil)
		req.Header.Set("X-CSRF-Token", tt.csrf)
		resp := callEventRoute(event.Handler{Backend: b}, req, tt.role)
		if resp.Code != tt.want || b.called != tt.called || (tt.want == 204 && resp.Body.Len() != 0) {
			t.Errorf("%+v: got %d %s, called=%v", tt, resp.Code, resp.Body, b.called)
		}
	}
}

func TestRejectEventMemberRequiresTeacherAndCSRF(t *testing.T) {
	const studentID = "78823658-a9dd-4f75-b38a-a4309ec0116a"
	for _, tt := range []struct {
		role, csrf string
		want       int
	}{
		{"STUDENT", "csrf", http.StatusForbidden},
		{"ADMIN", "csrf", http.StatusForbidden},
		{"TEACHER", "", http.StatusForbidden},
		{"TEACHER", "csrf", http.StatusServiceUnavailable},
	} {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/events/"+eventID+"/members/"+studentID, nil)
		req.Header.Set("X-CSRF-Token", tt.csrf)
		if resp := callEventRoute(event.Handler{}, req, tt.role); resp.Code != tt.want {
			t.Errorf("%+v: got %d %s", tt, resp.Code, resp.Body)
		}
	}
}
