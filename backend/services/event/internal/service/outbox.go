package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

type OutboxStore interface {
	ClaimEvent(context.Context) (domain.OutboxRecord, bool, error)
	MarkPublished(context.Context, domain.OutboxRecord) error
}

type EventPublisher interface {
	Publish(context.Context, string, []byte) error
}

type OutboxWorker struct {
	Store     OutboxStore
	Publisher EventPublisher
	Log       *slog.Logger
}

func (w OutboxWorker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		workCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		found, err := w.publishNext(workCtx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			w.Log.ErrorContext(ctx, "publish event outbox", "error", err)
		}
		if found && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// A crash between the Kafka acknowledgement and MarkPublished can replay the same event_id.
func (w OutboxWorker) publishNext(ctx context.Context) (bool, error) {
	record, found, err := w.Store.ClaimEvent(ctx)
	if err != nil || !found {
		return false, err
	}
	if err := w.Publisher.Publish(ctx, record.EventID, record.Payload); err != nil {
		return true, fmt.Errorf("event %s attempt %d: %w", record.EventID, record.Attempt, err)
	}
	return true, w.Store.MarkPublished(ctx, record)
}
