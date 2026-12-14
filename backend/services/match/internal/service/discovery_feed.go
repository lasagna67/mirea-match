package service

import (
	"cmp"
	"context"
	"encoding/base64"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const discoveryBatchSize = 100

type rankedProfile struct {
	profile *profilev1.PublicProfile
	score   int
}

func (s *Match) ListDiscovery(ctx context.Context, req *matchv1.ListDiscoveryCandidatesRequest) ([]*profilev1.PublicProfile, *string, error) {
	mode := req.GetMode()
	if mode == "" {
		mode = "FRIENDS"
	}
	switch mode {
	case "FRIENDS", "TEAM":
	case "EVENTS":
		if req.GetEventId() == "" {
			return nil, nil, ErrDiscoveryEventRequired
		}
	default:
		return nil, nil, ErrInvalidDiscoveryMode
	}
	if !validID(req.GetViewerId()) {
		return nil, nil, ErrInvalidUserID
	}
	if !validDiscoveryFilters(req) {
		return nil, nil, ErrInvalidDiscoveryFilters
	}
	limit := int(req.GetLimit())
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 {
		return nil, nil, ErrInvalidPage
	}
	score, afterID, err := decodeDiscoveryCursor(req.GetCursor())
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	viewer, err := s.completeProfile(ctx, req.GetViewerId())
	if err != nil {
		return nil, nil, err
	}
	if privacy := viewer.GetPrivacy(); privacy != nil && !privacy.GetDiscoveryEnabled() {
		return nil, nil, ErrDiscoveryDisabled
	}
	ranked := mode == "EVENTS" || (mode == "FRIENDS" && len(viewer.GetTagIds()) > 0)
	var candidates []rankedProfile
	sourceCursor := ""
	if !ranked {
		sourceCursor = afterID
	}
	for {
		ids, next, err := s.discoveryIDs(ctx, req, mode, sourceCursor)
		if err != nil {
			return nil, nil, err
		}
		profiles, err := s.discoveryProfiles(ctx, req, ids)
		if err != nil {
			return nil, nil, err
		}
		for _, profile := range profiles {
			rank := discoveryScore(mode, viewer, profile)
			id := strings.ToLower(profile.GetUserId())
			if afterID == "" || rank < score || (rank == score && id > afterID) {
				candidates = append(candidates, rankedProfile{profile: profile, score: rank})
			}
		}
		if ranked {
			// Keep only enough candidates for this page and its continuation.
			slices.SortFunc(candidates, func(a, b rankedProfile) int {
				if a.score != b.score {
					return cmp.Compare(b.score, a.score)
				}
				return cmp.Compare(strings.ToLower(a.profile.GetUserId()), strings.ToLower(b.profile.GetUserId()))
			})
			if len(candidates) > limit+1 {
				clear(candidates[limit+1:])
				candidates = candidates[:limit+1]
			}
		}
		if next == "" || (!ranked && len(candidates) > limit) {
			break
		}
		if next == sourceCursor {
			return nil, nil, status.Error(codes.Internal, "discovery source returned a repeated cursor")
		}
		sourceCursor = next
	}
	var next *string
	if len(candidates) > limit {
		candidates = candidates[:limit]
		last := candidates[limit-1]
		cursor := base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(last.score) + "/" + strings.ToLower(last.profile.GetUserId())))
		next = &cursor
	}
	items := make([]*profilev1.PublicProfile, 0, len(candidates))
	for _, candidate := range candidates {
		items = append(items, candidate.profile)
	}
	return items, next, nil
}

func (s *Match) discoveryIDs(ctx context.Context, req *matchv1.ListDiscoveryCandidatesRequest, mode, cursor string) ([]string, string, error) {
	if mode == "EVENTS" {
		page, err := s.events.ListEventCandidates(ctx, &eventv1.ListEventCandidatesRequest{
			UserId: req.GetViewerId(), EventId: req.GetEventId(), Cursor: cursor, Limit: discoveryBatchSize,
		})
		if err != nil {
			return nil, "", err
		}
		if page == nil {
			return nil, "", status.Error(codes.Internal, "Event returned no membership page")
		}
		return page.GetUserIds(), page.GetNextCursor(), nil
	}
	page, err := s.students.ListStudentIds(ctx, &authv1.ListStudentIdsRequest{
		ViewerId: req.GetViewerId(), AfterId: cursor, Limit: discoveryBatchSize,
	})
	if err != nil {
		return nil, "", err
	}
	ids := page.GetUserIds()
	if page == nil || (page.GetHasMore() && len(ids) == 0) {
		return nil, "", status.Error(codes.Internal, "Auth returned an invalid student page")
	}
	if page.GetHasMore() {
		return ids, strings.ToLower(ids[len(ids)-1]), nil
	}
	return ids, "", nil
}

func (s *Match) discoveryProfiles(ctx context.Context, req *matchv1.ListDiscoveryCandidatesRequest, ids []string) ([]*profilev1.PublicProfile, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	viewerID := req.GetViewerId()
	excluded, err := s.swipes.ExcludedCandidates(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	hidden := idSet(excluded)
	profiles := make([]*profilev1.PublicProfile, len(ids))
	group, loadCtx := errgroup.WithContext(ctx)
	group.SetLimit(8)
	for i, id := range ids {
		if strings.EqualFold(id, viewerID) || hidden[strings.ToLower(id)] {
			continue
		}
		group.Go(func() error {
			own, err := s.profiles.GetOwnProfile(loadCtx, &profilev1.GetOwnProfileRequest{UserId: id})
			if err != nil {
				if profileHidden(err) {
					return nil
				}
				return err
			}
			candidate := own.GetProfile()
			if candidate == nil || !strings.EqualFold(candidate.GetUserId(), id) {
				return status.Error(codes.Internal, "Profile returned an invalid discovery state")
			}
			if candidate.GetState() != "COMPLETE" || (candidate.GetPrivacy() != nil && !candidate.GetPrivacy().GetDiscoveryEnabled()) {
				return nil
			}
			profile, err := s.publicProfile(loadCtx, viewerID, id)
			if err != nil {
				return err
			}
			if profile != nil && matchesDiscoveryFilters(profile, req) {
				profiles[i] = discoveryCard(profile)
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(profiles, func(profile *profilev1.PublicProfile) bool { return profile == nil }), nil
}

func discoveryCard(profile *profilev1.PublicProfile) *profilev1.PublicProfile {
	bio := profile.Bio
	if bio != nil && utf8.RuneCountInString(*bio) > 300 {
		short := string([]rune(*bio)[:300])
		bio = &short
	}
	return &profilev1.PublicProfile{
		UserId: profile.GetUserId(), DisplayName: profile.GetDisplayName(), AvatarUrl: profile.AvatarUrl,
		Institute: profile.GetInstitute(), Course: profile.GetCourse(), Bio: bio,
		Tags: profile.GetTags(), Goals: profile.GetGoals(),
	}
}

func matchesDiscoveryFilters(profile *profilev1.PublicProfile, req *matchv1.ListDiscoveryCandidatesRequest) bool {
	return (len(req.GetInstitutes()) == 0 || slices.ContainsFunc(req.GetInstitutes(), func(institute string) bool {
		return strings.EqualFold(strings.TrimSpace(institute), strings.TrimSpace(profile.GetInstitute()))
	})) && (len(req.GetCourses()) == 0 || slices.Contains(req.GetCourses(), profile.GetCourse())) &&
		(len(req.GetTagIds()) == 0 || sharedTerms(req.GetTagIds(), profile.GetTags(), false) > 0) &&
		(len(req.GetGoalIds()) == 0 || sharedTerms(req.GetGoalIds(), profile.GetGoals(), false) > 0)
}

func discoveryScore(mode string, viewer *profilev1.OwnProfile, candidate *profilev1.PublicProfile) int {
	switch mode {
	case "FRIENDS":
		return sharedTerms(viewer.GetTagIds(), candidate.GetTags(), true)
	case "EVENTS":
		return sharedTerms(viewer.GetGoalIds(), candidate.GetGoals(), false)
	default:
		return 0
	}
}

func sharedTerms(ids []string, terms []*profilev1.CatalogTerm, globalOnly bool) int {
	wanted := idSet(ids)
	count := 0
	for _, term := range terms {
		id := strings.ToLower(term.GetId())
		if wanted[id] && (!globalOnly || term.GetScope() == "GLOBAL") {
			count++
			delete(wanted, id)
		}
	}
	return count
}

func idSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[strings.ToLower(id)] = true
	}
	return set
}

func validDiscoveryFilters(req *matchv1.ListDiscoveryCandidatesRequest) bool {
	if req.GetEventId() != "" && !validID(req.GetEventId()) {
		return false
	}
	for _, ids := range [][]string{req.GetTagIds(), req.GetGoalIds()} {
		if len(ids) > 20 || len(idSet(ids)) != len(ids) {
			return false
		}
		for _, id := range ids {
			if !validID(id) {
				return false
			}
		}
	}
	if len(req.GetInstitutes()) > 20 {
		return false
	}
	institutes := make(map[string]bool, len(req.GetInstitutes()))
	for _, name := range req.GetInstitutes() {
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 120 || institutes[key] {
			return false
		}
		institutes[key] = true
	}
	var courses [7]bool
	for _, course := range req.GetCourses() {
		if course < 1 || course > 6 || courses[course] {
			return false
		}
		courses[course] = true
	}
	return true
}

func decodeDiscoveryCursor(cursor string) (int, string, error) {
	if cursor == "" {
		return 0, "", nil
	}
	if len(cursor) > 96 || strings.ContainsAny(cursor, "\r\n") {
		return 0, "", ErrInvalidPage
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return 0, "", ErrInvalidPage
	}
	value, id, found := strings.Cut(string(raw), "/")
	if !found && validID(value) {
		return 0, strings.ToLower(value), nil
	}
	score, err := strconv.Atoi(value)
	if err != nil || score < 0 || !validID(id) {
		return 0, "", ErrInvalidPage
	}
	return score, strings.ToLower(id), nil
}
