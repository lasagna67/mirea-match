package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidDiscoveryMode      = errors.New("invalid discovery mode or missing event ID")
	ErrEventDiscoveryUnavailable = errors.New("event discovery is unavailable")
	ErrInvalidDiscoveryPage      = errors.New("invalid discovery cursor or limit")
	ErrDiscoveryForbidden        = errors.New("a complete profile is required for discovery")
)

type StudentSource interface {
	ListStudentIds(context.Context, *authv1.ListStudentIdsRequest, ...grpc.CallOption) (*authv1.ListStudentIdsResponse, error)
}

type ProfileClient interface {
	GetOwnProfile(context.Context, *profilev1.GetOwnProfileRequest, ...grpc.CallOption) (*profilev1.GetOwnProfileResponse, error)
	GetPublicProfile(context.Context, *profilev1.GetPublicProfileRequest, ...grpc.CallOption) (*profilev1.GetPublicProfileResponse, error)
}

type Discovery struct {
	students StudentSource
	profiles ProfileClient
}

func NewDiscovery(students StudentSource, profiles ProfileClient) *Discovery {
	return &Discovery{students: students, profiles: profiles}
}

func (s *Discovery) List(ctx context.Context, viewerID, mode, eventID, cursor string, limit int32) ([]*profilev1.PublicProfile, *string, error) {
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
		return nil, nil, ErrInvalidDiscoveryPage
	}
	var after []byte
	if cursor != "" {
		if len(cursor) != base64.RawURLEncoding.EncodedLen(36) {
			return nil, nil, ErrInvalidDiscoveryPage
		}
		var err error
		after, err = base64.RawURLEncoding.Strict().DecodeString(cursor)
		if err != nil {
			return nil, nil, ErrInvalidDiscoveryPage
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	viewer, err := s.profiles.GetOwnProfile(ctx, &profilev1.GetOwnProfileRequest{UserId: viewerID})
	if err != nil {
		return nil, nil, err
	}
	if !strings.EqualFold(viewer.GetProfile().GetUserId(), viewerID) || viewer.GetProfile().GetState() != "COMPLETE" {
		return nil, nil, ErrDiscoveryForbidden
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
	items := make([]*profilev1.PublicProfile, 0, len(ids))
	for _, id := range ids {
		profile, err := s.profiles.GetPublicProfile(ctx, &profilev1.GetPublicProfileRequest{ViewerId: viewerID, ProfileUserId: id})
		if err != nil {
			if profileHidden(err) {
				continue
			}
			return nil, nil, err
		}
		item := profile.GetProfile()
		if !strings.EqualFold(item.GetUserId(), id) {
			return nil, nil, status.Error(codes.Internal, "Profile returned an unexpected candidate")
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
