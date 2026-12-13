package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const discoveryTagID = "48ff6fa4-c627-47d0-81d9-2cf53fa88117"
const discoveryGoalID = "86ad31a5-21a4-4f2e-90b6-9dd5016d15b3"

func TestDiscoveryOverGRPC(t *testing.T) {
	routes := matchGRPCRoutes(t)
	const path = "/api/v1/discovery?mode=TEAM&limit=1&cursor=first&institute=IIT&course=2&course=3" +
		"&tagId=" + discoveryTagID + "&goalId=" + discoveryGoalID
	for _, tt := range []struct {
		role string
		code int
	}{
		{"", http.StatusUnauthorized},
		{"ADMIN", http.StatusForbidden},
		{"STUDENT", http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if tt.role != "" {
			req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: tt.role})
		}
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		if res.Code != tt.code {
			t.Fatalf("%q: response = %d %s, want %d", tt.role, res.Code, res.Body, tt.code)
		}
		if tt.code != http.StatusOK {
			continue
		}
		var page match.DiscoveryPage
		if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.NextCursor == nil || *page.NextCursor != "next" {
			t.Fatalf("unexpected page: %s", res.Body)
		}
		card := page.Items[0]
		if card.DisplayName != "Анна Петрова" || len(card.Tags) != 1 || card.Tags[0].ID != discoveryTagID ||
			len(card.Goals) != 1 || card.Goals[0].ID != discoveryGoalID || strings.Contains(res.Body.String(), `"gender"`) {
			t.Fatalf("unexpected card: %s", res.Body)
		}
	}
}

func matchGRPCRoutes(t *testing.T) http.Handler {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	authv1.RegisterAuthServiceServer(server, testSessionAuthServer{})
	matchv1.RegisterMatchServiceServer(server, discoveryGRPCServer{})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	t.Setenv("API_GATEWAY_AUTH_GRPC_ADDR", listener.Addr().String())
	t.Setenv("API_GATEWAY_MATCH_GRPC_ADDR", listener.Addr().String())
	return newTestApp(t, "127.0.0.1", "0").infra.server.Mux()
}

const grpcSwipeTarget = "f48b72dd-f191-4d2a-abb8-13213955e997"

func TestSwipesOverGRPC(t *testing.T) {
	routes := matchGRPCRoutes(t)
	const swipePath = "/api/v1/me/swipes/" + grpcSwipeTarget
	const likesPath = "/api/v1/me/incoming-likes?cursor=first&limit=1"
	for _, tt := range []struct {
		method, path, body, role, csrf string
		code                           int
		want                           string
	}{
		{http.MethodPut, swipePath, `{"decision":"LIKE"}`, "STUDENT", "test-csrf", 200, `"match":null`},
		{http.MethodPut, swipePath, `{"decision":"DISLIKE"}`, "STUDENT", "test-csrf", 200, `"decision":"DISLIKE"`},
		{http.MethodPut, swipePath, `{"decision":"LIKE"}`, "STUDENT", "", 403, ""},
		{http.MethodPut, swipePath, `{"decision":"LIKE"}`, "ADMIN", "test-csrf", 403, ""},
		{http.MethodGet, likesPath, "", "STUDENT", "", 200, `"createdAt":"2026-12-12T10:00:00Z"`},
		{http.MethodGet, likesPath, "", "ADMIN", "", 403, ""},
	} {
		req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
		req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: tt.role})
		if tt.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("X-CSRF-Token", tt.csrf)
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		if res.Code != tt.code || !strings.Contains(res.Body.String(), tt.want) {
			t.Fatalf("%s %s as %s = %d %s, want %d with %q", tt.method, tt.path, tt.role, res.Code, res.Body, tt.code, tt.want)
		}
	}
}

func TestMatchesOverGRPC(t *testing.T) {
	routes := matchGRPCRoutes(t)
	const matchPath = "/api/v1/matches/" + gatewayMatchID
	for _, tt := range []struct {
		method, path, want string
		code               int
	}{
		{http.MethodGet, "/api/v1/matches?limit=1", `"chatStatus":"PENDING","chatId":null`, http.StatusOK},
		{http.MethodGet, matchPath, `"chatStatus":"READY","chatId":"` + gatewayChatID + `"`, http.StatusOK},
		{http.MethodPatch, matchPath, "", http.StatusMethodNotAllowed},
	} {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "STUDENT"})
		res := httptest.NewRecorder()
		routes.ServeHTTP(res, req)
		if res.Code != tt.code || !strings.Contains(res.Body.String(), tt.want) {
			t.Fatalf("%s %s = %d %s, want %q", tt.method, tt.path, res.Code, res.Body, tt.want)
		}
	}
}

const gatewayMatchID = "78823658-a9dd-4f75-b38a-a4309ec0116a"
const gatewayChatID = "16d9d59d-b262-4aaa-8256-012f477cf109"

func gatewayMatch() *matchv1.Match {
	return &matchv1.Match{
		MatchId: gatewayMatchID, Status: "CONFIRMED", ChatStatus: "PENDING",
		Participant: &profilev1.BatchPublicProfile{UserId: grpcSwipeTarget, DisplayName: "Анна"},
		MatchedAt:   timestamppb.New(time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)),
	}
}

type discoveryGRPCServer struct {
	matchv1.UnimplementedMatchServiceServer
}

func (discoveryGRPCServer) ListDiscoveryCandidates(_ context.Context, req *matchv1.ListDiscoveryCandidatesRequest) (*matchv1.ListDiscoveryCandidatesResponse, error) {
	if req.GetViewerId() != eventActorID || req.GetMode() != "TEAM" || req.GetCursor() != "first" || req.GetLimit() != 1 ||
		!slices.Equal(req.GetInstitutes(), []string{"IIT"}) || !slices.Equal(req.GetCourses(), []int32{2, 3}) ||
		!slices.Equal(req.GetTagIds(), []string{discoveryTagID}) || !slices.Equal(req.GetGoalIds(), []string{discoveryGoalID}) {
		return nil, status.Error(codes.Internal, "unexpected discovery request")
	}
	next := "next"
	return &matchv1.ListDiscoveryCandidatesResponse{
		Items: []*profilev1.PublicProfile{{
			UserId: "f48b72dd-f191-4d2a-abb8-13213955e997", DisplayName: "Анна Петрова",
			Tags:  []*profilev1.CatalogTerm{{Id: discoveryTagID, Title: "Go", Scope: "GLOBAL"}},
			Goals: []*profilev1.CatalogTerm{{Id: discoveryGoalID, Title: "Команда", Scope: "GLOBAL"}},
		}},
		NextCursor: &next,
	}, nil
}

func (discoveryGRPCServer) ApplySwipe(_ context.Context, req *matchv1.ApplySwipeRequest) (*matchv1.ApplySwipeResponse, error) {
	if req.GetViewerId() != eventActorID || req.GetTargetUserId() != grpcSwipeTarget ||
		(req.GetDecision() != "LIKE" && req.GetDecision() != "DISLIKE") {
		return nil, status.Error(codes.Internal, "unexpected swipe request")
	}
	return &matchv1.ApplySwipeResponse{}, nil
}

func (discoveryGRPCServer) ListIncomingLikes(_ context.Context, req *matchv1.ListIncomingLikesRequest) (*matchv1.ListIncomingLikesResponse, error) {
	if req.GetViewerId() != eventActorID || req.GetLimit() != 1 || req.GetCursor() != "first" {
		return nil, status.Error(codes.Internal, "unexpected incoming-likes request")
	}
	return &matchv1.ListIncomingLikesResponse{Items: []*matchv1.IncomingLike{{
		Sender:    &profilev1.BatchPublicProfile{UserId: grpcSwipeTarget, DisplayName: "Анна"},
		CreatedAt: timestamppb.New(time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)),
	}}}, nil
}

func (discoveryGRPCServer) ListConfirmedMatches(_ context.Context, req *matchv1.ListConfirmedMatchesRequest) (*matchv1.ListConfirmedMatchesResponse, error) {
	if req.GetViewerId() != eventActorID || req.GetLimit() != 1 {
		return nil, status.Error(codes.Internal, "unexpected list matches request")
	}
	return &matchv1.ListConfirmedMatchesResponse{Items: []*matchv1.Match{gatewayMatch()}}, nil
}

func (discoveryGRPCServer) GetMatch(_ context.Context, req *matchv1.GetMatchRequest) (*matchv1.GetMatchResponse, error) {
	if req.GetViewerId() != eventActorID || req.GetMatchId() != gatewayMatchID {
		return nil, status.Error(codes.Internal, "unexpected get match request")
	}
	item := gatewayMatch()
	item.ChatStatus = "READY"
	item.ChatId = new(gatewayChatID)
	return &matchv1.GetMatchResponse{Match: item}, nil
}
