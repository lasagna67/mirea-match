package kafka

import (
	"context"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct{ client *kgo.Client }

func NewProducer(brokers []string) (*Producer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.RecordDeliveryTimeout(10*time.Second),
		kgo.ProduceRequestTimeout(5*time.Second),
		kgo.AllowIdempotentProduceCancellation(),
	)
	if err != nil {
		return nil, err
	}
	return &Producer{client: client}, nil
}

func (p *Producer) Publish(ctx context.Context, eventID string, payload []byte) error {
	return p.client.ProduceSync(ctx, newEventRecord(eventID, payload)).FirstErr()
}

func newEventRecord(eventID string, payload []byte) *kgo.Record {
	return &kgo.Record{Topic: "events", Key: []byte(eventID), Value: payload}
}

func (p *Producer) Close() { p.client.Close() }
