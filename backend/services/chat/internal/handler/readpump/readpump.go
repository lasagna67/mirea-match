package readpump

import (
	"context"
	"errors"
	"strings"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/hub"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Run receives commands and queues replies. The write pump owns stream.Send.
func Run(stream pb.ChatService_ConnectServer, h *hub.Hub, client *hub.Client, userID string, messages *service.Messages) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			return err
		}
		if req.GetRequestId() == "" {
			h.DeliverTo(client, errorEvent(req, "BAD_REQUEST", "Требуется request_id."))
			continue
		}
		if err := dispatch(stream.Context(), h, client, userID, messages, req); err != nil {
			code, message := commandError(err)
			h.DeliverTo(client, errorEvent(req, code, message))
		}
	}
}

func dispatch(ctx context.Context, h *hub.Hub, client *hub.Client, userID string, messages *service.Messages, req *pb.ConnectRequest) error {
	switch event := req.GetEvent().(type) {
	case *pb.ConnectRequest_SendMessage:
		return sendMessage(ctx, h, client, userID, messages, req)
	case *pb.ConnectRequest_ReadMessage:
		chatID := event.ReadMessage.GetChatId()
		messageID := event.ReadMessage.GetLastReadMessageId()
		updatedAt, recipients, err := messages.Read(ctx, chatID, userID, messageID)
		if err != nil || updatedAt.IsZero() {
			return err
		}
		broadcast(h, client, recipients, &pb.ConnectResponse{
			Event: &pb.ConnectResponse_MessageRead{MessageRead: &pb.ReadNotification{
				ChatId: strings.ToLower(chatID), LastReadMessageId: strings.ToLower(messageID),
				UserId: userID, UpdatedAt: timestamppb.New(updatedAt),
			}},
		})
		return nil
	case *pb.ConnectRequest_TypingStart:
		return notifyTyping(ctx, h, client, userID, messages, event.TypingStart.GetChatId(), true)
	case *pb.ConnectRequest_TypingStop:
		return notifyTyping(ctx, h, client, userID, messages, event.TypingStop.GetChatId(), false)
	default:
		return service.ErrInvalidCommand
	}
}

func sendMessage(ctx context.Context, h *hub.Hub, client *hub.Client, userID string, messages *service.Messages, req *pb.ConnectRequest) error {
	send := req.GetSendMessage()
	if send == nil {
		return service.ErrInvalidCommand
	}
	saved, recipients, err := messages.Send(ctx, dto.Message{
		ChatID: send.ChatId, SenderID: userID, ClientMessageID: send.ClientMessageId,
		Text: send.Text, ReplyToID: send.ReplyToId,
	})
	if err != nil {
		return err
	}
	event := &pb.Message{
		MessageId: saved.ID, ChatId: saved.ChatID, SenderId: saved.SenderID,
		ClientMessageId: saved.ClientMessageID, Text: saved.Text, ReplyToId: saved.ReplyToID,
		CreatedAt: timestamppb.New(saved.CreatedAt),
	}
	h.DeliverTo(client, &pb.ConnectResponse{
		RequestId: &req.RequestId, Event: &pb.ConnectResponse_MessageAck{MessageAck: event},
	})
	broadcast(h, client, recipients, &pb.ConnectResponse{
		Event: &pb.ConnectResponse_MessageNew{MessageNew: event},
	})
	return nil
}

func notifyTyping(ctx context.Context, h *hub.Hub, client *hub.Client, userID string, messages *service.Messages, chatID string, started bool) error {
	recipients, err := messages.TypingRecipients(ctx, chatID, userID)
	if err != nil {
		return err
	}
	notification := &pb.TypingNotification{ChatId: strings.ToLower(chatID), UserId: userID}
	response := &pb.ConnectResponse{Event: &pb.ConnectResponse_TypingStop{TypingStop: notification}}
	if started {
		response.Event = &pb.ConnectResponse_TypingStart{TypingStart: notification}
	}
	broadcast(h, client, recipients, response)
	return nil
}

func broadcast(h *hub.Hub, client *hub.Client, recipients []string, response *pb.ConnectResponse) {
	for _, recipient := range recipients {
		h.Deliver(recipient, response, client)
	}
}

func errorEvent(req *pb.ConnectRequest, code, message string) *pb.ConnectResponse {
	event := &pb.ConnectResponse{Event: &pb.ConnectResponse_Error{Error: &pb.EventError{Code: code, Message: message}}}
	if req.GetRequestId() != "" {
		event.RequestId = &req.RequestId
	}
	return event
}

func commandError(err error) (code, message string) {
	switch {
	case errors.Is(err, service.ErrInvalidMessage):
		return "BAD_REQUEST", "Некорректное сообщение."
	case errors.Is(err, service.ErrInvalidCommand):
		return "BAD_REQUEST", "Некорректная команда чата."
	case errors.Is(err, service.ErrChatNotFound), errors.Is(err, service.ErrReplyNotFound), errors.Is(err, service.ErrMessageNotFound):
		return "NOT_FOUND", "Чат или сообщение недоступны."
	case errors.Is(err, service.ErrMessageConflict):
		return "CONFLICT", "Идентификатор уже использован для другого сообщения."
	default:
		return "SERVICE_UNAVAILABLE", "Не удалось обработать команду чата."
	}
}
