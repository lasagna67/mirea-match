package handler

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

func (s *EventServer) CreateEvent(ctx context.Context, req *eventv1.CreateEventRequest) (*eventv1.CreateEventResponse, error) {
	actor := service.Actor{ID: req.GetAuthorId(), Name: req.GetAuthorName(), Roles: req.GetAuthorRoles()}
	detail, err := s.events.CreateEvent(ctx, actor, service.CreateInput{
		Title: req.GetTitle(), Description: req.GetDescription(), Date: req.GetDate(),
		IdempotencyKey: req.IdempotencyKey, TagsPresent: req.GetTags() != nil,
	}, req.GetTags().GetIds())
	if err != nil {
		return nil, s.eventError(ctx, "create event", err)
	}
	return &eventv1.CreateEventResponse{Event: eventDetail(detail)}, nil
}

func (s *EventServer) UpdateEvent(ctx context.Context, req *eventv1.UpdateEventRequest) (*eventv1.UpdateEventResponse, error) {
	actor := service.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	detail, err := s.events.UpdateEvent(ctx, actor, req.GetEventId(), service.UpdateInput{
		Title: req.Title, Description: req.Description, Date: req.Date, TagsPresent: req.GetTags() != nil,
	}, req.GetTags().GetIds())
	if err != nil {
		return nil, s.eventError(ctx, "update event", err)
	}
	return &eventv1.UpdateEventResponse{Event: eventDetail(detail)}, nil
}
