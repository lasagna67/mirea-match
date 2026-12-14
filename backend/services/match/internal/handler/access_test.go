package handler

import (
	"context"
	"errors"
	"testing"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type accessStore struct {
	service.SwipeStore
	matched      bool
	err          error
	viewer, peer string
}

func (s *accessStore) HasActiveMatch(_ context.Context, viewer, peer string) (bool, error) {
	s.viewer, s.peer = viewer, peer
	return s.matched, s.err
}

func TestHasActiveMatch(t *testing.T) {
	const viewer = "de000000-0000-4000-8000-000000000001"
	const peer = "de000000-0000-4000-8000-000000000003"
	for _, tt := range []struct {
		name, viewer, peer string
		matched            bool
		err                error
		code               codes.Code
	}{
		{name: "matched", viewer: viewer, peer: peer, matched: true},
		{name: "not matched", viewer: viewer, peer: peer},
		{name: "missing viewer", peer: peer, code: codes.Unauthenticated},
		{name: "invalid peer", viewer: viewer, peer: "invalid", code: codes.InvalidArgument},
		{name: "store unavailable", viewer: viewer, peer: peer, err: errors.New("offline"), code: codes.Internal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &accessStore{matched: tt.matched, err: tt.err}
			h := New(service.New(nil, nil, store, nil, nil))
			response, err := h.HasActiveMatch(context.Background(), &matchv1.HasActiveMatchRequest{ViewerId: tt.viewer, ProfileUserId: tt.peer})
			if status.Code(err) != tt.code {
				t.Fatalf("code=%v want %v", status.Code(err), tt.code)
			}
			if tt.code == codes.OK {
				if response.GetMatched() != tt.matched || store.viewer != tt.viewer || store.peer != tt.peer {
					t.Fatalf("incorrect match check: %v", response)
				}
			}
		})
	}
}
