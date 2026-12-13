package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/repo"
)

var ErrInvalidDialogRequest = errors.New("invalid chat request")

type Dialogs struct {
	repo     *repo.PostgresRepository
	events   DialogEvents
	profiles PublicProfiles
}

type DialogEvents interface {
	ChatCreated(chatID string, members []string)
}

type PublicProfiles interface {
	VisibleProfiles(ctx context.Context, viewerID string, ids []string) (map[string]dto.Participant, error)
}

func NewDialogs(repo *repo.PostgresRepository, events DialogEvents, profiles PublicProfiles) *Dialogs {
	return &Dialogs{repo: repo, events: events, profiles: profiles}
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
	if input.EventID != nil && (input.Type != dto.ChatTypeDirect || !uuidPattern.MatchString(*input.EventID)) {
		return dto.ChatDetails{}, false, ErrInvalidDialogRequest
	}
	first, second = strings.ToLower(first), strings.ToLower(second)
	if input.UserID != first && input.UserID != second {
		return dto.ChatDetails{}, false, ErrChatNotFound
	}
	id, created, err := s.repo.CreateChat(ctx, first, second, input.Type, input.MatchID, input.EventID)
	if err != nil {
		return dto.ChatDetails{}, false, err
	}
	if created && s.events != nil {
		s.events.ChatCreated(id, []string{first, second})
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

func (s *Dialogs) ListChats(ctx context.Context, userID, cursor string, limit int, query string) ([]dto.ChatDetails, *string, error) {
	const batchSize = 100
	scope := "chats:v2:" + userID
	if query != "" {
		scope += ":" + query
	}
	page, err := decodeCursor(cursor, scope)
	if err != nil || limit < 0 || limit > batchSize || utf8.RuneCountInString(query) > 80 {
		return nil, nil, ErrInvalidDialogRequest
	}
	if limit == 0 {
		limit = 20
	}
	size := limit
	if query != "" {
		size = batchSize
	}
	search := strings.ToLower(query)
	items := make([]dto.ChatDetails, 0, limit)
	for {
		batch, err := s.repo.ListChats(ctx, userID, page.Position, size+1)
		if err != nil {
			return nil, nil, err
		}
		if len(batch) == 0 {
			return items, nil, nil
		}
		more := len(batch) > size
		if more {
			batch = batch[:size]
		}
		if err := s.loadParticipants(ctx, userID, batch); err != nil {
			return nil, nil, err
		}
		for _, chat := range batch {
			if search != "" && (chat.Participant == nil || !strings.Contains(strings.ToLower(chat.Participant.DisplayName), search)) {
				continue
			}
			items = append(items, chat)
			if len(items) > limit {
				break
			}
		}
		// Resume at the last returned match, even if the scan continued into another batch.
		if len(items) > limit || (search == "" && more) {
			next := encodeCursor(dialogCursor{Scope: scope, Position: chatPosition(items[limit-1])})
			return items[:limit], &next, nil
		}
		if !more {
			return items, nil, nil
		}
		page.Position = chatPosition(batch[len(batch)-1])
	}
}

func chatPosition(chat dto.ChatDetails) dto.PagePosition {
	position := dto.PagePosition{CreatedAt: chat.CreatedAt, ID: chat.ID}
	if chat.LastMessage != nil {
		position.CreatedAt = chat.LastMessage.CreatedAt
	}
	return position
}

func (s *Dialogs) loadParticipants(ctx context.Context, userID string, chats []dto.ChatDetails) error {
	if s.profiles == nil {
		return errors.New("profile service unavailable")
	}
	ids := make([]string, len(chats))
	for i, chat := range chats {
		if len(chat.MemberIDs) != 2 {
			return errors.New("invalid dialog members")
		}
		ids[i] = chat.MemberIDs[0]
		if strings.EqualFold(ids[i], userID) {
			ids[i] = chat.MemberIDs[1]
		}
	}
	profiles, err := s.profiles.VisibleProfiles(ctx, userID, ids)
	if err != nil {
		return err
	}
	for i, id := range ids {
		if peer, ok := profiles[id]; ok {
			chats[i].Participant = &peer
		}
	}
	return nil
}

func (s *Dialogs) ListChatMessages(ctx context.Context, userID, chatID, before, after string, limit int) ([]dto.Message, *string, string, error) {
	if !uuidPattern.MatchString(chatID) || (before != "" && after != "") || limit < 0 || limit > 100 {
		return nil, nil, "", ErrInvalidDialogRequest
	}
	if limit == 0 {
		limit = 20
	}
	scope := "messages:" + strings.ToLower(chatID)
	page, err := decodeCursor(before+after, scope)
	if err != nil || before != "" && page.SyncPosition == nil {
		return nil, nil, "", ErrInvalidDialogRequest
	}
	members, err := s.repo.MessageRecipients(ctx, chatID, userID)
	if err != nil {
		return nil, nil, "", err
	}
	if len(members) == 0 {
		return nil, nil, "", ErrChatNotFound
	}
	items, err := s.repo.ListChatMessages(ctx, userID, chatID, page.Position, after != "", limit+1)
	if err != nil {
		return nil, nil, "", err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	syncPosition := page.Position
	switch {
	case before != "":
		syncPosition = *page.SyncPosition
	case before == "" && len(items) != 0:
		latest := items[0]
		if after != "" {
			latest = items[len(items)-1]
		}
		syncPosition = dto.PagePosition{CreatedAt: latest.CreatedAt, ID: latest.ID}
	}
	var next *string
	if hasMore {
		last := items[len(items)-1]
		nextPage := dialogCursor{Scope: scope, Position: dto.PagePosition{CreatedAt: last.CreatedAt, ID: last.ID}}
		if after == "" {
			nextPage.SyncPosition = &syncPosition
		}
		next = new(encodeCursor(nextPage))
	}
	if after == "" {
		slices.Reverse(items)
	}
	return items, next, encodeCursor(dialogCursor{Scope: scope, Position: syncPosition}), nil
}

type dialogCursor struct {
	Scope        string            `json:"scope"`
	Position     dto.PagePosition  `json:"position"`
	SyncPosition *dto.PagePosition `json:"syncPosition,omitempty"`
}

func encodeCursor(cursor dialogCursor) string {
	data, _ := json.Marshal(cursor)
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeCursor(token, scope string) (dialogCursor, error) {
	if token == "" {
		return dialogCursor{}, nil
	}
	if len(token) > 2048 {
		return dialogCursor{}, ErrInvalidDialogRequest
	}
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return dialogCursor{}, ErrInvalidDialogRequest
	}
	var cursor dialogCursor
	if err := json.Unmarshal(data, &cursor); err != nil || cursor.Scope != scope || !validCursorPosition(cursor.Position) ||
		cursor.SyncPosition != nil && !validCursorPosition(*cursor.SyncPosition) {
		return dialogCursor{}, ErrInvalidDialogRequest
	}
	return cursor, nil
}

func validCursorPosition(position dto.PagePosition) bool {
	return position.ID == "" && position.CreatedAt.IsZero() ||
		uuidPattern.MatchString(position.ID) && !position.CreatedAt.IsZero()
}
