package repo

import (
	"errors"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestTagSearchPositionRoundTrip(t *testing.T) {
	want := tagSearchPosition{rank: 3, score: -400000}
	if err := want.id.Scan("cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"); err != nil {
		t.Fatal(err)
	}
	filter := tagSearchFilterKey(dto.CatalogQuery{Query: "Pythno", TagType: dto.TagSkill})
	got, err := decodeTagSearchPosition(want.encode(filter), filter)
	if err != nil || got != want {
		t.Fatalf("decoded cursor = %+v, %v; want %+v", got, err, want)
	}
}

func TestSearchTagsRejectsInvalidCursor(t *testing.T) {
	r := NewRepository(nil)
	query := dto.CatalogQuery{Query: "Python", Limit: 20, TagType: dto.TagSkill}
	otherFilter := tagSearchFilterKey(dto.CatalogQuery{Query: "Python", TagType: dto.TagInterest})
	for _, cursor := range []string{
		"bad-cursor",
		(tagSearchPosition{rank: 4}).encode(tagSearchFilterKey(query)),
		(tagSearchPosition{rank: 2}).encode(otherFilter),
	} {
		query.Cursor = cursor
		if _, err := r.SearchTags(t.Context(), query); !errors.Is(err, profileerrors.ErrInvalidCatalogInput) {
			t.Errorf("SearchTags(%+v) error = %v; want invalid input", query, err)
		}
	}
}

func TestTagSearchEscapesLiteralWildcards(t *testing.T) {
	if got := tagSearchLikeEscaper.Replace(`a%_\b`); got != `a\%\_\\b` {
		t.Fatalf("escaped query = %q", got)
	}
}
