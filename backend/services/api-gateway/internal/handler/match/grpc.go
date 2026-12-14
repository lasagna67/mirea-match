package match

import (
	"context"
	"time"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcMatch struct {
	client matchv1.MatchServiceClient
}

func NewGRPCHandler(client matchv1.MatchServiceClient) Handler {
	backend := grpcMatch{client: client}
	return Handler{Backend: backend}
}

func (b grpcMatch) ListDiscovery(ctx context.Context, userID string, query DiscoveryQuery) (DiscoveryPage, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	courses := make([]int32, len(query.Courses))
	for i, course := range query.Courses {
		courses[i] = int32(course)
	}
	response, err := b.client.ListDiscoveryCandidates(ctx, &matchv1.ListDiscoveryCandidatesRequest{
		ViewerId: userID, Mode: query.Mode, EventId: query.EventID,
		Cursor: query.Pagination.Cursor, Limit: int32(query.Pagination.Limit),
		Institutes: query.Institutes, Courses: courses, TagIds: query.TagIDs, GoalIds: query.GoalIDs,
	})
	if err != nil {
		return DiscoveryPage{}, err
	}
	if response == nil {
		return DiscoveryPage{}, status.Error(codes.Internal, "Match returned no discovery page")
	}
	page := DiscoveryPage{Items: make([]ProfileCard, 0, len(response.GetItems())), NextCursor: response.NextCursor}
	for _, item := range response.GetItems() {
		if item == nil {
			return DiscoveryPage{}, status.Error(codes.Internal, "Match returned an invalid discovery card")
		}
		page.Items = append(page.Items, ProfileCard{
			UserPreview: UserPreview{UserID: item.GetUserId(), DisplayName: item.GetDisplayName(), AvatarURL: item.AvatarUrl},
			Institute:   item.GetInstitute(), Course: int(item.GetCourse()), Bio: item.Bio,
			Tags: discoveryTerms(item.GetTags()), Goals: discoveryTerms(item.GetGoals()),
		})
	}
	return page, nil
}

func discoveryTerms(terms []*profilev1.CatalogTerm) []httpdto.CatalogTerm {
	items := make([]httpdto.CatalogTerm, 0, len(terms))
	for _, term := range terms {
		if term != nil {
			items = append(items, httpdto.CatalogTerm{
				ID: term.GetId(), Title: term.GetTitle(), Scope: term.GetScope(), EventID: term.GetEventId(), Origin: term.GetOrigin(), Type: term.GetTagType(),
			})
		}
	}
	return items
}

func (b grpcMatch) ApplySwipe(ctx context.Context, userID, targetUserID, decision string) (*Match, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := b.client.ApplySwipe(ctx, &matchv1.ApplySwipeRequest{ViewerId: userID, TargetUserId: targetUserID, Decision: decision})
	if err != nil {
		return nil, err
	}
	if response == nil {
		return nil, status.Error(codes.Internal, "Match returned no swipe result")
	}
	if response.GetMatch() == nil {
		return nil, nil
	}
	item, err := fromGRPCMatch(response.GetMatch())
	return &item, err
}

func (b grpcMatch) ListConfirmedMatches(ctx context.Context, userID string, pagination Pagination) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := b.client.ListConfirmedMatches(ctx, &matchv1.ListConfirmedMatchesRequest{
		ViewerId: userID, Cursor: pagination.Cursor, Limit: int32(pagination.Limit),
	})
	if err != nil {
		return Page{}, err
	}
	if response == nil {
		return Page{}, status.Error(codes.Internal, "Match returned no confirmed matches page")
	}
	page := Page{Items: make([]Match, 0, len(response.GetItems())), NextCursor: response.NextCursor}
	for _, raw := range response.GetItems() {
		item, err := fromGRPCMatch(raw)
		if err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

func (b grpcMatch) GetMatch(ctx context.Context, userID, matchID string) (Match, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := b.client.GetMatch(ctx, &matchv1.GetMatchRequest{ViewerId: userID, MatchId: matchID})
	if err != nil {
		return Match{}, err
	}
	return fromGRPCMatch(response.GetMatch())
}

func fromGRPCMatch(item *matchv1.Match) (Match, error) {
	peer := item.GetParticipant()
	if peer == nil || !item.GetMatchedAt().IsValid() {
		return Match{}, status.Error(codes.Internal, "Match returned an invalid item")
	}
	return Match{
		MatchID: item.GetMatchId(), Participant: UserPreview{UserID: peer.GetUserId(), DisplayName: peer.GetDisplayName(), AvatarURL: peer.AvatarUrl},
		Status: item.GetStatus(), ChatStatus: item.ChatStatus, ChatID: item.ChatId, MatchedAt: item.GetMatchedAt().AsTime(),
	}, nil
}

func (b grpcMatch) ListIncomingLikes(ctx context.Context, userID string, pagination Pagination) (IncomingLikePage, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := b.client.ListIncomingLikes(ctx, &matchv1.ListIncomingLikesRequest{
		ViewerId: userID, Cursor: pagination.Cursor, Limit: int32(pagination.Limit),
	})
	if err != nil {
		return IncomingLikePage{}, err
	}
	if response == nil {
		return IncomingLikePage{}, status.Error(codes.Internal, "Match returned no incoming likes page")
	}
	page := IncomingLikePage{Items: make([]IncomingLike, 0, len(response.GetItems())), NextCursor: response.NextCursor}
	for _, item := range response.GetItems() {
		sender := item.GetSender()
		createdAt := item.GetCreatedAt()
		if sender == nil || !createdAt.IsValid() {
			return IncomingLikePage{}, status.Error(codes.Internal, "Match returned an invalid incoming like")
		}
		page.Items = append(page.Items, IncomingLike{
			Sender:    UserPreview{UserID: sender.GetUserId(), DisplayName: sender.GetDisplayName(), AvatarURL: sender.AvatarUrl},
			CreatedAt: createdAt.AsTime(),
		})
	}
	return page, nil
}
