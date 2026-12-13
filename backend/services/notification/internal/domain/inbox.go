package domain

import (
	"encoding/json"
	"errors"
	"strings"
)

var ErrLeaseLost = errors.New("notification job lease lost")

type IncomingEvent struct {
	SourceEventID string
	Type          string
	Payload       json.RawMessage
}

func (e IncomingEvent) Validate() error {
	if !ValidID(e.SourceEventID) {
		return ValidationError{Field: "sourceEventId"}
	}
	if strings.TrimSpace(e.Type) == "" {
		return ValidationError{Field: "eventType"}
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(e.Payload, &object) != nil || object == nil {
		return ValidationError{Field: "payload"}
	}
	return nil
}

type InboxJob struct {
	IncomingEvent
	ID         string
	LeaseToken string
	Cursor     string
	Attempts   int
}

// A handler resolves one page of recipients. An empty NextCursor completes the job.
type DispatchBatch struct {
	ReceiverIDs  []string
	CategoryCode string
	Title        string
	Content      *string
	Payload      NotificationContext
	NextCursor   string
}

func (b DispatchBatch) Validate() error {
	if !validCategoryCode(b.CategoryCode) {
		return ValidationError{Field: "categoryCode"}
	}
	if strings.TrimSpace(b.Title) == "" || !validTextLength(b.Title, 120) {
		return ValidationError{Field: "title"}
	}
	if b.Content != nil && !validTextLength(*b.Content, 500) {
		return ValidationError{Field: "content"}
	}
	for _, id := range b.ReceiverIDs {
		if !ValidID(id) {
			return ValidationError{Field: "receiverId"}
		}
	}
	return b.Payload.Validate()
}
