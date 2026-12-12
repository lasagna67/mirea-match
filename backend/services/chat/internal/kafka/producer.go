package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/twmb/franz-go/pkg/kgo"
)

const messagesTopic = "messages"

// MessageProducer publishes saved chat messages to the messages topic.
type MessageProducer interface {
	Publish(ctx context.Context, message dto.Message) error
}

type Producer struct {
	client  *kgo.Client
	initErr error
}

var _ MessageProducer = (*Producer)(nil)

func NewProducer(brokers []string) *Producer {
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	return &Producer{client: client, initErr: err}
}

func (p *Producer) Close() {
	if p.client != nil {
		p.client.Close()
	}
}

func (p *Producer) Publish(ctx context.Context, message dto.Message) error {
	if p.initErr != nil {
		return fmt.Errorf("create message producer: %w", p.initErr)
	}
	record, err := newMessageRecord(message)
	if err != nil {
		return fmt.Errorf("encode message event: %w", err)
	}
	if err := p.client.ProduceSync(ctx, record).FirstErr(); err != nil {
		return fmt.Errorf("publish message event: %w", err)
	}
	return nil
}

func newMessageRecord(message dto.Message) (*kgo.Record, error) {
	payload, err := json.Marshal(dto.MessageEvent{
		MessageID:       message.ID,
		ChatID:          message.ChatID,
		SenderID:        message.SenderID,
		ClientMessageID: message.ClientMessageID,
		ReplyToID:       message.ReplyToID,
		Text:            message.Text,
		CreatedAt:       message.CreatedAt,
	})
	if err != nil {
		return nil, err
	}
	return &kgo.Record{
		Topic: messagesTopic,
		Key:   []byte(message.ChatID),
		Value: payload,
	}, nil
}
