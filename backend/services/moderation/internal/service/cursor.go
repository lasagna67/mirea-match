package service

import (
	"encoding/base64"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

const maxCursorLength = 2048

func encodeCursor(cursor ReportCursor) (string, error) {
	data, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeCursor(value string) (*ReportCursor, error) {
	if value == "" {
		return nil, nil
	}

	if len(value) > maxCursorLength {
		return nil, domain.ErrInvalidCursor
	}

	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, domain.ErrInvalidCursor
	}

	var cursor ReportCursor

	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, domain.ErrInvalidCursor
	}

	if cursor.ID == uuid.Nil || cursor.CreatedAt.IsZero() {
		return nil, domain.ErrInvalidCursor
	}

	return &cursor, nil
}
