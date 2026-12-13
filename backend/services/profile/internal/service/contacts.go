package service

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

var telegramUsername = regexp.MustCompile(`^@[A-Za-z0-9_]{5,32}$`)

func validateContactChanges(changes dto.Changes) error {
	var invalid []error
	if changes.Telegram != nil && changes.Telegram.Value != nil && validatedTelegram(changes.Telegram.Value) == nil {
		invalid = append(invalid, profileerrors.ErrInvalidTelegram)
	}
	if changes.PortfolioURL != nil && changes.PortfolioURL.Value != nil && validatedPortfolioURL(changes.PortfolioURL.Value) == nil {
		invalid = append(invalid, profileerrors.ErrInvalidPortfolioURL)
	}
	return errors.Join(invalid...)
}

func validatedTelegram(value *string) *string {
	if value == nil || !telegramUsername.MatchString(*value) || strings.HasSuffix(strings.ToLower(*value), "bot") {
		return nil
	}
	return value
}

// validatedPortfolioURL accepts only HTTP(S) links on the listed hosts and their www aliases.
func validatedPortfolioURL(value *string) *string {
	if value == nil || !utf8.ValidString(*value) || utf8.RuneCountInString(*value) > 2048 ||
		strings.ContainsAny(*value, "\\ \t\r\n") {
		return nil
	}
	parsed, err := url.Parse(*value)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil {
		return nil
	}
	switch strings.TrimPrefix(strings.ToLower(parsed.Host), "www.") {
	case "github.com", "gitlab.com", "bitbucket.org", "behance.net", "dribbble.com",
		"figma.com", "kaggle.com", "habr.com", "linkedin.com", "hh.ru":
		return value
	default:
		return nil
	}
}
