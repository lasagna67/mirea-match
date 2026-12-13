package match

import (
	"context"
	"time"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcMatch struct {
	client matchv1.MatchServiceClient
}

func NewGRPCHandler(client matchv1.MatchServiceClient) Handler {
	backend := grpcMatch{client: client}
	return Handler{Discovery: backend, Swipes: backend}
}

func (b grpcMatch) ListDiscovery(ctx context.Context, userID string, query DiscoveryQuery) (DiscoveryPage, error) {
	if len(query.Institutes)+len(query.Courses)+len(query.TagIDs)+len(query.GoalIDs) > 0 {
		return DiscoveryPage{}, status.Error(codes.Unavailable, "Discovery filters are unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := b.client.ListDiscoveryCandidates(ctx, &matchv1.ListDiscoveryCandidatesRequest{
		ViewerId: userID, Mode: query.Mode, EventId: query.EventID,
		Cursor: query.Pagination.Cursor, Limit: int32(query.Pagination.Limit),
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
		})
	}
	return page, nil
}

func (b grpcMatch) ApplySwipe(ctx context.Context, userID, targetUserID, decision string) (*Match, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := b.client.ApplySwipe(ctx, &matchv1.ApplySwipeRequest{ViewerId: userID, TargetUserId: targetUserID, Decision: decision})
	return nil, err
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
