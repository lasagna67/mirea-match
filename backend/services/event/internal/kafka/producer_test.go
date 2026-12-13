package kafka

import (
	"context"
	"testing"
	"time"
)

func TestEventRecord(t *testing.T) {
	const payload = `{"type":"event.created","event_id":"event-1"}`
	record := newEventRecord("event-1", []byte(payload))
	if record.Topic != "events" || string(record.Key) != "event-1" || string(record.Value) != payload {
		t.Fatalf("unexpected Kafka record: %+v", record)
	}
}

func TestProducerCancellation(t *testing.T) {
	producer, err := NewProducer([]string{"127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if err := producer.Publish(ctx, "event-1", []byte("{}")); err == nil {
		t.Fatal("unreachable broker unexpectedly acknowledged the event")
	}
}
