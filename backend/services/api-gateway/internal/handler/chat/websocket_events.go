package chat

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"

	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
)

func decodeChatCommand(data []byte) (string, *chatv1.ConnectRequest) {
	fields, err := httpinput.DecodeJSONObject(bytes.NewReader(data), nil)
	if err != nil {
		return "", nil
	}
	requestID := socketString(fields["request_id"])
	if requestID == "" || len(fields) != 3 {
		return requestID, nil
	}
	payload, err := httpinput.DecodeJSONObject(bytes.NewReader(fields["payload"]), nil)
	if err != nil {
		return requestID, nil
	}
	chatID := socketString(payload["chatId"])
	if !httpinput.IsUUID(chatID) {
		return requestID, nil
	}
	command := &chatv1.ConnectRequest{RequestId: requestID}
	kind := socketString(fields["type"])
	switch kind {
	case "message.send":
		message := socketSendMessage(payload, chatID)
		if message == nil {
			return requestID, nil
		}
		command.Event = &chatv1.ConnectRequest_SendMessage{SendMessage: message}
	case "message.read":
		messageID := socketString(payload["lastReadMessageId"])
		if len(payload) != 2 || !httpinput.IsUUID(messageID) {
			return requestID, nil
		}
		command.Event = &chatv1.ConnectRequest_ReadMessage{ReadMessage: &chatv1.ReadMessage{ChatId: chatID, LastReadMessageId: messageID}}
	case "typing.start", "typing.stop":
		if len(payload) != 1 {
			return requestID, nil
		}
		typing := &chatv1.TypingCommand{ChatId: chatID}
		if kind == "typing.start" {
			command.Event = &chatv1.ConnectRequest_TypingStart{TypingStart: typing}
		} else {
			command.Event = &chatv1.ConnectRequest_TypingStop{TypingStop: typing}
		}
	default:
		return requestID, nil
	}
	return requestID, command
}

func socketString(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return value
}

func socketSendMessage(payload map[string]json.RawMessage, chatID string) *chatv1.SendMessage {
	clientID := socketString(payload["client_message_id"])
	text := socketString(payload["text"])
	if !httpinput.IsUUID(clientID) || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > 1000 {
		return nil
	}
	message := &chatv1.SendMessage{ChatId: chatID, ClientMessageId: clientID, Text: text}
	fieldCount := 3
	if raw, exists := payload["replyToId"]; exists {
		replyID := socketString(raw)
		if !httpinput.IsUUID(replyID) {
			return nil
		}
		message.ReplyToId = &replyID
		fieldCount++
	}
	if len(payload) != fieldCount {
		return nil
	}
	return message
}

func socketError(requestID, diagnosticID, code, message string, fields []*chatv1.ErrorField) socketEvent {
	details := socketErrorDetails{Code: code, Message: message, RequestID: diagnosticID}
	for _, field := range fields {
		if field != nil {
			details.Fields = append(details.Fields, socketErrorField{Field: field.GetField(), Code: field.GetCode(), Message: field.Message})
		}
	}
	return socketEvent{Type: "error", RequestID: requestID, Payload: socketErrorPayload{Error: details}}
}

func eventFromChat(response *chatv1.ConnectResponse, diagnosticID string) (socketEvent, bool) {
	switch event := response.GetEvent().(type) {
	case *chatv1.ConnectResponse_MessageAck:
		if response.GetRequestId() != "" {
			return socketMessageEvent("message.ack", response.GetRequestId(), event.MessageAck)
		}
	case *chatv1.ConnectResponse_MessageNew:
		return socketMessageEvent("message.new", "", event.MessageNew)
	case *chatv1.ConnectResponse_MessageRead:
		read := event.MessageRead
		if httpinput.IsUUID(read.GetChatId()) && httpinput.IsUUID(read.GetUserId()) &&
			httpinput.IsUUID(read.GetLastReadMessageId()) && read.GetUpdatedAt().IsValid() {
			return socketEvent{Type: "message.read", Payload: socketRead{
				ChatID: read.GetChatId(), UserID: read.GetUserId(), LastReadMessageID: read.GetLastReadMessageId(),
				UpdatedAt: read.GetUpdatedAt().AsTime(),
			}}, true
		}
	case *chatv1.ConnectResponse_TypingStart:
		return socketTypingEvent("typing.start", event.TypingStart)
	case *chatv1.ConnectResponse_TypingStop:
		return socketTypingEvent("typing.stop", event.TypingStop)
	case *chatv1.ConnectResponse_ChatCreated:
		return socketChatLifecycleEvent("chat.created", event.ChatCreated.GetChatId())
	case *chatv1.ConnectResponse_ChatDeleted:
		return socketChatLifecycleEvent("chat.deleted", event.ChatDeleted.GetChatId())
	case *chatv1.ConnectResponse_Error:
		failure := event.Error
		if failure.GetCode() != "" && failure.GetMessage() != "" {
			return socketError(response.GetRequestId(), diagnosticID, failure.GetCode(), failure.GetMessage(), failure.GetFields()), true
		}
	}
	return socketEvent{}, false
}

func socketChatLifecycleEvent(kind, chatID string) (socketEvent, bool) {
	if !httpinput.IsUUID(chatID) {
		return socketEvent{}, false
	}
	return socketEvent{Type: kind, Payload: socketChatLifecycle{ChatID: chatID}}, true
}

func socketMessageEvent(kind, requestID string, message *chatv1.Message) (socketEvent, bool) {
	if !message.GetCreatedAt().IsValid() || !httpinput.IsUUID(message.GetChatId()) || !httpinput.IsUUID(message.GetClientMessageId()) {
		return socketEvent{}, false
	}
	item := Message{
		MessageID: message.GetMessageId(), ChatID: message.GetChatId(), SenderUserID: message.GetSenderId(),
		ClientMessageID: message.GetClientMessageId(), Text: message.GetText(), ReplyToID: message.ReplyToId,
		SentAt: message.GetCreatedAt().AsTime(),
	}
	item, ok := item.forResponse(item.ChatID)
	if !ok {
		return socketEvent{}, false
	}
	return socketEvent{Type: kind, RequestID: requestID, Payload: socketMessage{
		ChatID: item.ChatID, MessageID: item.MessageID, SenderUserID: item.SenderUserID, ClientMessageID: item.ClientMessageID,
		Text: item.Text, SentAt: item.SentAt, ReplyToID: item.ReplyToID,
	}}, true
}

func socketTypingEvent(kind string, typing *chatv1.TypingNotification) (socketEvent, bool) {
	if !httpinput.IsUUID(typing.GetChatId()) || !httpinput.IsUUID(typing.GetUserId()) {
		return socketEvent{}, false
	}
	return socketEvent{Type: kind, Payload: socketTyping{ChatID: typing.GetChatId(), UserID: typing.GetUserId()}}, true
}
