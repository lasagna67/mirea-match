package service

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func decodeCursor(cursor string) (Position, error) {
	if cursor == "" {
		return Position{}, nil
	}
	const cursorSize = len("2006-01-02/00000000-0000-0000-0000-000000000000")
	if len(cursor) != base64.RawURLEncoding.EncodedLen(cursorSize) {
		return Position{}, domain.ErrInvalidQuery
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return Position{}, domain.ErrInvalidQuery
	}
	date, id, found := strings.Cut(string(raw), "/")
	if !found || !domain.ValidDate(date) || !domain.ValidID(id) {
		return Position{}, domain.ErrInvalidQuery
	}
	return Position{Date: date, EventID: id}, nil
}

func decodeMemberCursor(cursor string) (MemberPosition, error) {
	if cursor == "" {
		return MemberPosition{}, nil
	}
	if len(cursor) > 128 {
		return MemberPosition{}, domain.ErrInvalidQuery
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return MemberPosition{}, domain.ErrInvalidQuery
	}
	joined, id, found := strings.Cut(string(raw), "/")
	at, err := time.Parse(time.RFC3339Nano, joined)
	if !found || err != nil || at.IsZero() || !domain.ValidID(id) {
		return MemberPosition{}, domain.ErrInvalidQuery
	}
	return MemberPosition{ID: id, JoinedAt: at}, nil
}
