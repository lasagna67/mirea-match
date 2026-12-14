package service

import (
	"context"
	"errors"
	"strings"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidDiscoveryMode    = errors.New("invalid discovery mode")
	ErrDiscoveryEventRequired  = errors.New("event ID is required in EVENTS mode")
	ErrInvalidDiscoveryFilters = errors.New("invalid discovery filters")
	ErrInvalidPage             = errors.New("invalid cursor or limit")
	ErrCompleteProfileRequired = errors.New("a complete profile is required")
	ErrDiscoveryDisabled       = errors.New("discovery is disabled in profile settings")
)

type StudentSource interface {
	ListStudentIds(context.Context, *authv1.ListStudentIdsRequest, ...grpc.CallOption) (*authv1.ListStudentIdsResponse, error)
}

type ProfileClient interface {
	GetOwnProfile(context.Context, *profilev1.GetOwnProfileRequest, ...grpc.CallOption) (*profilev1.GetOwnProfileResponse, error)
	GetPublicProfile(context.Context, *profilev1.GetPublicProfileRequest, ...grpc.CallOption) (*profilev1.GetPublicProfileResponse, error)
}

type SwipeStore interface {
	HasActiveMatch(context.Context, string, string) (bool, error)
	Apply(context.Context, string, string, string) (bool, *repo.Match, error)
	ListIncoming(context.Context, string, *time.Time, string, int) ([]repo.IncomingLike, error)
	ExcludedCandidates(context.Context, string, []string) ([]string, error)
	GetMatch(context.Context, string, string) (repo.Match, error)
	ListConfirmed(context.Context, string, *time.Time, string, int) ([]repo.Match, error)
}

type ChatClient interface {
	GetMatchChat(context.Context, *chatv1.GetMatchChatRequest, ...grpc.CallOption) (*chatv1.GetMatchChatResponse, error)
}

type EventMembers interface {
	ListEventCandidates(context.Context, *eventv1.ListEventCandidatesRequest, ...grpc.CallOption) (*eventv1.ListEventCandidatesResponse, error)
}

type Match struct {
	students StudentSource
	profiles ProfileClient
	swipes   SwipeStore
	chats    ChatClient
	events   EventMembers
}

func New(students StudentSource, profiles ProfileClient, swipes SwipeStore, chats ChatClient, events EventMembers) *Match {
	return &Match{students: students, profiles: profiles, swipes: swipes, chats: chats, events: events}
}

func (s *Match) completeProfile(ctx context.Context, viewerID string) (*profilev1.OwnProfile, error) {
	response, err := s.profiles.GetOwnProfile(ctx, &profilev1.GetOwnProfileRequest{UserId: viewerID})
	if err != nil {
		return nil, err
	}
	profile := response.GetProfile()
	if !strings.EqualFold(profile.GetUserId(), viewerID) || profile.GetState() != "COMPLETE" {
		return nil, ErrCompleteProfileRequired
	}
	return profile, nil
}

func (s *Match) publicProfile(ctx context.Context, viewerID, candidateID string) (*profilev1.PublicProfile, error) {
	response, err := s.profiles.GetPublicProfile(ctx, &profilev1.GetPublicProfileRequest{ViewerId: viewerID, ProfileUserId: candidateID})
	if err != nil {
		if profileHidden(err) {
			return nil, nil
		}
		return nil, err
	}
	profile := response.GetProfile()
	if !strings.EqualFold(profile.GetUserId(), candidateID) || strings.TrimSpace(profile.GetDisplayName()) == "" {
		return nil, status.Error(codes.Internal, "Profile returned an invalid candidate")
	}
	return profile, nil
}

func profileHidden(err error) bool {
	result := status.Convert(err)
	switch result.Code() {
	case codes.NotFound, codes.PermissionDenied:
		return true
	case codes.Unavailable:
		// Profile currently reports MATCHES_ONLY this way when its match checker is absent.
		return result.Message() == "profile match check is unavailable"
	default:
		return false
	}
}
