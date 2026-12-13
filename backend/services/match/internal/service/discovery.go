package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidDiscoveryMode      = errors.New("invalid discovery mode or missing event ID")
	ErrEventDiscoveryUnavailable = errors.New("event discovery is unavailable")
	ErrInvalidPage               = errors.New("invalid cursor or limit")
	ErrCompleteProfileRequired   = errors.New("a complete profile is required")
)

type StudentSource interface {
	ListStudentIds(context.Context, *authv1.ListStudentIdsRequest, ...grpc.CallOption) (*authv1.ListStudentIdsResponse, error)
}

type ProfileClient interface {
	GetOwnProfile(context.Context, *profilev1.GetOwnProfileRequest, ...grpc.CallOption) (*profilev1.GetOwnProfileResponse, error)
	GetPublicProfile(context.Context, *profilev1.GetPublicProfileRequest, ...grpc.CallOption) (*profilev1.GetPublicProfileResponse, error)
}

type SwipeStore interface {
	Apply(context.Context, string, string, string) (bool, *repo.Match, error)
	ListIncoming(context.Context, string, *time.Time, string, int) ([]repo.IncomingLike, error)
	ExcludedCandidates(context.Context, string, []string) ([]string, error)
	GetMatch(context.Context, string, string) (repo.Match, error)
	ListConfirmed(context.Context, string, *time.Time, string, int) ([]repo.Match, error)
}

type ChatClient interface {
	GetMatchChat(context.Context, *chatv1.GetMatchChatRequest, ...grpc.CallOption) (*chatv1.GetMatchChatResponse, error)
}

type Match struct {
	students StudentSource
	profiles ProfileClient
	swipes   SwipeStore
	chats    ChatClient
}

func New(students StudentSource, profiles ProfileClient, swipes SwipeStore, chats ChatClient) *Match {
	return &Match{students: students, profiles: profiles, swipes: swipes, chats: chats}
}

func (s *Match) ListDiscovery(ctx context.Context, viewerID, mode, eventID, cursor string, limit int32) ([]*profilev1.PublicProfile, *string, error) {
	switch mode {
	case "", "FRIENDS", "TEAM":
	case "EVENTS":
		if eventID == "" {
			return nil, nil, ErrInvalidDiscoveryMode
		}
		return nil, nil, ErrEventDiscoveryUnavailable
	default:
		return nil, nil, ErrInvalidDiscoveryMode
	}
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 {
		return nil, nil, ErrInvalidPage
	}
	var after []byte
	if cursor != "" {
		if len(cursor) != base64.RawURLEncoding.EncodedLen(36) {
			return nil, nil, ErrInvalidPage
		}
		var err error
		after, err = base64.RawURLEncoding.Strict().DecodeString(cursor)
		if err != nil {
			return nil, nil, ErrInvalidPage
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := s.requireCompleteProfile(ctx, viewerID); err != nil {
		return nil, nil, err
	}
	students, err := s.students.ListStudentIds(ctx, &authv1.ListStudentIdsRequest{
		ViewerId: viewerID, AfterId: string(after), Limit: limit,
	})
	if err != nil {
		return nil, nil, err
	}
	if students == nil || (students.GetHasMore() && len(students.GetUserIds()) == 0) {
		return nil, nil, status.Error(codes.Internal, "Auth returned an invalid student page")
	}

	ids := students.GetUserIds()
	if len(ids) == 0 {
		return nil, nil, nil
	}
	excluded, err := s.swipes.ExcludedCandidates(ctx, viewerID, ids)
	if err != nil {
		return nil, nil, err
	}
	hidden := make(map[string]bool, len(excluded))
	for _, id := range excluded {
		hidden[id] = true
	}
	items := make([]*profilev1.PublicProfile, 0, len(ids))
	for _, id := range ids {
		if hidden[id] {
			continue
		}
		item, err := s.publicProfile(ctx, viewerID, id)
		if err != nil {
			return nil, nil, err
		}
		if item == nil {
			continue
		}
		bio := item.Bio
		if bio != nil && utf8.RuneCountInString(*bio) > 300 {
			short := string([]rune(*bio)[:300])
			bio = &short
		}
		items = append(items, &profilev1.PublicProfile{
			UserId: item.GetUserId(), DisplayName: item.GetDisplayName(), AvatarUrl: item.AvatarUrl,
			Institute: item.GetInstitute(), Course: item.GetCourse(), Bio: bio,
		})
	}
	if students.GetHasMore() {
		// Advance through the Auth page even if Profile hid its last candidate.
		next := base64.RawURLEncoding.EncodeToString([]byte(ids[len(ids)-1]))
		return items, &next, nil
	}
	return items, nil, nil
}

func (s *Match) requireCompleteProfile(ctx context.Context, viewerID string) error {
	response, err := s.profiles.GetOwnProfile(ctx, &profilev1.GetOwnProfileRequest{UserId: viewerID})
	if err != nil {
		return err
	}
	profile := response.GetProfile()
	if !strings.EqualFold(profile.GetUserId(), viewerID) || profile.GetState() != "COMPLETE" {
		return ErrCompleteProfileRequired
	}
	return nil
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
