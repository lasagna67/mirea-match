package repo

import (
	"slices"
	"testing"
)

func TestSeedTitles(t *testing.T) {
	got := seedTitles("\uFEFF Go\r\n\r\n Научная фантастика \r\n")
	want := []string{"Go", "Научная фантастика"}
	if !slices.Equal(got, want) {
		t.Fatalf("seedTitles() = %q, want %q", got, want)
	}
}
