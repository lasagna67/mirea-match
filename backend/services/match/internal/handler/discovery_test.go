package handler

import (
	"context"
	"encoding/base64"
	"slices"
	"sync"
	"testing"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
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
		if req.GetViewerId() != discoveryViewer || req.GetAfterId() != discoveryViewer || req.GetLimit() != 100 {
			t.Fatalf("unexpected Auth request: %v", req)
		}
		return &authv1.ListStudentIdsResponse{UserIds: []string{first, swiped, last}}
	})
	h := New(service.New(students, profiles, swipeStoreStub{excluded: []string{swiped}}, nil, nil))
	cursor := base64.RawURLEncoding.EncodeToString([]byte(discoveryViewer))
	page, err := h.ListDiscoveryCandidates(t.Context(), &matchv1.ListDiscoveryCandidatesRequest{
		ViewerId: discoveryViewer, Mode: "FRIENDS", Cursor: cursor, Limit: 3,
	})
	if err != nil || len(page.GetItems()) != 1 || page.GetItems()[0].GetUserId() != first || page.GetItems()[0].GetAcademicGroup() != "" {
		t.Fatalf("unexpected discovery response: %v, %v", page, err)
	}
	slices.Sort(profiles.requested)
	if page.GetNextCursor() != "" || !slices.Equal(profiles.requested, []string{first, last}) {
		t.Fatalf("unexpected cursor or Profile requests: %q, %v", page.GetNextCursor(), profiles.requested)
	}
}

func TestListDiscoveryErrors(t *testing.T) {
	for _, tt := range []struct {
		mode, eventID, state, cursor string
		disabled                     bool
		want                         codes.Code
	}{
		{mode: "EVENTS", want: codes.InvalidArgument},
		{mode: "EVENTS", eventID: discoveryViewer, state: "COMPLETE", want: codes.NotFound},
		{mode: "TEAM", cursor: "bad cursor", want: codes.InvalidArgument},
		{mode: "TEAM", state: "INCOMPLETE", want: codes.PermissionDenied},
		{mode: "TEAM", state: "COMPLETE", disabled: true, want: codes.PermissionDenied},
		{mode: "TEAM", state: "COMPLETE", want: codes.Unavailable},
	} {
		profiles := &discoveryProfilesStub{
			state: tt.state,
			public: func(string) (*profilev1.PublicProfile, error) {
				return nil, status.Error(codes.Unavailable, "profile database is unavailable")
			},
		}
		if tt.disabled {
			profiles.privacy = &profilev1.Privacy{}
		}
		students := discoveryStudentsStub(func(*authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse {
			return &authv1.ListStudentIdsResponse{UserIds: []string{"f48b72dd-f191-4d2a-abb8-13213955e997"}}
		})
		events := discoveryEventStub(func(*eventv1.ListEventCandidatesRequest) (*eventv1.ListEventCandidatesResponse, error) {
			return nil, status.Error(codes.NotFound, "event not found")
		})
		h := New(service.New(students, profiles, swipeStoreStub{}, nil, events))
		_, err := h.ListDiscoveryCandidates(t.Context(), &matchv1.ListDiscoveryCandidatesRequest{
			ViewerId: discoveryViewer, Mode: tt.mode, EventId: tt.eventID, Cursor: tt.cursor,
		})
		if status.Code(err) != tt.want {
			t.Fatalf("%+v: %v", tt, err)
		}
	}
}

func TestRankedDiscoveryFiltersAndCursor(t *testing.T) {
	const first = "f48b72dd-f191-4d2a-abb8-13213955e997"
	const wrongCourse = "f48b72dd-f191-4d2a-abb8-13213955e998"
	const best = "f48b72dd-f191-4d2a-abb8-13213955e999"
	const tagA = "00000000-0000-0000-0000-000000000001"
	const tagB = "00000000-0000-0000-0000-000000000002"
	const goal = "00000000-0000-0000-0000-000000000003"
	const anotherGoal = "00000000-0000-0000-0000-000000000004"
	profiles := &discoveryProfilesStub{state: "COMPLETE", tags: []string{tagA, tagB}, public: func(id string) (*profilev1.PublicProfile, error) {
		profile := &profilev1.PublicProfile{
			UserId: id, DisplayName: "Анна", Institute: "ИИТ", Course: 2,
			Tags:  []*profilev1.CatalogTerm{{Id: tagA, Scope: "GLOBAL"}},
			Goals: []*profilev1.CatalogTerm{{Id: goal}},
		}
		if id == wrongCourse {
			profile.Course = 3
		}
		if id == best {
			profile.Tags = append(profile.Tags, &profilev1.CatalogTerm{Id: tagB, Scope: "GLOBAL"})
		}
		return profile, nil
	}}
	students := discoveryStudentsStub(func(req *authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse {
		if req.GetAfterId() == "" {
			return &authv1.ListStudentIdsResponse{UserIds: []string{first, wrongCourse}, HasMore: true}
		}
		if req.GetAfterId() != wrongCourse {
			t.Fatalf("unexpected Auth cursor: %s", req.GetAfterId())
		}
		return &authv1.ListStudentIdsResponse{UserIds: []string{best}}
	})
	h := New(service.New(students, profiles, swipeStoreStub{}, nil, nil))
	req := &matchv1.ListDiscoveryCandidatesRequest{
		ViewerId: discoveryViewer, Mode: "FRIENDS", Limit: 1,
		Institutes: []string{"иит", "Другой"}, Courses: []int32{2, 4}, TagIds: []string{tagB, tagA}, GoalIds: []string{anotherGoal, goal},
	}
	page, err := h.ListDiscoveryCandidates(t.Context(), req)
	if err != nil || len(page.GetItems()) != 1 || page.GetItems()[0].GetUserId() != best || len(page.GetItems()[0].GetTags()) != 2 || page.GetNextCursor() == "" {
		t.Fatalf("unexpected first ranked page: %v, %v", page, err)
	}
	req.Cursor = page.GetNextCursor()
	page, err = h.ListDiscoveryCandidates(t.Context(), req)
	if err != nil || len(page.GetItems()) != 1 || page.GetItems()[0].GetUserId() != first || page.GetNextCursor() != "" {
		t.Fatalf("unexpected second ranked page: %v, %v", page, err)
	}
}

func TestEventDiscoveryUsesMembersAndRanksSharedGoals(t *testing.T) {
	const event = "692eb923-518b-4b6a-9c44-71ac6727497e"
	const first = "f48b72dd-f191-4d2a-abb8-13213955e997"
	const shared = "f48b72dd-f191-4d2a-abb8-13213955e998"
	const goal = "00000000-0000-0000-0000-000000000003"
	profiles := &discoveryProfilesStub{state: "COMPLETE", goals: []string{goal}, public: func(id string) (*profilev1.PublicProfile, error) {
		profile := &profilev1.PublicProfile{UserId: id, DisplayName: "Анна"}
		if id == shared {
			profile.Goals = []*profilev1.CatalogTerm{{Id: goal}}
		}
		return profile, nil
	}}
	events := discoveryEventStub(func(req *eventv1.ListEventCandidatesRequest) (*eventv1.ListEventCandidatesResponse, error) {
		if req.GetUserId() != discoveryViewer || req.GetEventId() != event {
			t.Fatalf("unexpected Event request: %v", req)
		}
		if req.GetCursor() == "" {
			return &eventv1.ListEventCandidatesResponse{UserIds: []string{first}, NextCursor: new("members")}, nil
		}
		if req.GetCursor() != "members" {
			t.Fatalf("unexpected Event cursor: %s", req.GetCursor())
		}
		return &eventv1.ListEventCandidatesResponse{UserIds: []string{shared}}, nil
	})
	h := New(service.New(nil, profiles, swipeStoreStub{}, nil, events))
	page, err := h.ListDiscoveryCandidates(t.Context(), &matchv1.ListDiscoveryCandidatesRequest{ViewerId: discoveryViewer, Mode: "EVENTS", EventId: event})
	if err != nil || len(page.GetItems()) != 2 || page.GetItems()[0].GetUserId() != shared || page.GetItems()[1].GetUserId() != first || page.GetNextCursor() != "" {
		t.Fatalf("unexpected event feed: %v, %v", page, err)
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
	own       func(string) *profilev1.OwnProfile
	mu        sync.Mutex
	state     string
	tags      []string
	goals     []string
	privacy   *profilev1.Privacy
	requested []string
	public    func(string) (*profilev1.PublicProfile, error)
}

func (s *discoveryProfilesStub) GetOwnProfile(_ context.Context, req *profilev1.GetOwnProfileRequest, _ ...grpc.CallOption) (*profilev1.GetOwnProfileResponse, error) {
	if s.own != nil {
		return &profilev1.GetOwnProfileResponse{Profile: s.own(req.GetUserId())}, nil
	}
	return &profilev1.GetOwnProfileResponse{Profile: &profilev1.OwnProfile{
		UserId: req.GetUserId(), State: s.state, TagIds: s.tags, GoalIds: s.goals, Privacy: s.privacy,
	}}, nil
}

func (s *discoveryProfilesStub) GetPublicProfile(ctx context.Context, req *profilev1.GetPublicProfileRequest, _ ...grpc.CallOption) (*profilev1.GetPublicProfileResponse, error) {
	if _, ok := ctx.Deadline(); !ok || req.GetViewerId() != discoveryViewer {
		return nil, status.Error(codes.Internal, "unexpected public profile request")
	}
	s.mu.Lock()
	s.requested = append(s.requested, req.GetProfileUserId())
	s.mu.Unlock()
	item, err := s.public(req.GetProfileUserId())
	return &profilev1.GetPublicProfileResponse{Profile: item}, err
}

type discoveryStudentsStub func(*authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse

func (s discoveryStudentsStub) ListStudentIds(_ context.Context, req *authv1.ListStudentIdsRequest, _ ...grpc.CallOption) (*authv1.ListStudentIdsResponse, error) {
	return s(req), nil
}

type discoveryEventStub func(*eventv1.ListEventCandidatesRequest) (*eventv1.ListEventCandidatesResponse, error)

func (s discoveryEventStub) ListEventCandidates(_ context.Context, req *eventv1.ListEventCandidatesRequest, _ ...grpc.CallOption) (*eventv1.ListEventCandidatesResponse, error) {
	return s(req)
}

func (s swipeStoreStub) HasActiveMatch(context.Context, string, string) (bool, error) {
	return false, nil
}

func TestDiscoveryExcludesIncompleteAndHiddenCandidates(t *testing.T) {
	const hidden = "de000000-0000-4000-8000-000000000002"
	const incomplete = "de000000-0000-4000-8000-000000000003"
	const visible = "de000000-0000-4000-8000-000000000004"
	profiles := &discoveryProfilesStub{
		own: func(id string) *profilev1.OwnProfile {
			state := "COMPLETE"
			if id == incomplete {
				state = "INCOMPLETE"
			}
			return &profilev1.OwnProfile{UserId: id, State: state, Privacy: &profilev1.Privacy{DiscoveryEnabled: id != hidden}}
		},
		public: func(id string) (*profilev1.PublicProfile, error) {
			if id != visible {
				t.Errorf("ineligible profile was loaded: %s", id)
			}
			return &profilev1.PublicProfile{UserId: id, DisplayName: "Visible"}, nil
		},
	}
	students := discoveryStudentsStub(func(*authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse {
		return &authv1.ListStudentIdsResponse{UserIds: []string{discoveryViewer, hidden, incomplete, visible}}
	})
	h := New(service.New(students, profiles, swipeStoreStub{}, nil, nil))
	result, err := h.ListDiscoveryCandidates(t.Context(), &matchv1.ListDiscoveryCandidatesRequest{ViewerId: discoveryViewer, Mode: "TEAM"})
	if err != nil || len(result.GetItems()) != 1 || result.GetItems()[0].GetUserId() != visible {
		t.Fatalf("feed=%v err=%v", result, err)
	}
}
