package service

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func pageSize(limit int) (int, error) {
	switch {
	case limit == 0:
		return 20, nil
	case limit < 0 || limit > 100:
		return 0, domain.ErrInvalidRequest
	default:
		return limit, nil
	}
}

func encodeCursor(last domain.EventCard) string {
	return base64.RawURLEncoding.EncodeToString([]byte(last.Date + "/" + last.ID))
}

func decodeCursor(cursor string) (Position, error) {
	if cursor == "" {
		return Position{}, nil
	}
	const cursorSize = len("2006-01-02/00000000-0000-0000-0000-000000000000")
	if len(cursor) != base64.RawURLEncoding.EncodedLen(cursorSize) {
		return Position{}, domain.ErrInvalidRequest
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return Position{}, domain.ErrInvalidRequest
	}
	date, id, found := strings.Cut(string(raw), "/")
	if !found || !domain.ValidDate(date) || !domain.ValidID(id) {
		return Position{}, domain.ErrInvalidRequest
	}
	return Position{Date: date, EventID: id}, nil
}

func encodeMemberCursor(last domain.Membership) string {
	joined := last.JoinedAt.UTC().Format(time.RFC3339Nano)
	return base64.RawURLEncoding.EncodeToString([]byte(joined + "/" + last.ID))
}

func decodeMemberCursor(cursor string) (MemberPosition, error) {
	if cursor == "" {
		return MemberPosition{}, nil
	}
	// Even the strict Base64 decoder ignores embedded line breaks.
	if len(cursor) > 128 || strings.ContainsAny(cursor, "\r\n") {
		return MemberPosition{}, domain.ErrInvalidRequest
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return MemberPosition{}, domain.ErrInvalidRequest
	}
	joined, id, found := strings.Cut(string(raw), "/")
	at, err := time.Parse(time.RFC3339Nano, joined)
	if !found || err != nil || at.IsZero() || !domain.ValidID(id) {
		return MemberPosition{}, domain.ErrInvalidRequest
	}
	return MemberPosition{ID: id, JoinedAt: at}, nil
}
