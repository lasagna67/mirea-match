package handler

import (
	"context"
	"errors"
	"log/slog"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type EventServer struct {
	eventv1.UnimplementedEventServiceServer
	events *service.EventService
	log    *slog.Logger
}

func NewEventServer(events *service.EventService, log *slog.Logger) *EventServer {
	return &EventServer{events: events, log: log}
}

func (s *EventServer) ListEvents(ctx context.Context, req *eventv1.ListEventsRequest) (*eventv1.ListEventsResponse, error) {
	var relation service.Relation
	switch req.GetRelation() {
	case eventv1.EventRelation_EVENT_RELATION_UNSPECIFIED:
	case eventv1.EventRelation_EVENT_RELATION_CREATED:
		relation = service.RelationCreated
	case eventv1.EventRelation_EVENT_RELATION_JOINED:
		relation = service.RelationJoined
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid relation")
	}
	page, err := s.events.ListEvents(ctx, service.ListRequest{
		UserID: req.GetUserId(), Relation: relation, TagIDs: req.GetTagIds(),
		DateFrom: req.GetDateFrom(), DateTo: req.GetDateTo(), Cursor: req.GetCursor(), Limit: int(req.GetLimit()),
	})
	if err != nil {
		return nil, s.eventError(ctx, "list events", err)
	}
	result := &eventv1.ListEventsResponse{Items: make([]*eventv1.EventCard, 0, len(page.Items)), NextCursor: page.NextCursor}
	for _, item := range page.Items {
		result.Items = append(result.Items, eventCard(item))
	}
	return result, nil
}

func (s *EventServer) GetEvent(ctx context.Context, req *eventv1.GetEventRequest) (*eventv1.GetEventResponse, error) {
	detail, err := s.events.GetEvent(ctx, req.GetUserId(), req.GetEventId())
	if err != nil {
		return nil, s.eventError(ctx, "get event", err)
	}
	return &eventv1.GetEventResponse{Event: eventDetail(detail)}, nil
}

func eventDetail(detail service.EventDetail) *eventv1.EventDetail {
	return &eventv1.EventDetail{Card: eventCard(detail.EventCard), Description: detail.Description}
}

func eventCard(item service.EventCard) *eventv1.EventCard {
	return &eventv1.EventCard{
		EventId: item.ID, Title: item.Title, Summary: item.Summary, Date: item.Date,
		Organizer:   &eventv1.UserPreview{UserId: item.AuthorID, DisplayName: item.AuthorName},
		MemberCount: item.MemberCount,
		Joined:      item.Joined,
	}
}

func (s *EventServer) eventError(ctx context.Context, operation string, err error) error {
	var invalid service.ValidationError
	switch {
	case errors.Is(err, service.ErrIdentityRequired):
		return status.Error(codes.Unauthenticated, "verified user ID is required")
	case errors.Is(err, service.ErrInvalidQuery):
		return status.Error(codes.InvalidArgument, "invalid event request")
	case errors.Is(err, service.ErrEventNotFound):
		return status.Error(codes.NotFound, "event not found")
	case errors.Is(err, service.ErrForbidden):
		return status.Error(codes.PermissionDenied, "event operation forbidden")
	case errors.Is(err, service.ErrConflict):
		return status.Error(codes.AlreadyExists, "idempotency key already used for a different payload")
	case errors.Is(err, service.ErrTagsUnavailable):
		return fieldError("tagId", err.Error())
	case errors.As(err, &invalid):
		return fieldError(invalid.Field, invalid.Error())
	case ctx.Err() != nil:
		return status.FromContextError(ctx.Err()).Err()
	default:
		s.log.ErrorContext(ctx, operation, "error", err)
		return status.Error(codes.Unavailable, "event service unavailable")
	}
}

func fieldError(field, message string) error {
	st := status.New(codes.InvalidArgument, message)
	withDetails, err := st.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: message}},
	})
	if err == nil {
		return withDetails.Err()
	}
	return st.Err()
}
