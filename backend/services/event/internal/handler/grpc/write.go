package grpc

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

func (s *Handler) CreateEvent(ctx context.Context, req *eventv1.CreateEventRequest) (*eventv1.CreateEventResponse, error) {
	actor := domain.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	detail, err := s.events.CreateEvent(ctx, actor, service.CreateInput{
		EventDraft: domain.EventDraft{
			Title: req.GetTitle(), Description: req.GetDescription(),
			Date: req.GetDate(), TagIDs: fromEventTags(req.GetTags()),
		},
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, s.eventError(ctx, "create event", err)
	}
	return &eventv1.CreateEventResponse{Event: toEventDetail(detail)}, nil
}

func (s *Handler) UpdateEvent(ctx context.Context, req *eventv1.UpdateEventRequest) (*eventv1.UpdateEventResponse, error) {
	actor := domain.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	detail, err := s.events.UpdateEvent(ctx, actor, req.GetEventId(), domain.EventChanges{
		Title: req.Title, Description: req.Description, Date: req.Date, TagIDs: fromEventTags(req.GetTags()),
	})
	if err != nil {
		return nil, s.eventError(ctx, "update event", err)
	}
	return &eventv1.UpdateEventResponse{Event: toEventDetail(detail)}, nil
}

// Protobuf decodes an explicitly empty wrapper with a nil repeated field.
func fromEventTags(tags *eventv1.EventTagIDs) []string {
	if tags == nil {
		return nil
	}
	if len(tags.Ids) == 0 {
		return []string{}
	}
	return tags.Ids
}

func (s *Handler) DeleteEvent(ctx context.Context, req *eventv1.DeleteEventRequest) (*eventv1.DeleteEventResponse, error) {
	actor := domain.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	if err := s.events.DeleteEvent(ctx, actor, req.GetEventId()); err != nil {
		return nil, s.eventError(ctx, "delete event", err)
	}
	return &eventv1.DeleteEventResponse{}, nil
}
