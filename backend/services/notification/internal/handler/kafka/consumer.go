package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Inbox interface {
	Enqueue(context.Context, domain.IncomingEvent) (bool, error)
}

type Consumer struct {
	Brokers []string
	GroupID string
	Inbox   Inbox
	Log     *slog.Logger
}

// Restart from committed offsets after a fetch, database or commit failure.
func (c *Consumer) Run(ctx context.Context) {
	for ctx.Err() == nil {
		err := c.consume(ctx)
		if ctx.Err() != nil {
			return
		}
		c.Log.ErrorContext(ctx, "consume events", "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func (c *Consumer) consume(ctx context.Context) error {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(c.Brokers...),
		kgo.ConsumerGroup(c.GroupID),
		kgo.ConsumeTopics("events", "matches"),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return fmt.Errorf("create events consumer: %w", err)
	}
	defer client.CloseAllowingRebalance()
	for ctx.Err() == nil {
		fetches := client.PollRecords(ctx, 100)
		if err := fetches.Err(); err != nil {
			return fmt.Errorf("fetch events: %w", err)
		}
		batchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := c.ProcessBatch(batchCtx, fetches.Records(), client.CommitRecords)
		cancel()
		client.AllowRebalance()
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}

// An existing inbox entry is a successful replay. Never commit past a failed insert.
func (c *Consumer) ProcessBatch(ctx context.Context, records []*kgo.Record, commit func(context.Context, ...*kgo.Record) error) error {
	if len(records) == 0 {
		return nil
	}
	for _, record := range records {
		var event domain.IncomingEvent
		var valid bool
		switch record.Topic {
		case "events":
			event, valid = decodeEvent(record)
		case "matches":
			event, valid = decodeMatch(record)
		}
		if !valid {
			c.Log.WarnContext(ctx, "unsupported or invalid notification record", "topic", record.Topic, "partition", record.Partition, "offset", record.Offset)
			continue
		}
		if _, err := c.Inbox.Enqueue(ctx, event); err != nil {
			return fmt.Errorf("enqueue %s partition %d offset %d: %w", record.Topic, record.Partition, record.Offset, err)
		}
	}
	if err := commit(ctx, records...); err != nil {
		return fmt.Errorf("commit events: %w", err)
	}
	return nil
}
