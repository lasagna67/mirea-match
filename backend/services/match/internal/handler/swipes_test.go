package handler

import (
	"testing"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const swipeTarget = "f48b72dd-f191-4d2a-abb8-13213955e997"

func TestApplySwipe(t *testing.T) {
	for _, tt := range []struct {
		name, target, decision, viewerState string
		student, visible, saved             bool
		wantCall                            bool
		want                                codes.Code
	}{
		{"like", swipeTarget, "LIKE", "COMPLETE", true, true, true, true, codes.OK},
		{"dislike", swipeTarget, "DISLIKE", "COMPLETE", true, true, true, true, codes.OK},
		{"self", discoveryViewer, "LIKE", "COMPLETE", true, true, false, false, codes.InvalidArgument},
		{"incomplete", swipeTarget, "LIKE", "INCOMPLETE", true, true, false, false, codes.PermissionDenied},
		{"not a student", swipeTarget, "LIKE", "COMPLETE", false, true, false, false, codes.NotFound},
		{"private", swipeTarget, "LIKE", "COMPLETE", true, false, false, false, codes.NotFound},
		{"conflict", swipeTarget, "DISLIKE", "COMPLETE", true, true, false, true, codes.FailedPrecondition},
	} {
		t.Run(tt.name, func(t *testing.T) {
			students := discoveryStudentsStub(func(req *authv1.ListStudentIdsRequest) *authv1.ListStudentIdsResponse {
				if req.GetViewerId() != discoveryViewer || req.GetCandidateId() != tt.target || req.GetLimit() != 1 {
					t.Fatalf("unexpected Auth request: %v", req)
				}
				if !tt.student {
					return &authv1.ListStudentIdsResponse{}
				}
				return &authv1.ListStudentIdsResponse{UserIds: []string{tt.target}}
			})
			profiles := &discoveryProfilesStub{state: tt.viewerState, public: func(id string) (*profilev1.PublicProfile, error) {
				if !tt.visible {
					return nil, status.Error(codes.NotFound, "private profile")
				}
				return &profilev1.PublicProfile{UserId: id, DisplayName: "Анна"}, nil
			}}
			called := false
			store := swipeStoreStub{apply: func(viewerID, targetID, decision string) (bool, error) {
				called = true
				if viewerID != discoveryViewer || targetID != tt.target || decision != tt.decision {
					t.Fatalf("unexpected write: %s %s %s", viewerID, targetID, decision)
				}
				return tt.saved, nil
			}}
			h := New(service.New(students, profiles, store, nil, nil))
			_, err := h.ApplySwipe(t.Context(), &matchv1.ApplySwipeRequest{ViewerId: discoveryViewer, TargetUserId: tt.target, Decision: tt.decision})
			if status.Code(err) != tt.want || called != tt.wantCall {
				t.Fatalf("ApplySwipe error = %v, wrote = %v", err, called)
			}
		})
	}
}

func TestIncomingCursorAdvancesPastHiddenProfile(t *testing.T) {
	const hidden = "f48b72dd-f191-4d2a-abb8-13213955e998"
	const hiddenSwipe = "a0cbfd1c-62ed-49bc-acc6-a9cd6f8e674a"
	created := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	profiles := &discoveryProfilesStub{public: func(id string) (*profilev1.PublicProfile, error) {
		if id == hidden {
			return nil, status.Error(codes.NotFound, "hidden profile")
		}
		return &profilev1.PublicProfile{UserId: id, DisplayName: "Анна"}, nil
	}}
	store := swipeStoreStub{incoming: func(viewer string, before *time.Time, id string, limit int) ([]repo.IncomingLike, error) {
		if viewer != discoveryViewer || limit != 2 {
			t.Fatalf("unexpected incoming page request: %q, limit %d", viewer, limit)
		}
		if before == nil {
			return []repo.IncomingLike{{ID: hiddenSwipe, SenderID: hidden, CreatedAt: created}, {SenderID: swipeTarget, CreatedAt: created}}, nil
		}
		if !created.Equal(*before) || id != hiddenSwipe {
			t.Fatalf("unexpected cursor: %s, %q", before, id)
		}
		return []repo.IncomingLike{{SenderID: swipeTarget, CreatedAt: created}}, nil
	}}
	h := New(service.New(nil, profiles, store, nil, nil))
	page, err := h.ListIncomingLikes(t.Context(), &matchv1.ListIncomingLikesRequest{ViewerId: discoveryViewer, Limit: 1})
	if err != nil || len(page.GetItems()) != 0 || page.GetNextCursor() == "" {
		t.Fatalf("unexpected first page: %v, %v", page, err)
	}
	page, err = h.ListIncomingLikes(t.Context(), &matchv1.ListIncomingLikesRequest{ViewerId: discoveryViewer, Cursor: page.GetNextCursor(), Limit: 1})
	if err != nil || len(page.GetItems()) != 1 || page.GetItems()[0].GetSender().GetUserId() != swipeTarget || page.NextCursor != nil {
		t.Fatalf("unexpected next page: %v, %v", page, err)
	}
}
