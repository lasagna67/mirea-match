package service

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/logger"
)

var (
	ErrInvalidMessage  = errors.New("invalid message")
	ErrInvalidCommand  = errors.New("invalid chat command")
	ErrChatNotFound    = errors.New("chat not found")
	ErrMessageNotFound = errors.New("message not found in chat")
	ErrReplyNotFound   = errors.New("reply message not found in chat")
	ErrMessageConflict = errors.New("client message ID already used")
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func ValidUserID(id string) bool {
	return uuidPattern.MatchString(id)
}

type Messages struct {
	repo      *repo.PostgresRepository
	publisher MessagePublisher
	log       *logger.Logger
}

type MessagePublisher interface {
	Publish(context.Context, dto.Message) error
}

func NewMessages(repo *repo.PostgresRepository) *Messages {
	return &Messages{repo: repo}
}

func NewMessagesWithPublisher(repo *repo.PostgresRepository, publisher MessagePublisher, log *logger.Logger) *Messages {
	return &Messages{repo: repo, publisher: publisher, log: log}
}

// Send validates membership and returns recipients only for a newly saved message.
func (s *Messages) Send(ctx context.Context, input dto.Message) (dto.Message, []string, error) {
	if !uuidPattern.MatchString(input.ChatID) || !uuidPattern.MatchString(input.ClientMessageID) ||
		strings.TrimSpace(input.Text) == "" || utf8.RuneCountInString(input.Text) > 1000 ||
		(input.ReplyToID != nil && !uuidPattern.MatchString(*input.ReplyToID)) {
		return dto.Message{}, nil, ErrInvalidMessage
	}

	recipients, err := s.chatRecipients(ctx, input.ChatID, input.SenderID)
	if err != nil {
		return dto.Message{}, nil, err
	}
	if input.ReplyToID != nil {
		exists, err := s.repo.MessageExists(ctx, input.ChatID, *input.ReplyToID)
		if err != nil {
			return dto.Message{}, nil, err
		}
		if !exists {
			return dto.Message{}, nil, ErrReplyNotFound
		}
	}
	saved, created, err := s.repo.SaveMessage(ctx, input)
	if errors.Is(err, repo.ErrMessageConflict) {
		return dto.Message{}, nil, ErrMessageConflict
	}
	if err != nil {
		return dto.Message{}, nil, err
	}
	if !created {
		return saved, nil, nil
	}
	if s.publisher != nil {
		// Give the committed message a chance to publish even if the client disconnects.
		publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.publisher.Publish(publishCtx, saved); err != nil {
			s.log.ErrorContext(ctx, "publish saved chat message", "message_id", saved.ID, "error", err)
		}
	}
	return saved, recipients, nil
}

func (s *Messages) Read(ctx context.Context, chatID, userID, messageID string) (time.Time, []string, error) {
	if !uuidPattern.MatchString(chatID) || !uuidPattern.MatchString(messageID) {
		return time.Time{}, nil, ErrInvalidCommand
	}
	recipients, err := s.chatRecipients(ctx, chatID, userID)
	if err != nil {
		return time.Time{}, nil, err
	}
	exists, err := s.repo.MessageExists(ctx, chatID, messageID)
	if err != nil {
		return time.Time{}, nil, err
	}
	if !exists {
		return time.Time{}, nil, ErrMessageNotFound
	}
	updatedAt, err := s.repo.AdvanceReadCursor(ctx, chatID, userID, messageID)
	return updatedAt, recipients, err
}

func (s *Messages) TypingRecipients(ctx context.Context, chatID, userID string) ([]string, error) {
	if !uuidPattern.MatchString(chatID) {
		return nil, ErrInvalidCommand
	}
	recipients, err := s.chatRecipients(ctx, chatID, userID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(recipients, func(recipient string) bool { return recipient == userID }), nil
}

func (s *Messages) chatRecipients(ctx context.Context, chatID, userID string) ([]string, error) {
	recipients, err := s.repo.MessageRecipients(ctx, chatID, userID)
	if err != nil {
		return nil, err
	}
	if len(recipients) == 0 {
		return nil, ErrChatNotFound
	}
	return recipients, nil
}
