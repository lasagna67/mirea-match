package kafka

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	client *kgo.Client
}

func NewProducer(brokers []string) (*Producer, error) {
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		return nil, err
	}
	return &Producer{client: client}, nil
}

func (p *Producer) Close() {
	p.client.Close()
}

func (p *Producer) Publish(ctx context.Context, matchID string, payload []byte) error {
	return p.client.ProduceSync(ctx, &kgo.Record{
		Topic:   "matches",
		Key:     []byte(matchID),
		Value:   payload,
		Headers: []kgo.RecordHeader{{Key: "event_type", Value: []byte("MATCH_CONFIRMED")}},
	}).FirstErr()
}
