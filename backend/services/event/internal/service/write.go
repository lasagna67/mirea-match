package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

type Actor struct {
	ID    string
	Name  string
	Roles []string
}

type CreateInput struct {
	AuthorID       string
	AuthorName     string
	Title          string
	Description    string
	Date           string
	TagsPresent    bool
	IdempotencyKey *string
}

type UpdateInput struct {
	Title       *string
	Description *string
	Date        *string
	TagsPresent bool
}

type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field " + e.Field }

var ErrAuthorNameUnavailable = errors.New("verified organizer name is unavailable")

func (s *EventService) CreateEvent(ctx context.Context, actor Actor, input CreateInput, tagIDs []string) (EventDetail, error) {
	if err := requireAdmin(actor); err != nil {
		return EventDetail{}, err
	}
	if input.IdempotencyKey != nil && (strings.TrimSpace(*input.IdempotencyKey) == "" || !validText(*input.IdempotencyKey, 128)) {
		return EventDetail{}, ErrInvalidQuery
	}
	if err := validateChanges(&input.Title, &input.Description, &input.Date, tagIDs); err != nil {
		return EventDetail{}, err
	}
	input.AuthorID = actor.ID
	input.AuthorName = ""
	if validText(actor.Name, 161) && strings.TrimSpace(actor.Name) != "" {
		input.AuthorName = actor.Name
	}
	return s.events.CreateEvent(ctx, input)
}

func (s *EventService) UpdateEvent(ctx context.Context, actor Actor, eventID string, input UpdateInput, tagIDs []string) (EventDetail, error) {
	if err := requireAdmin(actor); err != nil {
		return EventDetail{}, err
	}
	if !uuidPattern.MatchString(eventID) {
		return EventDetail{}, ErrEventNotFound
	}
	if input.Title == nil && input.Description == nil && input.Date == nil && !input.TagsPresent {
		return EventDetail{}, ErrInvalidQuery
	}
	if err := validateChanges(input.Title, input.Description, input.Date, tagIDs); err != nil {
		return EventDetail{}, err
	}
	return s.events.UpdateEvent(ctx, actor.ID, eventID, input)
}

func requireAdmin(actor Actor) error {
	if !uuidPattern.MatchString(actor.ID) {
		return ErrIdentityRequired
	}
	if !slices.Contains(actor.Roles, "ADMIN") {
		return ErrForbidden
	}
	return nil
}

func validateChanges(title, description, date *string, tagIDs []string) error {
	switch {
	case title != nil && !validText(*title, 120):
		return ValidationError{Field: "title"}
	case description != nil && !validText(*description, 1500):
		return ValidationError{Field: "description"}
	case date != nil && (*date == "" || !optionalDate(*date)):
		return ValidationError{Field: "date"}
	case len(tagIDs) != 0:
		return ValidationError{Field: "tagIds"}
	default:
		return nil
	}
}

func validText(value string, maxLength int) bool {
	return value != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength
}
