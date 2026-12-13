package match

import (
	"context"
	"time"

	matchv1 "github.com/lasagna67/mirea-match/backend/api/gen/match/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcDiscovery struct {
	client matchv1.MatchServiceClient
}

func NewGRPCHandler(client matchv1.MatchServiceClient) Handler {
	return Handler{Discovery: grpcDiscovery{client: client}}
}

func (b grpcDiscovery) ListDiscovery(ctx context.Context, userID string, query DiscoveryQuery) (DiscoveryPage, error) {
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
