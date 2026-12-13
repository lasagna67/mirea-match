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
	memberships, next, err := s.eventMembershipPage(ctx, eventID, cursor, limit)
	if err != nil {
		return MemberPage{}, err
	}
	if len(memberships) == 0 {
		return MemberPage{}, nil
	}
	if s.profiles == nil {
		return MemberPage{}, ErrProfilesUnavailable
	}
	// Advance past hidden members even if the entire page is private.
	page := MemberPage{NextCursor: next}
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

func (s *Service) ListEventMemberIDs(ctx context.Context, viewerID, eventID, cursor string, limit int) ([]string, *string, error) {
	event, err := s.GetEvent(ctx, viewerID, eventID)
	if err != nil {
		return nil, nil, err
	}
	if !event.Joined {
		return nil, nil, domain.ErrForbidden
	}
	members, next, err := s.eventMembershipPage(ctx, eventID, cursor, limit)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]string, len(members))
	for i, member := range members {
		ids[i] = member.UserID
	}
	return ids, next, nil
}

func (s *Service) eventMembershipPage(ctx context.Context, eventID, cursor string, limit int) ([]domain.Membership, *string, error) {
	limit, err := pageSize(limit)
	if err != nil {
		return nil, nil, err
	}
	position, err := decodeMemberCursor(cursor)
	if err != nil {
		return nil, nil, err
	}
	members, err := s.events.ListMemberships(ctx, eventID, MemberQuery{After: position, Limit: limit + 1})
	if err != nil {
		return nil, nil, err
	}
	if len(members) > limit {
		next := encodeMemberCursor(members[limit-1])
		return members[:limit], &next, nil
	}
	return members, nil, nil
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
