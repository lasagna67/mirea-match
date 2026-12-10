package event

import (
	"context"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/proto/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MemberChatOpener interface {
	// OpenEventChat verifies the target's student role and opens or reuses the Chat conversation.
	OpenEventChat(ctx context.Context, authorID, eventID, studentID string) (result httpdto.Chat, created bool, err error)
}

type grpcMemberChat struct {
	client eventv1.EventServiceClient
	chat   MemberChatOpener
}

func (b grpcMemberChat) OpenMemberChat(ctx context.Context, authorID, eventID, studentID string) (httpdto.Chat, bool, error) {
	checkCtx, cancel := context.WithTimeout(ctx, eventRPCTimeout)
	defer cancel()
	_, err := b.client.CheckEventMemberChat(checkCtx, &eventv1.CheckEventMemberChatRequest{
		AuthorId: authorID, EventId: eventID, StudentId: studentID, AuthorRoles: middleware.Roles(ctx),
	})
	if err != nil {
		return httpdto.Chat{}, false, err
	}
	if b.chat == nil {
		return httpdto.Chat{}, false, status.Error(codes.Unavailable, "Event member chat opener unavailable")
	}
	return b.chat.OpenEventChat(ctx, authorID, eventID, studentID)
}
