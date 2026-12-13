package handler

import (
	"context"
	"encoding/base64"
	"slices"
	"testing"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const discoveryViewer = "d48b72dd-f191-4d2a-abb8-13213955e996"

func TestListDiscoveryCandidates(t *testing.T) {
	const first = "f48b72dd-f191-4d2a-abb8-13213955e997"
	const swiped = "f48b72dd-f191-4d2a-abb8-13213955e998"
	const last = "f48b72dd-f191-4d2a-abb8-13213955e999"
	privateGroup := "private group"
	profiles := &discoveryProfilesStub{
		state: "COMPLETE",
		public: func(id string) (*profilev1.PublicProfile, error) {
			if id == last {
				return nil, status.Error(codes.Unavailable, "profile match check is unavailable")
			}
			return &profilev1.PublicProfile{UserId: id, DisplayName: "Анна", AcademicGroup: privateGroup}, nil
		},
	}
	students := discoveryStudentsStub(func(req *authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse {
		if req.GetViewerId() != discoveryViewer || req.GetAfterId() != discoveryViewer || req.GetLimit() != 3 {
			t.Fatalf("unexpected Auth request: %v", req)
		}
		return &authv1.ListStudentIdsResponse{UserIds: []string{first, swiped, last}, HasMore: true}
	})
	h := New(service.New(students, profiles, swipeStoreStub{excluded: []string{swiped}}, nil))
	cursor := base64.RawURLEncoding.EncodeToString([]byte(discoveryViewer))
	page, err := h.ListDiscoveryCandidates(t.Context(), &matchv1.ListDiscoveryCandidatesRequest{
		ViewerId: discoveryViewer, Mode: "FRIENDS", Cursor: cursor, Limit: 3,
	})
	if err != nil || len(page.GetItems()) != 1 || page.GetItems()[0].GetUserId() != first || page.GetItems()[0].GetAcademicGroup() != "" {
		t.Fatalf("unexpected discovery response: %v, %v", page, err)
	}
	if page.GetNextCursor() != base64.RawURLEncoding.EncodeToString([]byte(last)) || !slices.Equal(profiles.requested, []string{first, last}) {
		t.Fatalf("unexpected cursor or Profile requests: %q, %v", page.GetNextCursor(), profiles.requested)
	}
}

func TestListDiscoveryErrors(t *testing.T) {
	for _, tt := range []struct {
		mode, eventID, state, cursor string
		want                         codes.Code
	}{
		{mode: "EVENTS", want: codes.InvalidArgument},
		{mode: "EVENTS", eventID: discoveryViewer, want: codes.Unavailable},
		{mode: "TEAM", cursor: "bad cursor", want: codes.InvalidArgument},
		{mode: "TEAM", state: "INCOMPLETE", want: codes.PermissionDenied},
		{mode: "TEAM", state: "COMPLETE", want: codes.Unavailable},
	} {
		profiles := &discoveryProfilesStub{
			state: tt.state,
			public: func(string) (*profilev1.PublicProfile, error) {
				return nil, status.Error(codes.Unavailable, "profile database is unavailable")
			},
		}
		students := discoveryStudentsStub(func(*authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse {
			return &authv1.ListStudentIdsResponse{UserIds: []string{"f48b72dd-f191-4d2a-abb8-13213955e997"}}
		})
		h := New(service.New(students, profiles, swipeStoreStub{}, nil))
		_, err := h.ListDiscoveryCandidates(t.Context(), &matchv1.ListDiscoveryCandidatesRequest{
			ViewerId: discoveryViewer, Mode: tt.mode, EventId: tt.eventID, Cursor: tt.cursor,
		})
		if status.Code(err) != tt.want {
			t.Fatalf("%+v: %v", tt, err)
		}
	}
}

type swipeStoreStub struct {
	excluded []string
	apply    func(viewerID, targetID, decision string) (bool, error)
	incoming func(viewerID string, before *time.Time, beforeID string, limit int) ([]repo.IncomingLike, error)
}

func (s swipeStoreStub) ExcludedCandidates(context.Context, string, []string) ([]string, error) {
	return s.excluded, nil
}

func (s swipeStoreStub) Apply(_ context.Context, viewerID, targetID, decision string) (bool, *repo.Match, error) {
	saved, err := s.apply(viewerID, targetID, decision)
	return saved, nil, err
}

func (s swipeStoreStub) GetMatch(context.Context, string, string) (repo.Match, error) {
	return repo.Match{}, repo.ErrMatchNotFound
}

func (s swipeStoreStub) ListConfirmed(context.Context, string, *time.Time, string, int) ([]repo.Match, error) {
	return nil, nil
}

func (s swipeStoreStub) ListIncoming(_ context.Context, viewerID string, before *time.Time, beforeID string, limit int) ([]repo.IncomingLike, error) {
	return s.incoming(viewerID, before, beforeID, limit)
}

type discoveryProfilesStub struct {
	state     string
	requested []string
	public    func(string) (*profilev1.PublicProfile, error)
}

func (s *discoveryProfilesStub) GetOwnProfile(_ context.Context, req *profilev1.GetOwnProfileRequest, _ ...grpc.CallOption) (*profilev1.GetOwnProfileResponse, error) {
	return &profilev1.GetOwnProfileResponse{Profile: &profilev1.OwnProfile{UserId: req.GetUserId(), State: s.state}}, nil
}

func (s *discoveryProfilesStub) GetPublicProfile(ctx context.Context, req *profilev1.GetPublicProfileRequest, _ ...grpc.CallOption) (*profilev1.GetPublicProfileResponse, error) {
	if _, ok := ctx.Deadline(); !ok || req.GetViewerId() != discoveryViewer {
		return nil, status.Error(codes.Internal, "unexpected public profile request")
	}
	s.requested = append(s.requested, req.GetProfileUserId())
	item, err := s.public(req.GetProfileUserId())
	return &profilev1.GetPublicProfileResponse{Profile: item}, err
}

type discoveryStudentsStub func(*authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse

func (s discoveryStudentsStub) ListStudentIds(_ context.Context, req *authv1.ListStudentIdsRequest, _ ...grpc.CallOption) (*authv1.ListStudentIdsResponse, error) {
	return s(req), nil
}
