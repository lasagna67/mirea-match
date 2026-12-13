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
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func newProfileRoutesOverGRPC(t *testing.T, upstream profilev1.ProfileServiceServer, events ...eventv1.EventServiceServer) http.Handler {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	profilev1.RegisterProfileServiceServer(server, upstream)
	authv1.RegisterAuthServiceServer(server, testSessionAuthServer{})
	if len(events) != 0 {
		eventv1.RegisterEventServiceServer(server, events[0])
		t.Setenv("API_GATEWAY_EVENT_GRPC_ADDR", listener.Addr().String())
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	t.Setenv("API_GATEWAY_PROFILE_GRPC_ADDR", listener.Addr().String())
	t.Setenv("API_GATEWAY_AUTH_GRPC_ADDR", listener.Addr().String())
	return newTestApp(t, "127.0.0.1", "0").infra.server.Mux()
}

func TestOwnProfileOverGRPC(t *testing.T) {
	upstream := &testOwnProfileServer{calls: make(chan profileCall, 1)}
	routes := newProfileRoutesOverGRPC(t, upstream)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/me/profile?userId=untrusted", nil)
	request.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
	resp := httptest.NewRecorder()
	routes.ServeHTTP(resp, request)
	if resp.Code != http.StatusOK {
		t.Fatalf("GET own profile: %d %s", resp.Code, resp.Body)
	}
	var result profile.OwnProfile
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.UserID != eventActorID || result.State != "INCOMPLETE" ||
		!result.Privacy.DiscoveryEnabled || result.Privacy.ProfileAccess != "MATCHES_ONLY" ||
		result.UniversityManagedFields == nil || len(result.UniversityManagedFields) != 0 {
		t.Fatalf("unexpected profile: %s", resp.Body)
	}
	call := <-upstream.calls
	if id := resp.Header().Get("X-Request-ID"); id == "" || call.userID != eventActorID ||
		len(call.requestIDs) != 1 || call.requestIDs[0] != id || !call.hasDeadline {
		t.Fatalf("unexpected RPC: %+v", call)
	}

	for _, tt := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"create", http.MethodPut, "", `{"tagIds":[],"goalIds":[]}`, http.StatusCreated},
		{"replace", http.MethodPut, "", `{"tagIds":[],"goalIds":[],"telegram":"@anna_dev","portfolioUrl":"https://github.com/anna"}`, http.StatusOK},
		{"patch", http.MethodPatch, "", `{"bio":"","tagIds":[],"telegram":null}`, http.StatusOK},
		{"privacy", http.MethodPatch, "/privacy", `{"discoveryEnabled":false}`, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/v1/me/profile"+tt.path, strings.NewReader(tt.body))
			req.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-CSRF-Token", "test-csrf")
			res := httptest.NewRecorder()
			routes.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", res.Code, tt.want, res.Body)
			}
			if tt.method == http.MethodPut {
				var own profile.OwnProfile
				if err := json.Unmarshal(res.Body.Bytes(), &own); err != nil {
					t.Fatal(err)
				}
				fields := own.UniversityManagedFields
				if len(fields) != 2 || fields[0] != "firstName" || fields[1] != "course" {
					t.Fatalf("unexpected university-managed fields: %s", res.Body)
				}
			}
			if tt.path != "" {
				var privacy profile.Privacy
				if err := json.Unmarshal(res.Body.Bytes(), &privacy); err != nil {
					t.Fatal(err)
				}
				if privacy.DiscoveryEnabled || privacy.ProfileAccess != "MATCHES_ONLY" {
					t.Fatalf("unexpected privacy response: %s", res.Body)
				}
			}
		})
	}
}

const publicResumeURL = "https://storage.example.org/resume?signature=test"

func TestPublicProfileOverGRPC(t *testing.T) {
	routes := newProfileRoutesOverGRPC(t, publicProfileGRPCServer{})
	for _, tt := range []struct {
		name, id string
		session  bool
		want     int
	}{
		{"visible profile", testEventID, true, http.StatusOK},
		{"hidden profile", "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92", true, http.StatusNotFound},
		{"match check unavailable", "f48b72dd-f191-4d2a-abb8-13213955e996", true, http.StatusServiceUnavailable},
		{"invalid profile id", "invalid", true, http.StatusNotFound},
		{"without session", testEventID, false, http.StatusUnauthorized},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/"+tt.id+"?viewerId=untrusted", nil)
			if tt.session {
				request.AddCookie(&http.Cookie{Name: "matcher_session", Value: "test-session"})
			}
			resp := httptest.NewRecorder()
			routes.ServeHTTP(resp, request)
			if resp.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", resp.Code, tt.want, resp.Body)
			}
			if tt.want != http.StatusOK {
				return
			}
			var result profile.PublicProfile
			if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.UserID != tt.id || result.DisplayName != "Анна" || result.AcademicGroup != "" ||
				result.Goals == nil || len(result.Goals) != 0 || len(result.Tags) != 1 || result.Tags[0].Title != "Go" ||
				result.ResumeURL == nil || *result.ResumeURL != publicResumeURL {
				t.Fatalf("unexpected public profile: %s", resp.Body)
			}
		})
	}
}

type publicProfileGRPCServer struct {
	profilev1.UnimplementedProfileServiceServer
}

func (publicProfileGRPCServer) GetPublicProfile(_ context.Context, req *profilev1.GetPublicProfileRequest) (*profilev1.GetPublicProfileResponse, error) {
	if req.GetViewerId() != eventActorID {
		return nil, status.Error(codes.Unauthenticated, "unexpected profile viewer")
	}
	switch req.GetProfileUserId() {
	case testEventID:
		return &profilev1.GetPublicProfileResponse{Profile: &profilev1.PublicProfile{
			UserId: req.GetProfileUserId(), DisplayName: "Анна",
			Tags:      []*profilev1.CatalogTerm{{Id: catalogTermID, Title: "Go", Scope: "GLOBAL"}},
			ResumeUrl: new(publicResumeURL),
		}}, nil
	case "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92":
		return nil, status.Error(codes.NotFound, "profile not found")
	case "f48b72dd-f191-4d2a-abb8-13213955e996":
		return nil, status.Error(codes.Unavailable, "match check unavailable")
	default:
		return nil, status.Error(codes.Unauthenticated, "unexpected profile target")
	}
}

type profileCall struct {
	userID      string
	requestIDs  []string
	hasDeadline bool
}

type testOwnProfileServer struct {
	profilev1.UnimplementedProfileServiceServer
	calls chan profileCall
}

func (s *testOwnProfileServer) GetOwnProfile(ctx context.Context, req *profilev1.GetOwnProfileRequest) (*profilev1.GetOwnProfileResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	_, deadline := ctx.Deadline()
	s.calls <- profileCall{userID: req.GetUserId(), requestIDs: md.Get("x-request-id"), hasDeadline: deadline}
	return &profilev1.GetOwnProfileResponse{Profile: &profilev1.OwnProfile{
		UserId: req.GetUserId(), State: "INCOMPLETE",
		Privacy: &profilev1.Privacy{DiscoveryEnabled: true, ProfileAccess: "MATCHES_ONLY"},
	}}, nil
}

func (s *testOwnProfileServer) ReplaceOwnProfile(_ context.Context, req *profilev1.ReplaceOwnProfileRequest) (*profilev1.ReplaceOwnProfileResponse, error) {
	changes := req.GetChanges()
	if req.GetUserId() != eventActorID || changes.Course != nil || changes.FirstName != nil || changes.TagIds == nil || changes.GoalIds == nil {
		return nil, status.Error(codes.InvalidArgument, "unexpected profile replacement")
	}
	if changes.Telegram != nil && (changes.Telegram.GetValue() != "@anna_dev" || changes.PortfolioUrl.GetValue() != "https://github.com/anna") {
		return nil, status.Error(codes.InvalidArgument, "unexpected profile contacts")
	}
	return &profilev1.ReplaceOwnProfileResponse{
		Created: changes.Telegram == nil,
		Profile: &profilev1.OwnProfile{
			UserId: req.GetUserId(), State: "COMPLETE", Privacy: &profilev1.Privacy{},
			UniversityManagedFields: []string{"firstName", "course"},
		},
	}, nil
}

func (s *testOwnProfileServer) UpdateOwnProfile(_ context.Context, req *profilev1.UpdateOwnProfileRequest) (*profilev1.UpdateOwnProfileResponse, error) {
	changes := req.GetChanges()
	if req.GetUserId() != eventActorID || changes == nil || changes.TagIds == nil || len(changes.TagIds.GetIds()) != 0 ||
		changes.GoalIds != nil || changes.Course != nil || changes.Bio == nil || *changes.Bio != "" ||
		changes.Telegram == nil || changes.Telegram.Value != nil || changes.PortfolioUrl != nil {
		return nil, status.Error(codes.InvalidArgument, "unexpected profile patch")
	}
	return &profilev1.UpdateOwnProfileResponse{Profile: &profilev1.OwnProfile{
		UserId: req.GetUserId(), State: "COMPLETE", Privacy: &profilev1.Privacy{},
	}}, nil
}

func (s *testOwnProfileServer) UpdatePrivacy(_ context.Context, req *profilev1.UpdatePrivacyRequest) (*profilev1.UpdatePrivacyResponse, error) {
	changes := req.GetChanges()
	if req.GetUserId() != eventActorID || changes == nil || changes.DiscoveryEnabled == nil || *changes.DiscoveryEnabled ||
		changes.ShowAcademicGroup != nil || changes.ProfileAccess != nil {
		return nil, status.Error(codes.InvalidArgument, "unexpected privacy patch")
	}
	return &profilev1.UpdatePrivacyResponse{Privacy: &profilev1.Privacy{ProfileAccess: "MATCHES_ONLY"}}, nil
}
