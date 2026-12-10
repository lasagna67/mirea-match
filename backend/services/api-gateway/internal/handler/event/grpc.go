package event

import (
	"context"
	"time"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const eventRPCTimeout = 3 * time.Second

type grpcBackend struct {
	client eventv1.EventServiceClient
}

func NewGRPCHandler(client eventv1.EventServiceClient, chat MemberChatOpener) Handler {
	return Handler{
		ListHandler: ListHandler{ListEvents: NewGRPCList(client)},
		Backend:     grpcBackend{client: client},
		MemberChat:  grpcMemberChat{client: client, chat: chat},
	}
}

func NewGRPCList(client eventv1.EventServiceClient) func(context.Context, ListQuery) (Page, error) {
	return func(ctx context.Context, query ListQuery) (Page, error) {
		ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
		defer cancel()

		request := &eventv1.ListEventsRequest{
			UserId:   query.UserID,
			TagIds:   query.TagIDs,
			DateFrom: query.DateFrom,
			DateTo:   query.DateTo,
			Cursor:   query.Cursor,
			Limit:    int32(query.Limit),
		}
		switch query.Relation {
		case "created":
			request.Relation = eventv1.EventRelation_EVENT_RELATION_CREATED
		case "joined":
			request.Relation = eventv1.EventRelation_EVENT_RELATION_JOINED
		}
		response, err := client.ListEvents(ctx, request)
		if err != nil {
			return Page{}, err
		}
		if response == nil {
			return Page{}, status.Error(codes.Internal, "Event returned no response")
		}
		page := Page{Items: make([]Card, 0, len(response.GetItems())), NextCursor: response.NextCursor}
		for _, item := range response.GetItems() {
			if item.GetOrganizer() == nil {
				return Page{}, status.Error(codes.Internal, "Event returned a card without an organizer")
			}
			page.Items = append(page.Items, fromGRPCCard(item))
		}
		return page, nil
	}
}

func fromGRPCCard(item *eventv1.EventCard) Card {
	card := Card{
		EventID:     item.GetEventId(),
		Title:       item.GetTitle(),
		Summary:     item.GetSummary(),
		Date:        item.GetDate(),
		Organizer:   fromGRPCPreview(item.GetOrganizer()),
		MemberCount: int(item.GetMemberCount()),
		Joined:      item.GetJoined(),
	}
	for _, preview := range item.GetMemberPreviews() {
		card.MemberPreviews = append(card.MemberPreviews, fromGRPCPreview(preview))
	}
	for _, tag := range item.GetTags() {
		var term Tag
		if tag != nil {
			term = Tag{ID: tag.GetId(), Title: tag.GetTitle(), Scope: tag.GetScope(), EventID: tag.EventId, Origin: tag.Origin}
		}
		card.Tags = append(card.Tags, term)
	}
	return card
}

func fromGRPCPreview(preview *eventv1.UserPreview) UserPreview {
	if preview == nil {
		return UserPreview{}
	}
	return UserPreview{
		UserID:             preview.GetUserId(),
		DisplayName:        preview.GetDisplayName(),
		AvatarURL:          preview.AvatarUrl,
		UniversityVerified: preview.UniversityVerified,
	}
}
