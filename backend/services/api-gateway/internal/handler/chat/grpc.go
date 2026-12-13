package chat

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const chatRPCTimeout = 3 * time.Second

type grpcBackend struct {
	client   chatv1.ChatServiceClient
	profiles publicProfiles
}

type publicProfiles interface {
	GetPublicProfile(ctx context.Context, viewerID, profileUserID string) (profile.PublicProfile, error)
}

func NewGRPCHandler(client chatv1.ChatServiceClient, profiles publicProfiles) Handler {
	backend := grpcBackend{client: client, profiles: profiles}
	return Handler{Backend: backend, OpenEventChat: backend.openEventChat, streamClient: client}
}

func chatContext(ctx context.Context, userID string) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(ctx, chatRPCTimeout)
	return chatUserContext(ctx, userID), cancel
}

// chatUserContext supplies the authenticated user as trusted metadata to Chat.
func chatUserContext(ctx context.Context, userID string) context.Context {
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Set("x-user-id", userID)
	return metadata.NewOutgoingContext(ctx, md)
}

func (b grpcBackend) ListChats(ctx context.Context, userID string, query ListQuery) (Page, error) {
	rpcCtx, cancel := chatContext(ctx, userID)
	defer cancel()
	response, err := b.client.ListChats(rpcCtx, &chatv1.ListChatsRequest{
		Cursor: query.Pagination.Cursor, Limit: int32(query.Pagination.Limit), Q: query.Search,
	})
	if err != nil {
		return Page{}, err
	}
	if response == nil {
		return Page{}, status.Error(codes.Internal, "Chat returned no chat page")
	}
	page := Page{Items: make([]Chat, 0, len(response.GetItems())), NextCursor: response.NextCursor}
	for _, item := range response.GetItems() {
		chat, err := dialogFromGRPC(userID, item)
		if err != nil {
			return Page{}, err
		}
		if peer := item.GetParticipant(); peer != nil {
			if !strings.EqualFold(peer.GetUserId(), chat.Participant.UserID) || strings.TrimSpace(peer.GetDisplayName()) == "" {
				return Page{}, status.Error(codes.Internal, "Chat returned invalid participant data")
			}
			chat.Participant.DisplayName = peer.GetDisplayName()
			chat.Participant.AvatarURL = peer.AvatarUrl
		}
		page.Items = append(page.Items, chat)
	}
	return page, nil
}

func (b grpcBackend) GetChat(ctx context.Context, userID, chatID string) (Chat, error) {
	rpcCtx, cancel := chatContext(ctx, userID)
	defer cancel()
	response, err := b.client.GetChat(rpcCtx, &chatv1.GetChatRequest{ChatId: chatID})
	if err != nil {
		return Chat{}, err
	}
	return b.chatDetails(ctx, userID, response.GetChat())
}

// openEventChat is called after Event has authorized the organizer and membership.
func (b grpcBackend) openEventChat(ctx context.Context, authorID, eventID, studentID string) (Chat, bool, error) {
	rpcCtx, cancel := chatContext(ctx, authorID)
	defer cancel()
	response, err := b.client.CreateChat(rpcCtx, &chatv1.CreateChatRequest{
		FirstUserId: authorID, SecondUserId: studentID, EventId: &eventID,
	})
	if err != nil {
		return Chat{}, false, err
	}
	item := response.GetChat()
	if item == nil || response.GetChatId() != item.GetChatId() {
		return Chat{}, false, status.Error(codes.Unavailable, "Chat returned invalid creation details")
	}
	result, err := b.chatDetails(ctx, authorID, item)
	return result, response.GetCreated(), err
}

func dialogFromGRPC(userID string, item *chatv1.ChatDetails) (Chat, error) {
	members := item.GetMemberIds()
	if !httpinput.IsUUID(item.GetChatId()) || item.GetCreatedAt() == nil || !item.GetCreatedAt().IsValid() || len(members) != 2 {
		return Chat{}, status.Error(codes.Internal, "Chat returned invalid dialog details")
	}
	var peerID string
	switch {
	case strings.EqualFold(members[0], userID) && !strings.EqualFold(members[1], userID):
		peerID = members[1]
	case strings.EqualFold(members[1], userID) && !strings.EqualFold(members[0], userID):
		peerID = members[0]
	}
	if !httpinput.IsUUID(peerID) {
		return Chat{}, status.Error(codes.Internal, "Chat returned invalid dialog members")
	}

	result := Chat{
		Participant: httpdto.UserPreview{UserID: peerID, DisplayName: "Пользователь"},
		ChatID:      item.GetChatId(), CreatedAt: item.GetCreatedAt().AsTime(), MatchID: item.MatchId, EventID: item.GetEventId(),
		UnreadCount: item.GetUnreadCount(), PeerLastReadMessageID: item.PeerLastReadMessageId,
	}
	if last := item.GetLastMessage(); last != nil {
		if last.GetCreatedAt() == nil || !last.GetCreatedAt().IsValid() {
			return Chat{}, status.Error(codes.Internal, "Chat returned an invalid preview timestamp")
		}
		preview := last.GetText()
		if utf8.RuneCountInString(preview) > 250 {
			preview = string([]rune(preview)[:250])
		}
		result.LastMessage = &LastMessagePreview{
			MessageID: last.GetMessageId(), SenderUserID: last.GetSenderId(),
			Text: preview, SentAt: last.GetCreatedAt().AsTime(),
		}
	}
	return result, nil
}

// Single-dialog RPCs return only member IDs.
func (b grpcBackend) chatDetails(ctx context.Context, userID string, item *chatv1.ChatDetails) (Chat, error) {
	result, err := dialogFromGRPC(userID, item)
	if err != nil {
		return Chat{}, err
	}
	peerID := result.Participant.UserID
	person, err := b.profiles.GetPublicProfile(ctx, userID, peerID)
	switch status.Code(err) {
	case codes.OK:
		if !strings.EqualFold(person.UserID, peerID) || strings.TrimSpace(person.DisplayName) == "" {
			return Chat{}, status.Error(codes.Internal, "Profile returned invalid participant data")
		}
		result.Participant = httpdto.UserPreview{
			UserID: person.UserID, DisplayName: person.DisplayName,
			AvatarURL: person.AvatarURL, UniversityVerified: person.UniversityVerified,
		}
	case codes.NotFound, codes.PermissionDenied:
		return result, nil
	default:
		return Chat{}, status.Error(codes.Unavailable, "Participant profile is unavailable")
	}
	return result, nil
}

func (b grpcBackend) ListMessages(ctx context.Context, userID, chatID string, query MessageQuery) (MessagePage, error) {
	ctx, cancel := chatContext(ctx, userID)
	defer cancel()
	response, err := b.client.ListChatMessages(ctx, &chatv1.ListChatMessagesRequest{
		ChatId: chatID, Before: query.Before, After: query.After, Limit: int32(query.Limit),
	})
	if err != nil {
		return MessagePage{}, err
	}
	if response == nil {
		return MessagePage{}, status.Error(codes.Internal, "Chat returned no message page")
	}
	page := MessagePage{Items: make([]Message, 0, len(response.GetItems())), NextCursor: response.NextCursor, SyncCursor: response.GetSyncCursor()}
	for _, item := range response.GetItems() {
		if item == nil || item.GetCreatedAt() == nil || item.GetCreatedAt().CheckValid() != nil {
			return MessagePage{}, status.Error(codes.Internal, "Chat returned an invalid message")
		}
		page.Items = append(page.Items, Message{
			MessageID: item.GetMessageId(), ChatID: item.GetChatId(), SenderUserID: item.GetSenderId(),
			ClientMessageID: item.GetClientMessageId(), Text: item.GetText(), ReplyToID: item.ReplyToId,
			SentAt: item.GetCreatedAt().AsTime(),
		})
	}
	return page, nil
}
