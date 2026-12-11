package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestEventDraftValidation(t *testing.T) {
	for _, tt := range []struct {
		name      string
		draft     EventDraft
		tags      []string
		wantField string
	}{
		{"maximum lengths", EventDraft{strings.Repeat("ё", 120), strings.Repeat("ё", 1500), "2028-02-29"}, nil, ""},
		{"long title", EventDraft{strings.Repeat("ё", 121), "Описание", "2028-02-29"}, nil, "title"},
		{"long description", EventDraft{"Заголовок", strings.Repeat("ё", 1501), "2028-02-29"}, nil, "description"},
		{"invalid UTF-8", EventDraft{"Заголовок", "\xff", "2028-02-29"}, nil, "description"},
		{"missing date", EventDraft{"Заголовок", "Описание", ""}, nil, "date"},
		{"invalid date", EventDraft{"Заголовок", "Описание", "2027-02-29"}, nil, "date"},
		{"tags disabled", EventDraft{"Заголовок", "Описание", "2028-02-29"}, []string{"tag"}, "tagIds"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.draft.Validate(tt.tags)
			if tt.wantField == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var invalid ValidationError
			if !errors.As(err, &invalid) || invalid.Field != tt.wantField {
				t.Fatalf("got %v, want invalid field %q", err, tt.wantField)
			}
		})
	}
}

func TestEventChangesValidation(t *testing.T) {
	if err := (EventChanges{}).Validate(nil); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("empty patch: %v", err)
	}
	if err := (EventChanges{TagsPresent: true}).Validate(nil); err != nil {
		t.Fatalf("explicit empty tags: %v", err)
	}
	empty := ""
	var invalid ValidationError
	if err := (EventChanges{Date: &empty}).Validate(nil); !errors.As(err, &invalid) || invalid.Field != "date" {
		t.Fatalf("explicit empty date: %v", err)
	}
}
