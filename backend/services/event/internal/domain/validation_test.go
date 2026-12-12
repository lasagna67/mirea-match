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
		wantField string
	}{
		{"maximum lengths", EventDraft{strings.Repeat("ё", 120), strings.Repeat("ё", 1500), "2028-02-29", nil}, ""},
		{"long title", EventDraft{strings.Repeat("ё", 121), "Описание", "2028-02-29", nil}, "title"},
		{"long description", EventDraft{"Заголовок", strings.Repeat("ё", 1501), "2028-02-29", nil}, "description"},
		{"invalid UTF-8", EventDraft{"Заголовок", "\xff", "2028-02-29", nil}, "description"},
		{"missing date", EventDraft{"Заголовок", "Описание", "", nil}, "date"},
		{"invalid date", EventDraft{"Заголовок", "Описание", "2027-02-29", nil}, "date"},
		{"blank title", EventDraft{" \t\u00a0", "Описание", "2028-02-29", nil}, "title"},
		{"blank description", EventDraft{"Заголовок", "\r\n ", "2028-02-29", nil}, "description"},
		{"NUL in description", EventDraft{"Заголовок", "one\x00two", "2028-02-29", nil}, "description"},
		{"tags disabled", EventDraft{"Заголовок", "Описание", "2028-02-29", []string{"tag"}}, "tagIds"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.draft.Validate()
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
	if err := (EventChanges{}).Validate(); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("empty patch: %v", err)
	}
	if err := (EventChanges{TagIDs: []string{}}).Validate(); err != nil {
		t.Fatalf("explicit empty tags: %v", err)
	}
	empty := ""
	var invalid ValidationError
	blank := "\t "
	if err := (EventChanges{Title: &blank}).Validate(); !errors.As(err, &invalid) || invalid.Field != "title" {
		t.Fatalf("blank title: %v", err)
	}
	if err := (EventChanges{Date: &empty}).Validate(); !errors.As(err, &invalid) || invalid.Field != "date" {
		t.Fatalf("explicit empty date: %v", err)
	}
}

func TestEventTextFields(t *testing.T) {
	if ValidIdempotencyKey("key\x00") || ValidDisplayName("\u00a0") {
		t.Fatal("invalid idempotency key or organizer name was accepted")
	}
	if !ValidIdempotencyKey("key") || !ValidDisplayName("Иван Петров") {
		t.Fatal("valid idempotency key or organizer name was rejected")
	}
}
