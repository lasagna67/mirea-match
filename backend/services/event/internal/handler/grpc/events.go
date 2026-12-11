package grpc

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
)

func (s *Handler) ListEvents(ctx context.Context, req *eventv1.ListEventsRequest) (*eventv1.ListEventsResponse, error) {
	input, err := toListRequest(req)
	if err != nil {
		return nil, err
	}
	page, err := s.events.ListEvents(ctx, input)
	if err != nil {
		return nil, s.eventError(ctx, "list events", err)
	}
	return toEventList(page), nil
}

func (s *Handler) GetEvent(ctx context.Context, req *eventv1.GetEventRequest) (*eventv1.GetEventResponse, error) {
	detail, err := s.events.GetEvent(ctx, req.GetUserId(), req.GetEventId())
	if err != nil {
		return nil, s.eventError(ctx, "get event", err)
	}
	return &eventv1.GetEventResponse{Event: toEventDetail(detail)}, nil
}
