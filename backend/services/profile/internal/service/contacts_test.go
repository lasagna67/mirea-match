package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestProfileWritesValidateContactsBeforeSaving(t *testing.T) {
	telegram, portfolio := "@anna_bot", "https://example.org/anna"
	changes := dto.Changes{
		Telegram:     &dto.ContactChange{Value: &telegram},
		PortfolioURL: &dto.ContactChange{Value: &portfolio},
	}
	svc := NewService(nil)
	_, _, replaceErr := svc.ReplaceOwnProfile(t.Context(), "owner", changes)
	_, updateErr := svc.UpdateOwnProfile(t.Context(), "owner", changes)
	for _, err := range []error{replaceErr, updateErr} {
		if !errors.Is(err, profileerrors.ErrInvalidTelegram) || !errors.Is(err, profileerrors.ErrInvalidPortfolioURL) {
			t.Fatalf("expected errors for both contacts, got %v", err)
		}
	}
	if err := validateContactChanges(dto.Changes{Telegram: &dto.ContactChange{}}); err != nil {
		t.Fatalf("omitted and cleared contacts should be accepted: %v", err)
	}
}

func TestValidatedTelegram(t *testing.T) {
	for _, tt := range []struct {
		value string
		valid bool
	}{
		{"@anna_dev", true},
		{"@" + strings.Repeat("a", 32), true},
		{"anna_dev", false},
		{"@anna", false},
		{"@" + strings.Repeat("a", 33), false},
		{"@Anna_BoT", false},
		{"@anna-dev", false},
	} {
		if got := validatedTelegram(&tt.value); (got != nil) != tt.valid {
			t.Errorf("validatedTelegram(%q) accepted = %t, want %t", tt.value, got != nil, tt.valid)
		}
	}
}

func TestValidatedPortfolioURL(t *testing.T) {
	for _, tt := range []struct {
		value string
		valid bool
	}{
		{"https://github.com/anna", true},
		{"https://www.Behance.net/anna", true},
		{"http://hh.ru/resume/123", true},
		{"https://github.com.example.org/anna", false},
		{"https://github.com@example.org/anna", false},
		{"https://example.org@github.com/anna", false},
		{"https://github.com:1234/anna", false},
		{"https://github.com\\@example.org/anna", false},
		{"//github.com/anna", false},
		{"ftp://github.com/anna", false},
	} {
		if got := validatedPortfolioURL(&tt.value); (got != nil) != tt.valid {
			t.Errorf("validatedPortfolioURL(%q) accepted = %t, want %t", tt.value, got != nil, tt.valid)
		}
	}
}
