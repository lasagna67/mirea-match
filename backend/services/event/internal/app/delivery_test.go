package app

import (
	"testing"
	"time"
)

func TestNextMoscowMidnight(t *testing.T) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		now  time.Time
		want time.Time
	}{
		{
			now:  time.Date(2026, 12, 31, 20, 59, 59, 0, time.UTC),
			want: time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC),
		},
		{
			now:  time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC),
			want: time.Date(2027, 1, 1, 21, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		if got := nextMidnight(tt.now, moscow); !got.Equal(tt.want) {
			t.Errorf("starting at %s: got %s, want %s", tt.now, got, tt.want)
		}
	}
}
