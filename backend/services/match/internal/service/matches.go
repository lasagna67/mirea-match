package service

import (
	"context"
	"strings"
	"time"

	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/match/internal/repo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Match) ListConfirmedMatches(ctx context.Context, viewerID, cursor string, limit int32) ([]*matchv1.Match, *string, error) {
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
	rows, err := s.swipes.ListConfirmed(ctx, viewerID, before, beforeID, int(limit)+1)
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
	items := make([]*matchv1.Match, 0, len(rows))
	for _, row := range rows {
		item, err := s.describeMatch(ctx, viewerID, row)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, item)
	}
	return items, next, nil
}

func (s *Match) GetMatch(ctx context.Context, viewerID, matchID string) (*matchv1.Match, error) {
	if !validID(viewerID) || !validID(matchID) {
		return nil, ErrInvalidUserID
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	m, err := s.swipes.GetMatch(ctx, viewerID, matchID)
	if err != nil {
		return nil, err
	}
	return s.describeMatch(ctx, viewerID, m)
}

func (s *Match) describeMatch(ctx context.Context, viewerID string, m repo.Match) (*matchv1.Match, error) {
	peer := m.ReceiverID
	if strings.EqualFold(viewerID, peer) {
		peer = m.SenderID
	}
	profile, err := s.publicProfile(ctx, viewerID, peer)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		profile = &profilev1.PublicProfile{UserId: peer, DisplayName: "Пользователь"}
	}
	return s.matchWithChat(ctx, viewerID, m, profile)
}

func (s *Match) matchWithChat(ctx context.Context, viewerID string, m repo.Match, profile *profilev1.PublicProfile) (*matchv1.Match, error) {
	item := &matchv1.Match{
		MatchId:     m.ID,
		Participant: &profilev1.BatchPublicProfile{UserId: profile.GetUserId(), DisplayName: profile.GetDisplayName(), AvatarUrl: profile.AvatarUrl},
		Status:      m.Status,
		MatchedAt:   timestamppb.New(m.CreatedAt),
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Set("x-user-id", viewerID)
	chat, err := s.chats.GetMatchChat(metadata.NewOutgoingContext(ctx, md), &chatv1.GetMatchChatRequest{MatchId: m.ID})
	if err != nil {
		return nil, status.Error(codes.Unavailable, "match chat status is unavailable")
	}
	if chat == nil || (chat.ChatId != nil && !validID(chat.GetChatId())) {
		return nil, status.Error(codes.Unavailable, "Chat returned an invalid match chat status")
	}
	chatStatus := "PENDING"
	if chat.ChatId != nil {
		chatStatus = "READY"
	}
	item.ChatStatus = chatStatus
	item.ChatId = chat.ChatId
	return item, nil
}

// HasActiveMatch checks access without fetching either user's profile.
func (s *Match) HasActiveMatch(ctx context.Context, viewerID, profileUserID string) (bool, error) {
	if !validID(viewerID) || !validID(profileUserID) {
		return false, ErrInvalidUserID
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.swipes.HasActiveMatch(ctx, viewerID, profileUserID)
}
