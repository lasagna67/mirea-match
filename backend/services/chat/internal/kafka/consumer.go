package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/twmb/franz-go/pkg/kgo"
)

const matchesTopic = "matches"

// MatchConsumer reads match events and creates a direct chat for each match.
type MatchConsumer interface {
	Run(ctx context.Context) error
}

type ChatCreator interface {
	CreateChat(ctx context.Context, input dto.CreateChatInput) (dto.ChatDetails, bool, error)
}

type Consumer struct {
	brokers []string
	groupID string
	chats   ChatCreator
}

var _ MatchConsumer = (*Consumer)(nil)

func NewConsumer(brokers []string, groupID string, chats ChatCreator) *Consumer {
	return &Consumer{brokers: brokers, groupID: groupID, chats: chats}
}

func (c *Consumer) Run(ctx context.Context) error {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(c.brokers...),
		kgo.ConsumerGroup(c.groupID),
		kgo.ConsumeTopics(matchesTopic),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return fmt.Errorf("create match consumer: %w", err)
	}
	defer client.CloseAllowingRebalance()

	for ctx.Err() == nil {
		fetches := client.PollRecords(ctx, 100)
		if ctx.Err() != nil {
			break
		}
		if err := fetches.Err(); err != nil {
			return fmt.Errorf("fetch match events: %w", err)
		}
		records := fetches.Records()
		for _, record := range records {
			if err := c.handleMatchEvent(ctx, record); err != nil {
				return fmt.Errorf("process match event at partition %d offset %d: %w", record.Partition, record.Offset, err)
			}
		}
		// Commit only after the batch succeeds so failed events can be replayed.
		if err := client.CommitRecords(ctx, records...); err != nil {
			return fmt.Errorf("commit match events: %w", err)
		}
		client.AllowRebalance()
	}
	return ctx.Err()
}

func (c *Consumer) handleMatchEvent(ctx context.Context, record *kgo.Record) error {
	// Older confirmation messages can lack a header. Ignore other event types.
	for _, header := range record.Headers {
		if header.Key == "event_type" && string(header.Value) != "MATCH_CONFIRMED" {
			return nil
		}
	}
	var event dto.MatchEvent
	if err := json.Unmarshal(record.Value, &event); err != nil {
		return fmt.Errorf("decode match event: %w", err)
	}
	if event.MatchID == "" || event.FirstUserID == "" || event.SecondUserID == "" {
		return errors.New("match event requires a match ID and both user IDs")
	}
	_, _, err := c.chats.CreateChat(ctx, dto.CreateChatInput{
		UserID:       strings.ToLower(event.FirstUserID),
		FirstUserID:  event.FirstUserID,
		SecondUserID: event.SecondUserID,
		Type:         dto.ChatTypeDirect,
		MatchID:      &event.MatchID,
	})
	return err
}
