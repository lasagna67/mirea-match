package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

type PublicProfile struct {
	DisplayName        string
	AvatarURL          *string
	UniversityVerified *bool
}

type MemberProfiles interface {
	// VisibleProfiles returns only the public projections this viewer may see.
	VisibleProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfile, error)
}

type MemberPosition struct {
	ID       string
	JoinedAt time.Time
}

type MemberRecord struct {
	MemberPosition
	UserID string
}

type MemberQuery struct {
	After MemberPosition
	Limit int
}

type Member struct {
	UserID   string
	Profile  PublicProfile
	JoinedAt time.Time
}

type MemberPage struct {
	Items      []Member
	NextCursor *string
}

var ErrProfilesUnavailable = errors.New("public profile lookup is unavailable")

func (s *EventService) ListEventMembers(ctx context.Context, viewerID, eventID, cursor string, limit int) (MemberPage, error) {
	if err := validateEventIDs(viewerID, eventID); err != nil {
		return MemberPage{}, err
	}
	if limit < 0 || limit > 100 {
		return MemberPage{}, ErrInvalidQuery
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
		if !validText(profile.DisplayName, 161) {
			return MemberPage{}, ErrProfilesUnavailable
		}
		page.Items = append(page.Items, Member{UserID: record.UserID, Profile: profile, JoinedAt: record.JoinedAt})
	}
	return page, nil
}

func decodeMemberCursor(cursor string) (MemberPosition, error) {
	if cursor == "" {
		return MemberPosition{}, nil
	}
	if len(cursor) > 128 {
		return MemberPosition{}, ErrInvalidQuery
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return MemberPosition{}, ErrInvalidQuery
	}
	joined, id, found := strings.Cut(string(raw), "/")
	at, err := time.Parse(time.RFC3339Nano, joined)
	if !found || err != nil || at.IsZero() || !uuidPattern.MatchString(id) {
		return MemberPosition{}, ErrInvalidQuery
	}
	return MemberPosition{ID: id, JoinedAt: at}, nil
}

func (s *EventService) CheckMemberChat(ctx context.Context, actor Actor, eventID, studentID string) error {
	if err := requireAdmin(actor); err != nil {
		return err
	}
	if !uuidPattern.MatchString(eventID) || !uuidPattern.MatchString(studentID) {
		return ErrInvalidQuery
	}
	if err := s.events.CheckMemberChat(ctx, actor.ID, eventID, studentID); err != nil {
		return err
	}
	if strings.EqualFold(actor.ID, studentID) {
		return ErrEventNotFound
	}
	return nil
}
