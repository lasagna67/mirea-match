package handler

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *EventServer) JoinEvent(ctx context.Context, req *eventv1.JoinEventRequest) (*eventv1.JoinEventResponse, error) {
	if err := s.events.JoinEvent(ctx, req.GetUserId(), req.GetEventId()); err != nil {
		return nil, s.eventError(ctx, "join event", err)
	}
	return &eventv1.JoinEventResponse{}, nil
}

func (s *EventServer) LeaveEvent(ctx context.Context, req *eventv1.LeaveEventRequest) (*eventv1.LeaveEventResponse, error) {
	if err := s.events.LeaveEvent(ctx, req.GetUserId(), req.GetEventId()); err != nil {
		return nil, s.eventError(ctx, "leave event", err)
	}
	return &eventv1.LeaveEventResponse{}, nil
}

func (s *EventServer) ListEventMembers(ctx context.Context, req *eventv1.ListEventMembersRequest) (*eventv1.ListEventMembersResponse, error) {
	page, err := s.events.ListEventMembers(ctx, req.GetUserId(), req.GetEventId(), req.GetCursor(), int(req.GetLimit()))
	if err != nil {
		return nil, s.eventError(ctx, "list event members", err)
	}
	result := &eventv1.ListEventMembersResponse{
		Items: make([]*eventv1.EventMember, 0, len(page.Items)), NextCursor: page.NextCursor,
	}
	for _, member := range page.Items {
		result.Items = append(result.Items, &eventv1.EventMember{
			User: &eventv1.UserPreview{
				UserId: member.UserID, DisplayName: member.Profile.DisplayName,
				AvatarUrl: member.Profile.AvatarURL, UniversityVerified: member.Profile.UniversityVerified,
			},
			JoinedAt: timestamppb.New(member.JoinedAt),
		})
	}
	return result, nil
}

func (s *EventServer) CheckEventMemberChat(ctx context.Context, req *eventv1.CheckEventMemberChatRequest) (*eventv1.CheckEventMemberChatResponse, error) {
	actor := service.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	if err := s.events.CheckMemberChat(ctx, actor, req.GetEventId(), req.GetStudentId()); err != nil {
		return nil, s.eventError(ctx, "check event member chat access", err)
	}
	return &eventv1.CheckEventMemberChatResponse{}, nil
}
