package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestListEventMembersOnlyReturnsVisibleProfiles(t *testing.T) {
	first := MemberRecord{
		MemberPosition: MemberPosition{ID: firstEvent, JoinedAt: time.Unix(100, 0).UTC()},
		UserID:         viewerID,
	}
	second := MemberRecord{
		MemberPosition: MemberPosition{ID: secondEvent, JoinedAt: first.JoinedAt},
		UserID:         "f48b72dd-f191-4d2a-abb8-13213955e996",
	}
	store := memberStoreFunc(func(_ context.Context, eventID string, query MemberQuery) ([]MemberRecord, error) {
		if eventID != firstEvent || query.Limit != 2 {
			t.Fatalf("unexpected member query: %q %+v", eventID, query)
		}
		if query.After == (MemberPosition{}) {
			return []MemberRecord{first, second}, nil
		}
		if query.After != first.MemberPosition {
			t.Fatalf("unexpected position: %+v", query.After)
		}
		return []MemberRecord{second}, nil
	})
	profiles := profileLookupFunc(func(_ context.Context, actor string, ids []string) (map[string]PublicProfile, error) {
		if actor != viewerID || len(ids) != 1 {
			t.Fatalf("unexpected profile lookup: %q %v", actor, ids)
		}
		if ids[0] == second.UserID {
			return map[string]PublicProfile{second.UserID: {DisplayName: "Visible"}}, nil
		}
		return nil, nil
	})
	events := NewEventService(memberStore{list: store}, profiles)
	page, err := events.ListEventMembers(t.Context(), viewerID, firstEvent, "", 1)
	if err != nil || len(page.Items) != 0 || page.NextCursor == nil {
		t.Fatalf("private first member: %+v, %v", page, err)
	}
	page, err = events.ListEventMembers(t.Context(), viewerID, firstEvent, *page.NextCursor, 1)
	if err != nil || len(page.Items) != 1 || page.Items[0].UserID != second.UserID || page.NextCursor != nil {
		t.Fatalf("visible second member: %+v, %v", page, err)
	}
	if _, err := NewEventService(memberStore{list: store}, nil).ListEventMembers(t.Context(), viewerID, firstEvent, "", 1); !errors.Is(err, ErrProfilesUnavailable) {
		t.Fatalf("missing profile adapter: %v", err)
	}
}

type memberStoreFunc func(context.Context, string, MemberQuery) ([]MemberRecord, error)

type memberStore struct {
	EventStore
	list      memberStoreFunc
	chatError error
}

func (s memberStore) ListMemberRecords(ctx context.Context, eventID string, query MemberQuery) ([]MemberRecord, error) {
	return s.list(ctx, eventID, query)
}

func (s memberStore) CheckMemberChat(context.Context, string, string, string) error {
	return s.chatError
}

func TestCheckMemberChatChecksOwnershipBeforeSelfTarget(t *testing.T) {
	actor := Actor{ID: viewerID, Roles: []string{"ADMIN"}}
	events := NewEventService(memberStore{chatError: ErrForbidden}, nil)
	if err := events.CheckMemberChat(t.Context(), actor, firstEvent, viewerID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("foreign event with self target: %v", err)
	}
	events = NewEventService(memberStore{}, nil)
	if err := events.CheckMemberChat(t.Context(), actor, firstEvent, viewerID); !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("own event with self target: %v", err)
	}
}

type profileLookupFunc func(context.Context, string, []string) (map[string]PublicProfile, error)

func (f profileLookupFunc) VisibleProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfile, error) {
	return f(ctx, viewerID, userIDs)
}
