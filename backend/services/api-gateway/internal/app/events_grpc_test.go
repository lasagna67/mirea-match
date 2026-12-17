package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	eventActorID    = "d48b72dd-f191-4d2a-abb8-13213955e996"
	testEventID     = "692eb923-518b-4b6a-9c44-71ac6727497e"
	eventStudentID  = "78823658-a9dd-4f75-b38a-a4309ec0116a"
	rejectedEventID = "9a205fc7-8150-45a3-bcda-ef5ae0a402d0"
)

func TestEventRoutesOverGRPC(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	eventServer := &testEventServer{calls: make(chan capturedListCall, 1)}
	grpcServer := grpc.NewServer()
	eventv1.RegisterEventServiceServer(grpcServer, eventServer)
	healthpb.RegisterHealthServer(grpcServer, health.NewServer())
	go func() { _ = grpcServer.Serve(listener) }()
	t.Cleanup(grpcServer.Stop)

	t.Setenv("API_GATEWAY_EVENT_GRPC_ADDR", listener.Addr().String())
	app := newTestApp(t, "127.0.0.1", "0")
	mux := http.NewServeMux()
	registerRoutes(mux, routeDependencies{
		verifySession: func(context.Context, string) (middleware.Session, error) {
			return middleware.Session{UserID: eventActorID, CSRFToken: "csrf", Roles: []string{"TEACHER"}}, nil
		},
		events:     event.NewGRPCHandler(app.infra.events, nil),
		profiles:   profile.Handler{Profile: unusedProfileBackend{}, Catalog: unusedProfileBackend{}, Avatar: unusedProfileBackend{}},
		matches:    match.Handler{Backend: unusedMatchBackend{}},
		chats:      chat.Handler{Backend: unusedChatBackend{}},
		moderation: moderation.Handler{Backend: unusedModerationBackend{}},
		checkReady: app.infra.checkEventReady,
	})

	ready := httptest.NewRecorder()
	mux.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if ready.Code != http.StatusOK {
		t.Fatalf("readiness probe failed: %d %s", ready.Code, ready.Body)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events?relation=joined&dateFrom=2027-01-01&dateTo=2027-02-01&limit=5", nil)
	req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("unexpected response: %d %s", resp.Code, resp.Body)
	}

	got := <-eventServer.calls
	if got.query.GetUserId() != eventActorID || got.query.GetRelation() != eventv1.EventRelation_EVENT_RELATION_JOINED ||
		got.query.GetDateFrom() != "2027-01-01" || got.query.GetDateTo() != "2027-02-01" || got.query.GetLimit() != 5 {
		t.Fatalf("unexpected RPC request: %v", got.query)
	}
	if id := resp.Header().Get("X-Request-ID"); id == "" || len(got.requestIDs) != 1 || got.requestIDs[0] != id || !got.hasDeadline {
		t.Fatalf("unexpected RPC metadata: request IDs = %v, HTTP ID = %q, deadline = %t", got.requestIDs, id, got.hasDeadline)
	}

	var page event.Page
	if err := json.Unmarshal(resp.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Title != "Хакатон" || page.Items[0].Organizer.DisplayName != "Анна" ||
		page.NextCursor == nil || *page.NextCursor != "next-page" {
		t.Fatalf("unexpected page: %s", resp.Body)
	}

	const eventPath = "/api/v1/events/" + testEventID
	for _, tt := range []struct {
		method, path, body string
		want               int
		content, location  string
	}{
		{http.MethodGet, eventPath, "", 200, `"description":"Собираемся после пар."`, ""},
		{http.MethodGet, "/api/v1/events/" + rejectedEventID, "", 200, `"rejected":true`, ""},
		{http.MethodPost, "/api/v1/events", `{"title":"Хакатон","description":"Собираемся после пар.","date":"2027-01-20"}`, 201, testEventID, eventPath},
		{http.MethodPatch, eventPath, `{"title":"Очистка тегов","tagIds":[]}`, 200, testEventID, ""},
		{http.MethodPatch, eventPath, `{"title":"Хакатон"}`, 200, testEventID, ""},
		{http.MethodPatch, eventPath, `{"title":"Чужой хакатон"}`, 403, "FORBIDDEN", ""},
		{http.MethodGet, eventPath + "/members?cursor=a%2Bb&limit=5", "", 200, `"joinedAt":"2027-01-01T10:00:00Z"`, ""},
		{http.MethodPut, eventPath + "/members/me", "", 204, "", ""},
		{http.MethodPut, "/api/v1/events/" + rejectedEventID + "/members/me", "", 409, "CONFLICT", ""},
		{http.MethodDelete, eventPath + "/members/me", "", 204, "", ""},
		{http.MethodDelete, eventPath + "/members/" + eventStudentID, "", 204, "", ""},
		{http.MethodDelete, eventPath + "/members/" + eventActorID, "", 403, "FORBIDDEN", ""},
		{http.MethodDelete, eventPath + "/members/invalid", "", 400, "", ""},
	} {
		t.Run(tt.method+" "+tt.path+tt.body, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
			req.Header.Set("X-CSRF-Token", "csrf")
			req.Header.Set("Content-Type", "application/json")
			if tt.method == http.MethodPost {
				req.Header.Set("Idempotency-Key", "event-key")
			}
			resp := httptest.NewRecorder()
			mux.ServeHTTP(resp, req)
			if resp.Code != tt.want || resp.Header().Get("Location") != tt.location ||
				!strings.Contains(resp.Body.String(), tt.content) || tt.want == 204 && resp.Body.Len() != 0 {
				t.Fatalf("unexpected response: %d %v %s", resp.Code, resp.Header(), resp.Body)
			}
		})
	}
}

type capturedListCall struct {
	query       *eventv1.ListEventsRequest
	requestIDs  []string
	hasDeadline bool
}

type testEventServer struct {
	eventv1.UnimplementedEventServiceServer
	calls chan capturedListCall
}

func (s *testEventServer) ListEvents(ctx context.Context, req *eventv1.ListEventsRequest) (*eventv1.ListEventsResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	_, hasDeadline := ctx.Deadline()
	s.calls <- capturedListCall{query: req, requestIDs: md.Get("x-request-id"), hasDeadline: hasDeadline}

	cursor := "next-page"
	return &eventv1.ListEventsResponse{
		Items: []*eventv1.EventCard{{
			EventId: "692eb923-518b-4b6a-9c44-71ac6727497e",
			Title:   "Хакатон",
			Date:    "2027-01-20",
			Organizer: &eventv1.UserPreview{
				UserId:      "d48b72dd-f191-4d2a-abb8-13213955e996",
				DisplayName: "Анна",
			},
		}},
		NextCursor: &cursor,
	}, nil
}

func (s *testEventServer) GetEvent(_ context.Context, req *eventv1.GetEventRequest) (*eventv1.GetEventResponse, error) {
	if req.UserId == eventActorID && req.EventId == rejectedEventID {
		detail := eventDetail()
		detail.Card.EventId = rejectedEventID
		detail.Rejected = true
		return &eventv1.GetEventResponse{Event: detail}, nil
	}
	if req.UserId != eventActorID || req.EventId != testEventID {
		return nil, status.Error(codes.NotFound, "unexpected caller or resource")
	}
	return &eventv1.GetEventResponse{Event: eventDetail()}, nil
}

func (s *testEventServer) CreateEvent(_ context.Context, req *eventv1.CreateEventRequest) (*eventv1.CreateEventResponse, error) {
	if len(req.AuthorRoles) != 1 || req.AuthorRoles[0] != "TEACHER" {
		return nil, status.Error(codes.PermissionDenied, "unexpected organizer roles")
	}
	if req.AuthorId != eventActorID || req.GetIdempotencyKey() != "event-key" ||
		req.Title != "Хакатон" || req.Description != "Собираемся после пар." || req.Date != "2027-01-20" {
		return nil, status.Error(codes.InvalidArgument, "unexpected create request")
	}
	return &eventv1.CreateEventResponse{Event: eventDetail()}, nil
}

func (s *testEventServer) UpdateEvent(_ context.Context, req *eventv1.UpdateEventRequest) (*eventv1.UpdateEventResponse, error) {
	if len(req.AuthorRoles) != 1 || req.AuthorRoles[0] != "TEACHER" {
		return nil, status.Error(codes.PermissionDenied, "unexpected organizer roles")
	}
	if req.AuthorId != eventActorID || req.EventId != testEventID || req.Title == nil ||
		req.Date != nil || req.Description != nil {
		return nil, status.Error(codes.InvalidArgument, "unexpected patch request")
	}
	if req.GetTitle() == "Чужой хакатон" {
		return nil, status.Error(codes.PermissionDenied, "simulated ownership failure")
	}
	if (req.Tags != nil) != (req.GetTitle() == "Очистка тегов") || len(req.GetTags().GetIds()) != 0 {
		return nil, status.Error(codes.InvalidArgument, "wrong tags presence")
	}
	return &eventv1.UpdateEventResponse{Event: eventDetail()}, nil
}

func (s *testEventServer) ListEventMembers(_ context.Context, req *eventv1.ListEventMembersRequest) (*eventv1.ListEventMembersResponse, error) {
	if req.UserId != eventActorID || req.EventId != testEventID || req.Cursor != "a+b" || req.Limit != 5 {
		return nil, status.Error(codes.InvalidArgument, "unexpected member list request")
	}
	return &eventv1.ListEventMembersResponse{Items: []*eventv1.EventMember{{
		User:     eventDetail().Card.Organizer,
		JoinedAt: timestamppb.New(time.Date(2027, 1, 1, 13, 0, 0, 0, time.FixedZone("MSK", 3*60*60))),
	}}}, nil
}

func (s *testEventServer) JoinEvent(_ context.Context, req *eventv1.JoinEventRequest) (*eventv1.JoinEventResponse, error) {
	if req.UserId == eventActorID && req.EventId == rejectedEventID {
		return nil, status.Error(codes.FailedPrecondition, "event participation was rejected")
	}
	if req.UserId != eventActorID || req.EventId != testEventID {
		return nil, status.Error(codes.NotFound, "unexpected caller or resource")
	}
	return &eventv1.JoinEventResponse{}, nil
}

func (s *testEventServer) LeaveEvent(_ context.Context, req *eventv1.LeaveEventRequest) (*eventv1.LeaveEventResponse, error) {
	if req.UserId != eventActorID || req.EventId != testEventID {
		return nil, status.Error(codes.NotFound, "unexpected caller or resource")
	}
	return &eventv1.LeaveEventResponse{}, nil
}

func (s *testEventServer) RejectEventMember(_ context.Context, req *eventv1.RejectEventMemberRequest) (*eventv1.RejectEventMemberResponse, error) {
	if req.AuthorId != eventActorID || req.EventId != testEventID ||
		len(req.AuthorRoles) != 1 || req.AuthorRoles[0] != "TEACHER" {
		return nil, status.Error(codes.InvalidArgument, "unexpected reject request")
	}
	switch req.StudentId {
	case eventStudentID:
		return &eventv1.RejectEventMemberResponse{}, nil
	case eventActorID:
		return nil, status.Error(codes.PermissionDenied, "simulated ownership failure")
	default:
		return nil, status.Error(codes.InvalidArgument, "unexpected student ID")
	}
}

func eventDetail() *eventv1.EventDetail {
	return &eventv1.EventDetail{
		Card: &eventv1.EventCard{
			EventId: testEventID, Title: "Хакатон", Date: "2027-01-20",
			Organizer: &eventv1.UserPreview{UserId: eventActorID, DisplayName: "Анна"},
		},
		Description: "Собираемся после пар.",
	}
}
