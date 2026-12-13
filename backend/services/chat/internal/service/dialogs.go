package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/repo"
)

var ErrInvalidDialogRequest = errors.New("invalid chat request")

type Dialogs struct {
	repo *repo.PostgresRepository
}

func NewDialogs(repo *repo.PostgresRepository) *Dialogs {
	return &Dialogs{repo: repo}
}

func (s *Dialogs) CreateChat(ctx context.Context, input dto.CreateChatInput) (dto.ChatDetails, bool, error) {
	first, second := input.FirstUserID, input.SecondUserID
	if !uuidPattern.MatchString(first) || !uuidPattern.MatchString(second) || strings.EqualFold(first, second) {
		return dto.ChatDetails{}, false, ErrInvalidDialogRequest
	}
	if input.Type != dto.ChatTypeDirect && input.Type != dto.ChatTypeGroup {
		return dto.ChatDetails{}, false, ErrInvalidDialogRequest
	}
	if input.MatchID != nil && !uuidPattern.MatchString(*input.MatchID) {
		return dto.ChatDetails{}, false, ErrInvalidDialogRequest
	}
	first, second = strings.ToLower(first), strings.ToLower(second)
	if input.UserID != first && input.UserID != second {
		return dto.ChatDetails{}, false, ErrChatNotFound
	}
	id, created, err := s.repo.CreateChat(ctx, first, second, input.Type, input.MatchID)
	if err != nil {
		return dto.ChatDetails{}, false, err
	}
	chat, err := s.GetChat(ctx, input.UserID, id)
	return chat, created, err
}

func (s *Dialogs) FindMatchChat(ctx context.Context, userID, matchID string) (*string, error) {
	if !uuidPattern.MatchString(matchID) {
		return nil, ErrInvalidDialogRequest
	}
	return s.repo.FindMatchChat(ctx, userID, matchID)
}

func (s *Dialogs) GetChat(ctx context.Context, userID, chatID string) (dto.ChatDetails, error) {
	if !uuidPattern.MatchString(chatID) {
		return dto.ChatDetails{}, ErrInvalidDialogRequest
	}
	chat, err := s.repo.GetChat(ctx, userID, chatID)
	if errors.Is(err, repo.ErrChatNotFound) {
		return dto.ChatDetails{}, ErrChatNotFound
	}
	return chat, err
}

func (s *Dialogs) ListChats(ctx context.Context, userID, cursor string, limit int) ([]dto.ChatDetails, *string, error) {
	scope := "chats:" + userID
	position, err := decodeCursor(cursor, scope)
	if err != nil || limit < 0 || limit > 100 {
		return nil, nil, ErrInvalidDialogRequest
	}
	if limit == 0 {
		limit = 20
	}
	items, err := s.repo.ListChats(ctx, userID, position, limit+1)
	if err != nil {
		return nil, nil, err
	}
	if len(items) <= limit {
		return items, nil, nil
	}
	last := items[limit-1]
	next := encodeCursor(scope, dto.PagePosition{CreatedAt: last.CreatedAt, ID: last.ID})
	return items[:limit], &next, nil
}

func (s *Dialogs) ListChatMessages(ctx context.Context, userID, chatID, before, after string, limit int) ([]dto.Message, *string, string, error) {
	if !uuidPattern.MatchString(chatID) || (before != "" && after != "") || limit < 0 || limit > 100 {
		return nil, nil, "", ErrInvalidDialogRequest
	}
	if limit == 0 {
		limit = 20
	}
	scope := "messages:" + strings.ToLower(chatID)
	position, err := decodeCursor(before+after, scope)
	if err != nil {
		return nil, nil, "", err
	}
	members, err := s.repo.MessageRecipients(ctx, chatID, userID)
	if err != nil {
		return nil, nil, "", err
	}
	if len(members) == 0 {
		return nil, nil, "", ErrChatNotFound
	}
	items, err := s.repo.ListChatMessages(ctx, userID, chatID, position, after != "", limit+1)
	if err != nil {
		return nil, nil, "", err
	}
	var next *string
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		cursor := encodeCursor(scope, dto.PagePosition{CreatedAt: last.CreatedAt, ID: last.ID})
		next = &cursor
	}
	if after == "" {
		slices.Reverse(items)
	}
	if len(items) != 0 {
		last := items[len(items)-1]
		position = dto.PagePosition{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return items, next, encodeCursor(scope, position), nil
}

type dialogCursor struct {
	Scope    string           `json:"scope"`
	Position dto.PagePosition `json:"position"`
}

func encodeCursor(scope string, position dto.PagePosition) string {
	data, _ := json.Marshal(dialogCursor{Scope: scope, Position: position})
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeCursor(token, scope string) (dto.PagePosition, error) {
	if token == "" {
		return dto.PagePosition{}, nil
	}
	if len(token) > 2048 {
		return dto.PagePosition{}, ErrInvalidDialogRequest
	}
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return dto.PagePosition{}, ErrInvalidDialogRequest
	}
	var cursor dialogCursor
	if err := json.Unmarshal(data, &cursor); err != nil || cursor.Scope != scope {
		return dto.PagePosition{}, ErrInvalidDialogRequest
	}
	position := cursor.Position
	if position.ID == "" && position.CreatedAt.IsZero() {
		return position, nil
	}
	if !uuidPattern.MatchString(position.ID) || position.CreatedAt.IsZero() {
		return dto.PagePosition{}, ErrInvalidDialogRequest
	}
	return position, nil
}
