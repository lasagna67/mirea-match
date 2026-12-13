package handler

import (
	"context"
	"errors"
	"strings"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Chat) CreateChat(ctx context.Context, req *pb.CreateChatRequest) (*pb.CreateChatResponse, error) {
	if h.dialogs == nil {
		return nil, status.Error(codes.Unavailable, "chat storage unavailable")
	}
	first := req.GetFirstUserId()
	chat, created, err := h.dialogs.CreateChat(ctx, dto.CreateChatInput{
		UserID:       strings.ToLower(first),
		FirstUserID:  first,
		SecondUserID: req.GetSecondUserId(),
		Type:         dto.ChatTypeDirect,
		EventID:      req.EventId,
	})
	if err != nil {
		return nil, dialogError(err)
	}
	return &pb.CreateChatResponse{ChatId: chat.ID, Created: created, Chat: chatDetails(chat)}, nil
}

func (h *Chat) GetChat(ctx context.Context, req *pb.GetChatRequest) (*pb.GetChatResponse, error) {
	userID, err := h.dialogViewer(ctx)
	if err != nil {
		return nil, err
	}
	chat, err := h.dialogs.GetChat(ctx, userID, req.GetChatId())
	if err != nil {
		return nil, dialogError(err)
	}
	return &pb.GetChatResponse{Chat: chatDetails(chat)}, nil
}

func (h *Chat) GetMatchChat(ctx context.Context, req *pb.GetMatchChatRequest) (*pb.GetMatchChatResponse, error) {
	userID, err := h.dialogViewer(ctx)
	if err != nil {
		return nil, err
	}
	id, err := h.dialogs.FindMatchChat(ctx, userID, req.GetMatchId())
	if err != nil {
		return nil, dialogError(err)
	}
	return &pb.GetMatchChatResponse{ChatId: id}, nil
}

func (h *Chat) ListChats(ctx context.Context, req *pb.ListChatsRequest) (*pb.ListChatsResponse, error) {
	userID, err := h.dialogViewer(ctx)
	if err != nil {
		return nil, err
	}
	chats, next, err := h.dialogs.ListChats(ctx, userID, req.GetCursor(), int(req.GetLimit()), req.GetQ())
	if err != nil {
		return nil, dialogError(err)
	}
	items := make([]*pb.ChatDetails, 0, len(chats))
	for _, chat := range chats {
		items = append(items, chatDetails(chat))
	}
	return &pb.ListChatsResponse{Items: items, NextCursor: next}, nil
}

func (h *Chat) ListChatMessages(ctx context.Context, req *pb.ListChatMessagesRequest) (*pb.ListChatMessagesResponse, error) {
	userID, err := h.dialogViewer(ctx)
	if err != nil {
		return nil, err
	}
	messages, next, syncCursor, err := h.dialogs.ListChatMessages(
		ctx, userID, req.GetChatId(), req.GetBefore(), req.GetAfter(), int(req.GetLimit()),
	)
	if err != nil {
		return nil, dialogError(err)
	}
	items := make([]*pb.Message, 0, len(messages))
	for _, message := range messages {
		items = append(items, &pb.Message{
			MessageId: message.ID, ChatId: message.ChatID, SenderId: message.SenderID,
			ClientMessageId: message.ClientMessageID, Text: message.Text, ReplyToId: message.ReplyToID,
			CreatedAt: timestamppb.New(message.CreatedAt),
		})
	}
	return &pb.ListChatMessagesResponse{Items: items, NextCursor: next, SyncCursor: syncCursor}, nil
}

func (h *Chat) dialogViewer(ctx context.Context) (string, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return "", err
	}
	if h.dialogs == nil {
		return "", status.Error(codes.Unavailable, "chat storage unavailable")
	}
	return userID, nil
}

func chatDetails(chat dto.ChatDetails) *pb.ChatDetails {
	result := &pb.ChatDetails{
		ChatId: chat.ID, Type: string(chat.Type), MemberIds: chat.MemberIDs,
		CreatedAt: timestamppb.New(chat.CreatedAt), MatchId: chat.MatchID, EventId: chat.EventID,
		UnreadCount: chat.UnreadCount, PeerLastReadMessageId: chat.PeerLastReadMessageID,
	}
	if peer := chat.Participant; peer != nil {
		result.Participant = &pb.ChatParticipant{UserId: peer.UserID, DisplayName: peer.DisplayName, AvatarUrl: peer.AvatarURL}
	}
	if last := chat.LastMessage; last != nil {
		result.LastMessage = &pb.ChatMessagePreview{
			MessageId: last.ID, SenderId: last.SenderID, Text: last.Text, CreatedAt: timestamppb.New(last.CreatedAt),
		}
	}
	return result
}

func dialogError(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidDialogRequest):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrChatNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Unavailable, "chat storage unavailable")
	}
}
