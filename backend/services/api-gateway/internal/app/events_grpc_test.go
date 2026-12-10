package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/chat"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/event"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/moderation"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

func TestListEventsOverGRPC(t *testing.T) {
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
			return middleware.Session{UserID: "verified-user"}, nil
		},
		events:     event.ListHandler{ListEvents: event.NewGRPCList(app.infra.events)},
		profiles:   profile.Handler{Backend: unusedProfileBackend{}},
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
	if got.query.GetUserId() != "verified-user" || got.query.GetRelation() != eventv1.EventRelation_EVENT_RELATION_JOINED ||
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
