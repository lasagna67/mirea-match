package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/match"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDiscoveryOverGRPC(t *testing.T) {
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
	routes := newTestApp(t, "127.0.0.1", "0").infra.server.Mux()
	const path = "/api/v1/discovery?mode=TEAM&limit=1&cursor=first"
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
		if card.DisplayName != "Анна Петрова" || card.Tags == nil || card.Goals == nil || strings.Contains(res.Body.String(), `"gender"`) {
			t.Fatalf("unexpected card: %s", res.Body)
		}
	}
}

type discoveryGRPCServer struct {
	matchv1.UnimplementedMatchServiceServer
}

func (discoveryGRPCServer) ListDiscoveryCandidates(_ context.Context, req *matchv1.ListDiscoveryCandidatesRequest) (*matchv1.ListDiscoveryCandidatesResponse, error) {
	if req.GetViewerId() != eventActorID || req.GetMode() != "TEAM" || req.GetCursor() != "first" || req.GetLimit() != 1 {
		return nil, status.Error(codes.Internal, "unexpected discovery request")
	}
	next := "next"
	return &matchv1.ListDiscoveryCandidatesResponse{
		Items: []*profilev1.PublicProfile{{
			UserId: "f48b72dd-f191-4d2a-abb8-13213955e997", DisplayName: "Анна Петрова",
		}},
		NextCursor: &next,
	}, nil
}
