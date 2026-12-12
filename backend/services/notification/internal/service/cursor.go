package service

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func encodeCursor(position ListPosition) string {
	value := position.CreatedAt.UTC().Format(time.RFC3339Nano) + "/" + position.ID
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func decodeCursor(cursor string) (*ListPosition, error) {
	if cursor == "" {
		return nil, nil
	}
	const maxCursorLength = 128
	invalid := domain.ValidationError{Field: "cursor"}
	if len(cursor) > maxCursorLength || strings.ContainsAny(cursor, "\r\n") {
		return nil, invalid
	}
	value, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return nil, invalid
	}
	timestamp, id, found := strings.Cut(string(value), "/")
	createdAt, err := time.Parse(time.RFC3339Nano, timestamp)
	if !found || err != nil || createdAt.IsZero() || !domain.ValidID(id) {
		return nil, invalid
	}
	return &ListPosition{CreatedAt: createdAt.UTC(), ID: id}, nil
}
