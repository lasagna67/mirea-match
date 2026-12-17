package event

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (b grpcBackend) GetEvent(ctx context.Context, userID, eventID string) (Detail, error) {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	result, err := b.client.GetEvent(ctx, &eventv1.GetEventRequest{UserId: userID, EventId: eventID})
	if err != nil {
		return Detail{}, err
	}
	return fromGRPCDetail(result.GetEvent()), nil
}

func (b grpcBackend) CreateEvent(ctx context.Context, authorID string, input CreateInput) (Detail, error) {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	request := &eventv1.CreateEventRequest{
		AuthorId: authorID, Title: input.Title, Description: input.Description,
		Date: input.Date, IdempotencyKey: input.IdempotencyKey,
		AuthorRoles: middleware.Roles(ctx),
	}
	if input.TagIDs != nil {
		request.Tags = &eventv1.EventTagIDs{Ids: *input.TagIDs}
	}
	result, err := b.client.CreateEvent(ctx, request)
	if err != nil {
		return Detail{}, err
	}
	return fromGRPCDetail(result.GetEvent()), nil
}

func (b grpcBackend) UpdateEvent(ctx context.Context, authorID, eventID string, input UpdateInput) (Detail, error) {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	request := &eventv1.UpdateEventRequest{
		AuthorId: authorID, EventId: eventID, Title: input.Title, Description: input.Description, Date: input.Date,
		AuthorRoles: middleware.Roles(ctx),
	}
	if input.TagIDs != nil {
		request.Tags = &eventv1.EventTagIDs{Ids: *input.TagIDs}
	}
	result, err := b.client.UpdateEvent(ctx, request)
	if err != nil {
		return Detail{}, err
	}
	return fromGRPCDetail(result.GetEvent()), nil
}

func (b grpcBackend) ListEventMembers(ctx context.Context, userID, eventID string, pagination httpinput.Pagination) (MemberPage, error) {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	result, err := b.client.ListEventMembers(ctx, &eventv1.ListEventMembersRequest{
		UserId: userID, EventId: eventID, Cursor: pagination.Cursor, Limit: int32(pagination.Limit),
	})
	if err != nil {
		return MemberPage{}, err
	}
	if result == nil {
		return MemberPage{}, status.Error(codes.Internal, "Event returned no member page")
	}
	page := MemberPage{Items: make([]Member, 0, len(result.Items)), NextCursor: result.NextCursor}
	for _, member := range result.Items {
		joined := member.GetJoinedAt()
		if err := joined.CheckValid(); err != nil {
			return MemberPage{}, status.Error(codes.Internal, "Event returned an invalid joined_at timestamp")
		}
		page.Items = append(page.Items, Member{User: fromGRPCPreview(member.GetUser()), JoinedAt: joined.AsTime()})
	}
	return page, nil
}

func (b grpcBackend) JoinEvent(ctx context.Context, userID, eventID string) error {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	_, err := b.client.JoinEvent(ctx, &eventv1.JoinEventRequest{UserRoles: middleware.Roles(ctx), UserId: userID, EventId: eventID})
	return err
}

func (b grpcBackend) LeaveEvent(ctx context.Context, userID, eventID string) error {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	_, err := b.client.LeaveEvent(ctx, &eventv1.LeaveEventRequest{UserRoles: middleware.Roles(ctx), UserId: userID, EventId: eventID})
	return err
}

func (b grpcBackend) RejectEventMember(ctx context.Context, authorID, eventID, studentID string) error {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	_, err := b.client.RejectEventMember(ctx, &eventv1.RejectEventMemberRequest{
		AuthorId: authorID, EventId: eventID, StudentId: studentID, AuthorRoles: middleware.Roles(ctx),
	})
	return err
}

func fromGRPCDetail(detail *eventv1.EventDetail) Detail {
	return Detail{
		Card: fromGRPCCard(detail.GetCard()), Description: detail.GetDescription(), Rejected: detail.GetRejected(),
	}
}

func (b grpcBackend) DeleteEvent(ctx context.Context, authorID, eventID string) error {
	ctx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	_, err := b.client.DeleteEvent(ctx, &eventv1.DeleteEventRequest{
		AuthorId: authorID, EventId: eventID, AuthorRoles: middleware.Roles(ctx),
	})
	return err
}
