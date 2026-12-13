package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) ListEventMembers(ctx context.Context, viewerID, eventID, cursor string, limit int) (MemberPage, error) {
	if err := validateEventIDs(viewerID, eventID); err != nil {
		return MemberPage{}, err
	}
	limit, err := pageSize(limit)
	if err != nil {
		return MemberPage{}, err
	}
	after, err := decodeMemberCursor(cursor)
	if err != nil {
		return MemberPage{}, err
	}
	memberships, err := s.events.ListMemberships(ctx, eventID, MemberQuery{After: after, Limit: limit + 1})
	if err != nil {
		return MemberPage{}, err
	}
	if len(memberships) == 0 {
		return MemberPage{}, nil
	}
	if s.profiles == nil {
		return MemberPage{}, ErrProfilesUnavailable
	}
	page := MemberPage{}
	if len(memberships) > limit {
		memberships = memberships[:limit]
		// Advance past hidden members even if the entire page is private.
		next := encodeMemberCursor(memberships[limit-1])
		page.NextCursor = &next
	}
	ids := make([]string, len(memberships))
	for i, membership := range memberships {
		ids[i] = membership.UserID
	}
	profiles, err := s.profiles.VisibleProfiles(ctx, viewerID, ids)
	if err != nil {
		return MemberPage{}, fmt.Errorf("resolve member profiles: %w", err)
	}
	for _, membership := range memberships {
		profile, found := profiles[membership.UserID]
		if !found {
			continue
		}
		if !domain.ValidDisplayName(profile.DisplayName) {
			return MemberPage{}, fmt.Errorf("%w: invalid member display name", ErrInvalidProfileResponse)
		}
		page.Items = append(page.Items, Member{UserID: membership.UserID, Profile: profile, JoinedAt: membership.JoinedAt})
	}
	return page, nil
}

func (s *Service) CheckMemberChat(ctx context.Context, actor domain.Actor, eventID, studentID string) error {
	if err := actor.RequireOrganizer(); err != nil {
		return err
	}
	if !domain.ValidID(eventID) || !domain.ValidID(studentID) {
		return domain.ErrInvalidRequest
	}
	state, err := s.events.GetMemberChatState(ctx, eventID, studentID)
	if err != nil {
		return err
	}
	if !strings.EqualFold(actor.ID, state.OwnerID) {
		return domain.ErrForbidden
	}
	if !state.Joined || strings.EqualFold(actor.ID, studentID) {
		return domain.ErrEventNotFound
	}
	return nil
}

func (s *Service) CheckMembership(ctx context.Context, userID, eventID string) (bool, error) {
	if err := validateEventIDs(userID, eventID); err != nil {
		return false, err
	}
	state, err := s.events.GetMemberChatState(ctx, eventID, userID)
	return state.Joined, err
}

func (s *Service) ListCandidates(ctx context.Context, userID, eventID, cursor string, limit int) ([]string, *string, error) {
	joined, err := s.CheckMembership(ctx, userID, eventID)
	if err != nil {
		return nil, nil, err
	}
	if !joined {
		return nil, nil, domain.ErrForbidden
	}
	limit, err = pageSize(limit)
	if err != nil {
		return nil, nil, err
	}
	after, err := decodeMemberCursor(cursor)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.events.ListMemberships(ctx, eventID, MemberQuery{After: after, Limit: limit + 1, ExcludeUserID: userID})
	if err != nil {
		return nil, nil, err
	}
	var next *string
	if len(rows) > limit {
		rows = rows[:limit]
		c := encodeMemberCursor(rows[limit-1])
		next = &c
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.UserID)
	}
	return ids, next, nil
}
