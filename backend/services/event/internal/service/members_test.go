package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func TestListEventMembersOnlyReturnsVisibleProfiles(t *testing.T) {
	first := domain.Membership{
		ID: firstEvent, JoinedAt: time.Unix(100, 0).UTC(), UserID: viewerID,
	}
	second := domain.Membership{
		ID: secondEvent, JoinedAt: first.JoinedAt, UserID: "f48b72dd-f191-4d2a-abb8-13213955e996",
	}
	store := memberStoreFunc(func(_ context.Context, eventID string, query MemberQuery) ([]domain.Membership, error) {
		if eventID != firstEvent || query.Limit != 2 {
			t.Fatalf("unexpected member query: %q %+v", eventID, query)
		}
		if query.After == (MemberPosition{}) {
			return []domain.Membership{first, second}, nil
		}
		if query.After != (MemberPosition{ID: first.ID, JoinedAt: first.JoinedAt}) {
			t.Fatalf("unexpected position: %+v", query.After)
		}
		return []domain.Membership{second}, nil
	})
	profiles := memberProfilesStub{lookup: func(_ context.Context, actor string, ids []string) (map[string]PublicProfile, error) {
		if actor != viewerID || len(ids) != 1 {
			t.Fatalf("unexpected profile lookup: %q %v", actor, ids)
		}
		if ids[0] == second.UserID {
			return map[string]PublicProfile{second.UserID: {DisplayName: "Visible"}}, nil
		}
		return nil, nil
	}}
	events := New(memberStore{list: store}, profiles)
	page, err := events.ListEventMembers(t.Context(), viewerID, firstEvent, "", 1)
	if err != nil || len(page.Items) != 0 || page.NextCursor == nil {
		t.Fatalf("private first member: %+v, %v", page, err)
	}
	page, err = events.ListEventMembers(t.Context(), viewerID, firstEvent, *page.NextCursor, 1)
	if err != nil || len(page.Items) != 1 || page.Items[0].UserID != second.UserID || page.NextCursor != nil {
		t.Fatalf("visible second member: %+v, %v", page, err)
	}
	if _, err := New(memberStore{list: store}, nil).ListEventMembers(t.Context(), viewerID, firstEvent, "", 1); !errors.Is(err, ErrProfilesUnavailable) {
		t.Fatalf("missing profile adapter: %v", err)
	}
}

func TestListEventMembersRejectsInvalidProfileWithoutPartialPage(t *testing.T) {
	store := memberStore{list: func(context.Context, string, MemberQuery) ([]domain.Membership, error) {
		return []domain.Membership{{UserID: viewerID}, {UserID: secondEvent}}, nil
	}}
	profiles := memberProfilesStub{lookup: func(context.Context, string, []string) (map[string]PublicProfile, error) {
		return map[string]PublicProfile{viewerID: {DisplayName: "Visible"}, secondEvent: {DisplayName: " "}}, nil
	}}
	page, err := New(store, profiles).ListEventMembers(t.Context(), viewerID, firstEvent, "", 2)
	if !errors.Is(err, ErrInvalidProfileResponse) || len(page.Items) != 0 || page.NextCursor != nil {
		t.Fatalf("invalid member: %+v, %v", page, err)
	}
}

func TestListEventMemberIDsRequiresMembershipAndPaginates(t *testing.T) {
	first := domain.Membership{ID: firstEvent, UserID: viewerID, JoinedAt: time.Unix(100, 0).UTC()}
	second := domain.Membership{ID: secondEvent, UserID: "f48b72dd-f191-4d2a-abb8-13213955e996", JoinedAt: first.JoinedAt}
	joined := false
	store := memberStore{
		getEvent: func(_ context.Context, userID, eventID string) (domain.EventDetail, error) {
			if userID != viewerID || eventID != firstEvent {
				t.Fatalf("unexpected event lookup: %q %q", userID, eventID)
			}
			return domain.EventDetail{EventCard: domain.EventCard{Joined: joined}}, nil
		},
		list: func(_ context.Context, eventID string, query MemberQuery) ([]domain.Membership, error) {
			if !joined || eventID != firstEvent || query.Limit != 2 {
				t.Fatalf("unexpected member query: %q %+v", eventID, query)
			}
			if query.After == (MemberPosition{}) {
				return []domain.Membership{first, second}, nil
			}
			if query.After != (MemberPosition{ID: first.ID, JoinedAt: first.JoinedAt}) {
				t.Fatalf("unexpected position: %+v", query.After)
			}
			return []domain.Membership{second}, nil
		},
	}
	events := New(store, nil)
	if _, _, err := events.ListEventMemberIDs(t.Context(), viewerID, firstEvent, "", 1); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-member got %v, want forbidden", err)
	}
	joined = true
	ids, next, err := events.ListEventMemberIDs(t.Context(), viewerID, firstEvent, "", 1)
	if err != nil || !slices.Equal(ids, []string{first.UserID}) || next == nil {
		t.Fatalf("first page: %v %v %v", ids, next, err)
	}
	ids, next, err = events.ListEventMemberIDs(t.Context(), viewerID, firstEvent, *next, 1)
	if err != nil || !slices.Equal(ids, []string{second.UserID}) || next != nil {
		t.Fatalf("second page: %v %v %v", ids, next, err)
	}
}

func TestMemberCursorRejectsLineBreaks(t *testing.T) {
	cursor := encodeMemberCursor(domain.Membership{ID: firstEvent, JoinedAt: time.Unix(100, 0)})
	if _, err := decodeMemberCursor(cursor[:2] + "\r\n" + cursor[2:]); !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("cursor with embedded line break: %v", err)
	}
}

type memberStoreFunc func(context.Context, string, MemberQuery) ([]domain.Membership, error)

type memberStore struct {
	Repository
	getEvent  func(context.Context, string, string) (domain.EventDetail, error)
	list      memberStoreFunc
	chatState MemberChatState
	chatError error
}

func (s memberStore) GetEvent(ctx context.Context, userID, eventID string) (domain.EventDetail, error) {
	return s.getEvent(ctx, userID, eventID)
}

func (s memberStore) ListMemberships(ctx context.Context, eventID string, query MemberQuery) ([]domain.Membership, error) {
	return s.list(ctx, eventID, query)
}

func (s memberStore) GetMemberChatState(context.Context, string, string) (MemberChatState, error) {
	return s.chatState, s.chatError
}

func TestCheckMemberChat(t *testing.T) {
	const memberID = "f48b72dd-f191-4d2a-abb8-13213955e996"
	actor := domain.Actor{ID: viewerID, Roles: []string{"ADMIN"}}
	for _, tt := range []struct {
		name, targetID string
		state          MemberChatState
		repoError      error
		want           error
	}{
		{"foreign event with self target", viewerID, MemberChatState{OwnerID: memberID}, nil, domain.ErrForbidden},
		{"own event with self target", viewerID, MemberChatState{OwnerID: viewerID, Joined: true}, nil, domain.ErrEventNotFound},
		{"non-member", memberID, MemberChatState{OwnerID: viewerID}, nil, domain.ErrEventNotFound},
		{"missing event", memberID, MemberChatState{}, domain.ErrEventNotFound, domain.ErrEventNotFound},
		{"member of own event", memberID, MemberChatState{OwnerID: viewerID, Joined: true}, nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			events := New(memberStore{chatState: tt.state, chatError: tt.repoError}, nil)
			if err := events.CheckMemberChat(t.Context(), actor, firstEvent, tt.targetID); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

type memberProfilesStub struct {
	ProfileProvider
	lookup func(context.Context, string, []string) (map[string]PublicProfile, error)
}

func (p memberProfilesStub) VisibleProfiles(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfile, error) {
	return p.lookup(ctx, viewerID, userIDs)
}
