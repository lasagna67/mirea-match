package repo

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestCatalogCursorBindsFilters(t *testing.T) {
	var last pgtype.UUID
	if err := last.Scan("cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"); err != nil {
		t.Fatal(err)
	}
	const eventID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	query := dto.CatalogQuery{Query: "спорт", EventID: eventID, Limit: 5}
	cursor := encodeCatalogCursor(last, catalogFilterKey(dto.CatalogGoals, query))

	same := query
	same.EventID = strings.ToUpper(eventID)
	same.Limit = 20
	got, err := decodeCatalogCursor(cursor, catalogFilterKey(dto.CatalogGoals, same))
	if err != nil || got != last {
		t.Fatalf("decoded cursor = %+v, %v; want %+v", got, err, last)
	}

	store := NewRepository(nil)
	for _, tt := range []struct {
		name   string
		kind   dto.CatalogKind
		query  dto.CatalogQuery
		cursor string
	}{
		{"different query", dto.CatalogGoals, dto.CatalogQuery{Query: "музыка", EventID: eventID}, cursor},
		{"different event", dto.CatalogGoals, dto.CatalogQuery{Query: query.Query, EventID: "f48b72dd-f191-4d2a-abb8-13213955e997"}, cursor},
		{"different catalog", dto.CatalogTags, query, cursor},
		{"old UUID-only cursor", dto.CatalogGoals, query, base64.RawURLEncoding.EncodeToString(last.Bytes[:])},
		{"malformed cursor", dto.CatalogGoals, query, strings.Repeat("+", len(cursor))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.query.Limit = 5
			tt.query.Cursor = tt.cursor
			if _, err := store.ListCatalog(t.Context(), tt.kind, tt.query); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
				t.Fatalf("ListCatalog error = %v; want invalid input", err)
			}
		})
	}
	same.Cursor = cursor
	if _, err := store.ListCatalog(t.Context(), dto.CatalogGoals, same); !errors.Is(err, profileerrors.ErrDatabaseUnavailable) {
		t.Fatalf("matching cursor should reach the database: %v", err)
	}
}
