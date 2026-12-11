package service

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lasagna67/mirea-match/backend/services/moderation/internal/domain"
)

func TestCursorEncodeDecode(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		want := ReportCursor{ID: uuid.New(), CreatedAt: time.Date(2026, 12, 9, 12, 48, 4, 123456789, time.UTC)}
		encoded, err := encodeCursor(want)
		if err != nil || encoded == "" || strings.ContainsAny(encoded, "+/=") {
			t.Fatalf("encodeCursor() = %q, %v", encoded, err)
		}
		got, err := decodeCursor(encoded)
		if err != nil || got == nil || got.ID != want.ID || !got.CreatedAt.Equal(want.CreatedAt) {
			t.Errorf("decodeCursor() = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("empty", func(t *testing.T) {
		if got, err := decodeCursor(""); got != nil || err != nil {
			t.Errorf("decodeCursor(empty) = %+v, %v", got, err)
		}
	})
}

func TestDecodeInvalidCursor(t *testing.T) {
	encode := func(value string) string { return base64.RawURLEncoding.EncodeToString([]byte(value)) }
	for _, tc := range []struct{ name, cursor string }{
		{"base64", "!"},
		{"json", encode("{")},
		{"missing ID", encode(`{"createdAt":"2026-12-09T12:48:04Z"}`)},
		{"invalid ID", encode(`{"id":"invalid","createdAt":"2026-12-09T12:48:04Z"}`)},
		{"missing date", encode(`{"id":"00000000-0000-0000-0000-000000000001"}`)},
		{"invalid date", encode(`{"id":"00000000-0000-0000-0000-000000000001","createdAt":"invalid"}`)},
		{"too long", encode(`{"id":"00000000-0000-0000-0000-000000000001","createdAt":"2026-12-09T12:48:04Z","padding":"` + strings.Repeat("x", maxCursorLength) + `"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeCursor(tc.cursor)
			if got != nil || !errors.Is(err, domain.ErrInvalidCursor) {
				t.Errorf("decodeCursor() = %+v, %v; want ErrInvalidCursor", got, err)
			}
		})
	}
}
