package service

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Service) ListEventMembers(ctx context.Context, viewerID, eventID, cursor string, limit int) (MemberPage, error) {
	if err := validateEventIDs(viewerID, eventID); err != nil {
		return MemberPage{}, err
	}
	if limit < 0 || limit > 100 {
		return MemberPage{}, domain.ErrInvalidQuery
	}
	if limit == 0 {
		limit = 20
	}
	after, err := decodeMemberCursor(cursor)
	if err != nil {
		return MemberPage{}, err
	}
	records, err := s.events.ListMemberRecords(ctx, eventID, MemberQuery{After: after, Limit: limit + 1})
	if err != nil {
		return MemberPage{}, err
	}
	if len(records) == 0 {
		return MemberPage{}, nil
	}
	if s.profiles == nil {
		return MemberPage{}, ErrProfilesUnavailable
	}
	page := MemberPage{}
	if len(records) > limit {
		records = records[:limit]
		last := records[limit-1]
		next := base64.RawURLEncoding.EncodeToString([]byte(last.JoinedAt.UTC().Format(time.RFC3339Nano) + "/" + last.ID))
		page.NextCursor = &next
	}
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = record.UserID
	}
	profiles, err := s.profiles.VisibleProfiles(ctx, viewerID, ids)
	if err != nil {
		return MemberPage{}, err
	}
	for _, record := range records {
		profile, found := profiles[record.UserID]
		if !found {
			continue
		}
		if !domain.ValidDisplayName(profile.DisplayName) {
			return MemberPage{}, ErrProfilesUnavailable
		}
		page.Items = append(page.Items, Member{UserID: record.UserID, Profile: profile, JoinedAt: record.JoinedAt})
	}
	return page, nil
}

func (s *Service) CheckMemberChat(ctx context.Context, actor domain.Actor, eventID, studentID string) error {
	if err := actor.RequireAdmin(); err != nil {
		return err
	}
	if !domain.ValidID(eventID) || !domain.ValidID(studentID) {
		return domain.ErrInvalidQuery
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
