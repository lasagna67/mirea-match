package domain

import (
	"strings"
	"unicode/utf8"
)

const EventCreated = "event.created"

type EventCreation struct {
	Type    string `json:"type"`
	EventID string `json:"event_id"`
	Title   string `json:"title"`
}

func (e EventCreation) Valid() bool {
	return e.Type == EventCreated && ValidID(e.EventID) && strings.TrimSpace(e.Title) != "" && utf8.RuneCountInString(e.Title) <= 120 && !strings.ContainsRune(e.Title, 0)
}
