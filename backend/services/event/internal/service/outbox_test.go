package service

import (
	"context"
	"errors"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

type outboxStub struct {
	record    domain.OutboxRecord
	published bool
	failure   error
}

func (s *outboxStub) ClaimEvent(context.Context) (domain.OutboxRecord, bool, error) {
	return s.record, !s.published, nil
}

func (s *outboxStub) MarkPublished(_ context.Context, record domain.OutboxRecord) error {
	if record.ID != s.record.ID {
		return errors.New("wrong record")
	}
	s.published = true
	return nil
}

func (s *outboxStub) Publish(_ context.Context, key string, value []byte) error {
	if key != s.record.EventID || string(value) != string(s.record.Payload) {
		return errors.New("wrong Kafka key or payload")
	}
	return s.failure
}

func TestOutboxAcknowledgesOnlySuccessfulPublication(t *testing.T) {
	stub := &outboxStub{record: domain.OutboxRecord{ID: "row", EventID: "event", Payload: []byte("{}")}, failure: errors.New("broker unavailable")}
	worker := OutboxWorker{Store: stub, Publisher: stub}
	if _, err := worker.publishNext(t.Context()); !errors.Is(err, stub.failure) || stub.published {
		t.Fatalf("failed delivery: %v published=%v", err, stub.published)
	}
	stub.failure = nil
	if found, err := worker.publishNext(t.Context()); err != nil || !found || !stub.published {
		t.Fatalf("retry: %v published=%v", err, stub.published)
	}
	if found, err := worker.publishNext(t.Context()); err != nil || found {
		t.Fatalf("published record selected again: %v %v", found, err)
	}
}
