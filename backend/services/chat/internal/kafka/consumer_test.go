package kafka

import (
	"context"
	"errors"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/twmb/franz-go/pkg/kgo"
)

type chatCreatorFunc func(context.Context, dto.CreateChatInput) (dto.ChatDetails, bool, error)

func (f chatCreatorFunc) CreateChat(ctx context.Context, input dto.CreateChatInput) (dto.ChatDetails, bool, error) {
	return f(ctx, input)
}

func TestCreateMatchChat(t *testing.T) {
	const first = "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA"
	const second = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	const match = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	createErr := errors.New("create failed")
	calls := 0
	consumer := NewConsumer(nil, "chat", chatCreatorFunc(func(_ context.Context, input dto.CreateChatInput) (dto.ChatDetails, bool, error) {
		calls++
		if input.UserID != "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" || input.FirstUserID != first ||
			input.SecondUserID != second || input.Type != dto.ChatTypeDirect || input.MatchID == nil || *input.MatchID != match {
			t.Fatalf("unexpected chat input: %+v", input)
		}
		return dto.ChatDetails{}, false, createErr
	}))

	payload := []byte(`{"match_id":"` + match + `","first_user_id":"` + first + `","second_user_id":"` + second + `"}`)
	if err := consumer.handleMatchEvent(t.Context(), &kgo.Record{Value: payload}); !errors.Is(err, createErr) {
		t.Fatalf("expected chat creation error, got %v", err)
	}
	if err := consumer.handleMatchEvent(t.Context(), &kgo.Record{Value: []byte(`{}`)}); err == nil {
		t.Fatal("expected incomplete match event to be rejected")
	}
	if calls != 1 {
		t.Fatalf("expected one chat creation call, got %d", calls)
	}
}

func TestOtherMatchEventDoesNotCreateChat(t *testing.T) {
	consumer := NewConsumer(nil, "chat", nil)
	if err := consumer.handleMatchEvent(t.Context(), &kgo.Record{
		Headers: []kgo.RecordHeader{{Key: "event_type", Value: []byte("OTHER_EVENT")}},
	}); err != nil {
		t.Fatal(err)
	}
}
