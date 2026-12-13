package domain

import "time"

type EventCreated struct {
	Type      string    `json:"type"`
	EventID   string    `json:"event_id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Date      string    `json:"date"`
	TagIDs    []string  `json:"tag_ids"`
	CreatedAt time.Time `json:"created_at"`
}

type OutboxRecord struct {
	ID      string
	EventID string
	Payload []byte
	Attempt int
}
