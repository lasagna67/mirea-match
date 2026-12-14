package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"testing"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const (
	viewerID = "00000000-0000-0000-0000-000000000001"
	eventID  = "00000000-0000-0000-0000-000000000002"
)

type memberRepo struct {
	service.Repository
	memberships []domain.Membership
}

func (r memberRepo) ListMemberships(context.Context, string, service.MemberQuery) ([]domain.Membership, error) {
	return r.memberships, nil
}

type batchServer struct {
	profilev1.UnimplementedProfileServiceServer
	requests chan *profilev1.BatchGetPublicProfilesRequest
}

func (s *batchServer) BatchGetPublicProfiles(ctx context.Context, req *profilev1.BatchGetPublicProfilesRequest) (*profilev1.BatchGetPublicProfilesResponse, error) {
	if _, ok := ctx.Deadline(); !ok || len(req.UserIds) != 100 {
		return nil, status.Error(codes.InvalidArgument, "missing deadline or unexpected page size")
	}
	select {
	case s.requests <- req:
	default:
		return nil, status.Error(codes.Internal, "unexpected second batch")
	}
	// Deliberately omit private users and return visible users in reverse order.
	avatar := "https://example.org/avatar"
	return &profilev1.BatchGetPublicProfilesResponse{Profiles: []*profilev1.BatchPublicProfile{
		{UserId: req.UserIds[99], DisplayName: "Last", AvatarUrl: &avatar},
		{UserId: req.UserIds[0], DisplayName: "First"},
	}}, nil
}

func TestEventServiceLoadsVisibleMembersInOneBatch(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	stub := &batchServer{requests: make(chan *profilev1.BatchGetPublicProfilesRequest, 1)}
	profilev1.RegisterProfileServiceServer(server, stub)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///profile",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	memberships := make([]domain.Membership, 101)
	ids := make([]string, len(memberships))
	for i := range memberships {
		ids[i] = fmt.Sprintf("00000000-0000-0000-0000-%012d", i+10)
		memberships[i] = domain.Membership{UserID: ids[i], ID: ids[i]}
	}
	events := newEventService(memberRepo{memberships: memberships}, profilev1.NewProfileServiceClient(conn))
	page, err := events.ListEventMembers(t.Context(), viewerID, eventID, "", 100)
	if err != nil || len(page.Items) != 2 || page.NextCursor == nil {
		t.Fatalf("members: %+v, %v", page, err)
	}
	req := <-stub.requests
	if req.ViewerId != viewerID || !slices.Equal(req.UserIds, ids[:100]) {
		t.Fatalf("unexpected batch: %v", req)
	}
	first, last := page.Items[0], page.Items[1]
	if first.UserID != ids[0] || first.Profile.DisplayName != "First" || first.Profile.AvatarURL != nil ||
		last.UserID != ids[99] || last.Profile.AvatarURL == nil || *last.Profile.AvatarURL != "https://example.org/avatar" {
		t.Fatalf("unexpected member order or avatar: %+v", page.Items)
	}
}

type profileStub struct {
	profilev1.ProfileServiceClient
	own      *profilev1.GetOwnProfileResponse
	response *profilev1.BatchGetPublicProfilesResponse
	err      error
}

func (s profileStub) GetOwnProfile(context.Context, *profilev1.GetOwnProfileRequest, ...grpc.CallOption) (*profilev1.GetOwnProfileResponse, error) {
	return s.own, s.err
}

func (s profileStub) BatchGetPublicProfiles(context.Context, *profilev1.BatchGetPublicProfilesRequest, ...grpc.CallOption) (*profilev1.BatchGetPublicProfilesResponse, error) {
	return s.response, s.err
}

func TestProfileLookupErrors(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tt := range []struct {
		name string
		ctx  context.Context
		err  error
		want error
	}{
		{"offline", t.Context(), status.Error(codes.Unavailable, "offline"), service.ErrProfilesUnavailable},
		{"not deployed", t.Context(), status.Error(codes.Unimplemented, "missing RPC"), service.ErrProfilesUnavailable},
		{"profile timeout", t.Context(), status.Error(codes.DeadlineExceeded, "timeout"), service.ErrProfilesUnavailable},
		{"caller canceled", canceled, status.Error(codes.Canceled, "canceled"), context.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := profileClient{client: profileStub{err: tt.err}}
			_, ownErr := client.OrganizerName(tt.ctx, viewerID)
			_, batchErr := client.VisibleProfiles(tt.ctx, viewerID, []string{viewerID})
			for method, err := range map[string]error{"OrganizerName": ownErr, "VisibleProfiles": batchErr} {
				if !errors.Is(err, tt.want) || errors.Is(err, service.ErrInvalidProfileResponse) {
					t.Errorf("%s: got %v, want %v", method, err, tt.want)
				}
				if tt.ctx.Err() == nil && !errors.Is(err, tt.err) {
					t.Errorf("%s: lost RPC cause: %v", method, err)
				}
			}
		})
	}
}

func TestOrganizerNameRejectsInvalidResponse(t *testing.T) {
	for _, response := range []*profilev1.GetOwnProfileResponse{
		nil, {}, {Profile: &profilev1.OwnProfile{UserId: eventID, FirstName: "Other"}},
	} {
		client := profileClient{client: profileStub{own: response}}
		name, err := client.OrganizerName(t.Context(), viewerID)
		if name != "" || !errors.Is(err, service.ErrInvalidProfileResponse) || !errors.Is(err, service.ErrProfilesUnavailable) {
			t.Fatalf("got %q, %v", name, err)
		}
	}
}

func TestVisibleProfilesRejectsInvalidResponse(t *testing.T) {
	for name, stub := range map[string]profileStub{
		"missing batch": {},
		"unexpected ID": {response: &profilev1.BatchGetPublicProfilesResponse{Profiles: []*profilev1.BatchPublicProfile{{UserId: "other"}}}},
		"duplicate ID":  {response: &profilev1.BatchGetPublicProfilesResponse{Profiles: []*profilev1.BatchPublicProfile{{UserId: viewerID}, {UserId: viewerID}}}},
	} {
		t.Run(name, func(t *testing.T) {
			profiles, err := (profileClient{client: stub}).VisibleProfiles(t.Context(), viewerID, []string{viewerID})
			if !errors.Is(err, service.ErrInvalidProfileResponse) || !errors.Is(err, service.ErrProfilesUnavailable) || profiles != nil {
				t.Fatalf("got %+v, %v", profiles, err)
			}
		})
	}
}

func TestAllMembersHidden(t *testing.T) {
	client := profileClient{client: profileStub{response: &profilev1.BatchGetPublicProfilesResponse{}}}
	profiles, err := client.VisibleProfiles(t.Context(), viewerID, []string{viewerID})
	if err != nil || len(profiles) != 0 {
		t.Fatalf("got %+v, %v", profiles, err)
	}
}

type tagClient struct {
	profilev1.ProfileServiceClient
	calls int
}

func (s *tagClient) ListCatalog(_ context.Context, req *profilev1.ListCatalogRequest, _ ...grpc.CallOption) (*profilev1.ListCatalogResponse, error) {
	s.calls++
	if req.EventId == nil || *req.EventId != eventID {
		return nil, errors.New("missing event scope")
	}
	if req.Cursor == "" {
		next := "next"
		return &profilev1.ListCatalogResponse{Items: []*profilev1.CatalogTerm{{Id: "first", Title: "First tag", Scope: "GLOBAL", Origin: "SYSTEM"}}, NextCursor: &next}, nil
	}
	return &profilev1.ListCatalogResponse{Items: []*profilev1.CatalogTerm{{Id: "second", Title: "Second tag", Scope: "EVENT", EventId: req.EventId, Origin: "USER"}}}, nil
}

func TestResolveEventTagsPreservesOrderAndMetadataAcrossPages(t *testing.T) {
	client := &tagClient{}
	result, err := (profileClient{client: client}).ResolveTags(t.Context(), viewerID, eventID, []string{"second", "first"})
	if err != nil || len(result) != 2 || client.calls != 2 {
		t.Fatalf("tags=%+v calls=%d err=%v", result, client.calls, err)
	}
	if result[0].ID != "second" || result[0].Title != "Second tag" || result[0].Scope != "EVENT" || result[0].EventID == nil || *result[0].EventID != eventID || result[0].Origin != "USER" || result[1].ID != "first" {
		t.Fatalf("lost metadata/order: %+v", result)
	}
}
