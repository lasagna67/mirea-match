package grpc

import (
	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toListRequest(req *eventv1.ListEventsRequest) (service.ListRequest, error) {
	var relation service.Relation
	switch req.GetRelation() {
	case eventv1.EventRelation_EVENT_RELATION_UNSPECIFIED:
	case eventv1.EventRelation_EVENT_RELATION_CREATED:
		relation = service.RelationCreated
	case eventv1.EventRelation_EVENT_RELATION_JOINED:
		relation = service.RelationJoined
	default:
		return service.ListRequest{}, status.Error(codes.InvalidArgument, "invalid relation")
	}
	return service.ListRequest{
		UserID: req.GetUserId(), Relation: relation, TagIDs: req.GetTagIds(),
		DateFrom: req.GetDateFrom(), DateTo: req.GetDateTo(), Cursor: req.GetCursor(), Limit: int(req.GetLimit()),
	}, nil
}

func toEventList(page service.EventPage) *eventv1.ListEventsResponse {
	result := &eventv1.ListEventsResponse{Items: make([]*eventv1.EventCard, 0, len(page.Items)), NextCursor: page.NextCursor}
	for _, item := range page.Items {
		result.Items = append(result.Items, toEventCard(item))
	}
	return result
}

func toEventDetail(detail domain.EventDetail) *eventv1.EventDetail {
	return &eventv1.EventDetail{
		Card: toEventCard(detail.EventCard), Description: detail.Description, Rejected: detail.Rejected,
	}
}

func toEventCard(item domain.EventCard) *eventv1.EventCard {
	card := &eventv1.EventCard{
		EventId: item.ID, Title: item.Title, Summary: item.Summary, Date: item.Date,
		Organizer:   &eventv1.UserPreview{UserId: item.AuthorID, DisplayName: item.AuthorName},
		MemberCount: item.MemberCount,
		Joined:      item.Joined,
	}
	for _, tag := range item.Tags {
		origin := tag.Origin
		card.Tags = append(card.Tags, &eventv1.EventTag{Id: tag.ID, Title: tag.Title, Scope: tag.Scope, EventId: tag.EventID, Origin: &origin})
	}
	return card
}

func toMemberList(page service.MemberPage) *eventv1.ListEventMembersResponse {
	result := &eventv1.ListEventMembersResponse{
		Items: make([]*eventv1.EventMember, 0, len(page.Items)), NextCursor: page.NextCursor,
	}
	for _, member := range page.Items {
		result.Items = append(result.Items, &eventv1.EventMember{
			User: &eventv1.UserPreview{
				UserId:      member.UserID,
				DisplayName: member.Profile.DisplayName,
				AvatarUrl:   member.Profile.AvatarURL,
			},
			JoinedAt: timestamppb.New(member.JoinedAt),
		})
	}
	return result
}
