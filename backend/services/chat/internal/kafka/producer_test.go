package kafka

import (
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
)

func TestNewMessageRecord(t *testing.T) {
	replyID := "previous-message"
	record, err := newMessageRecord(dto.Message{
		ID:              "message",
		ChatID:          "chat",
		SenderID:        "sender",
		ClientMessageID: "client-message",
		ReplyToID:       &replyID,
		Text:            "Hello",
		CreatedAt:       time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if record.Topic != "messages" || string(record.Key) != "chat" {
		t.Fatalf("unexpected topic %q or key %q", record.Topic, record.Key)
	}
	const want = `{"message_id":"message","chat_id":"chat","sender_id":"sender","client_message_id":"client-message","reply_to_id":"previous-message","text":"Hello","created_at":"2026-12-12T00:00:00Z"}`
	if string(record.Value) != want {
		t.Fatalf("unexpected event payload: %s", record.Value)
	}
}
