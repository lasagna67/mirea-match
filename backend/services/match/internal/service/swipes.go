package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrInvalidUserID        = errors.New("invalid user ID")
	ErrSelfSwipe            = errors.New("cannot swipe on your own profile")
	ErrInvalidSwipeDecision = errors.New("invalid swipe decision")
	ErrCandidateNotFound    = errors.New("candidate not found")
	ErrSwipeConflict        = errors.New("swipe conflicts with an existing decision or match")
)

func (s *Match) ApplySwipe(ctx context.Context, viewerID, targetID, decision string) (*matchv1.Match, error) {
	if !validID(viewerID) || !validID(targetID) {
		return nil, ErrInvalidUserID
	}
	if strings.EqualFold(viewerID, targetID) {
		return nil, ErrSelfSwipe
	}
	if decision != "LIKE" && decision != "DISLIKE" {
		return nil, ErrInvalidSwipeDecision
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := s.requireCompleteProfile(ctx, viewerID); err != nil {
		return nil, err
	}
	students, err := s.students.ListStudentIds(ctx, &authv1.ListStudentIdsRequest{
		ViewerId: viewerID, CandidateId: targetID, Limit: 1,
	})
	if err != nil {
		return nil, err
	}
	if students == nil {
		return nil, status.Error(codes.Internal, "Auth returned no student page")
	}
	if len(students.GetUserIds()) == 0 {
		return nil, ErrCandidateNotFound
	}
	if len(students.GetUserIds()) != 1 || !strings.EqualFold(students.GetUserIds()[0], targetID) {
		return nil, status.Error(codes.Internal, "Auth returned an unexpected student")
	}
	profile, err := s.publicProfile(ctx, viewerID, targetID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, ErrCandidateNotFound
	}
	saved, matched, err := s.swipes.Apply(ctx, viewerID, targetID, decision)
	if err != nil {
		return nil, err
	}
	if !saved {
		return nil, ErrSwipeConflict
	}
	if matched == nil {
		return nil, nil
	}
	return s.matchWithChat(ctx, viewerID, *matched, profile)
}

func (s *Match) ListIncomingLikes(ctx context.Context, viewerID, cursor string, limit int32) ([]*matchv1.IncomingLike, *string, error) {
	if !validID(viewerID) {
		return nil, nil, ErrInvalidUserID
	}
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 {
		return nil, nil, ErrInvalidPage
	}
	before, beforeID, err := decodePageCursor(cursor)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.swipes.ListIncoming(ctx, viewerID, before, beforeID, int(limit)+1)
	if err != nil {
		return nil, nil, err
	}
	var next *string
	if len(rows) > int(limit) {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		cursor := encodePageCursor(last.CreatedAt, last.ID)
		next = &cursor
	}
	items := make([]*matchv1.IncomingLike, 0, len(rows))
	for _, row := range rows {
		profile, err := s.publicProfile(ctx, viewerID, row.SenderID)
		if err != nil {
			return nil, nil, err
		}
		if profile == nil {
			continue
		}
		items = append(items, &matchv1.IncomingLike{
			Sender:    &profilev1.BatchPublicProfile{UserId: profile.GetUserId(), DisplayName: profile.GetDisplayName(), AvatarUrl: profile.AvatarUrl},
			CreatedAt: timestamppb.New(row.CreatedAt),
		})
	}
	return items, next, nil
}

func encodePageCursor(createdAt time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(createdAt.UTC().Format(time.RFC3339Nano) + "/" + id))
}

func decodePageCursor(cursor string) (*time.Time, string, error) {
	if cursor == "" {
		return nil, "", nil
	}
	if len(cursor) > 128 || strings.ContainsAny(cursor, "\r\n") {
		return nil, "", ErrInvalidPage
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	stamp, id, found := strings.Cut(string(raw), "/")
	before, timeErr := time.Parse(time.RFC3339Nano, stamp)
	if err != nil || timeErr != nil || !found || before.IsZero() || !validID(id) {
		return nil, "", ErrInvalidPage
	}
	return &before, id, nil
}

func validID(value string) bool {
	var id pgtype.UUID
	return value != "" && id.Scan(value) == nil && strings.EqualFold(value, id.String())
}
