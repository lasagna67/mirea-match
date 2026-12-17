package grpc

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func (s *Handler) JoinEvent(ctx context.Context, req *eventv1.JoinEventRequest) (*eventv1.JoinEventResponse, error) {
	if err := s.events.JoinEvent(ctx, domain.Actor{ID: req.GetUserId(), Roles: req.GetUserRoles()}, req.GetEventId()); err != nil {
		return nil, s.eventError(ctx, "join event", err)
	}
	return &eventv1.JoinEventResponse{}, nil
}

func (s *Handler) LeaveEvent(ctx context.Context, req *eventv1.LeaveEventRequest) (*eventv1.LeaveEventResponse, error) {
	if err := s.events.LeaveEvent(ctx, domain.Actor{ID: req.GetUserId(), Roles: req.GetUserRoles()}, req.GetEventId()); err != nil {
		return nil, s.eventError(ctx, "leave event", err)
	}
	return &eventv1.LeaveEventResponse{}, nil
}

func (s *Handler) RejectEventMember(ctx context.Context, req *eventv1.RejectEventMemberRequest) (*eventv1.RejectEventMemberResponse, error) {
	actor := domain.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	if err := s.events.RejectEventMember(ctx, actor, req.GetEventId(), req.GetStudentId()); err != nil {
		return nil, s.eventError(ctx, "reject event member", err)
	}
	return &eventv1.RejectEventMemberResponse{}, nil
}

func (s *Handler) ListEventMembers(ctx context.Context, req *eventv1.ListEventMembersRequest) (*eventv1.ListEventMembersResponse, error) {
	page, err := s.events.ListEventMembers(ctx, req.GetUserId(), req.GetEventId(), req.GetCursor(), int(req.GetLimit()))
	if err != nil {
		return nil, s.eventError(ctx, "list event members", err)
	}
	return toMemberList(page), nil
}

func (s *Handler) CheckEventMemberChat(ctx context.Context, req *eventv1.CheckEventMemberChatRequest) (*eventv1.CheckEventMemberChatResponse, error) {
	actor := domain.Actor{ID: req.GetAuthorId(), Roles: req.GetAuthorRoles()}
	if err := s.events.CheckMemberChat(ctx, actor, req.GetEventId(), req.GetStudentId()); err != nil {
		return nil, s.eventError(ctx, "check event member chat access", err)
	}
	return &eventv1.CheckEventMemberChatResponse{}, nil
}

func (s *Handler) CheckEventMembership(ctx context.Context, req *eventv1.CheckEventMembershipRequest) (*eventv1.CheckEventMembershipResponse, error) {
	joined, err := s.events.CheckMembership(ctx, req.GetUserId(), req.GetEventId())
	if err != nil {
		return nil, s.eventError(ctx, "check membership", err)
	}
	return &eventv1.CheckEventMembershipResponse{Joined: joined}, nil
}

func (s *Handler) ListEventCandidates(ctx context.Context, req *eventv1.ListEventCandidatesRequest) (*eventv1.ListEventCandidatesResponse, error) {
	ids, next, err := s.events.ListCandidates(ctx, req.GetUserId(), req.GetEventId(), req.GetCursor(), int(req.GetLimit()))
	if err != nil {
		return nil, s.eventError(ctx, "list candidates", err)
	}
	return &eventv1.ListEventCandidatesResponse{UserIds: ids, NextCursor: next}, nil
}
