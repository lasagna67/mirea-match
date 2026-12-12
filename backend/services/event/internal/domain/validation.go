package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func ValidID(id string) bool {
	return uuidPattern.MatchString(id)
}

func ValidDate(date string) bool {
	_, err := time.Parse(time.DateOnly, date)
	return err == nil && !strings.HasPrefix(date, "0000-")
}

func ValidDisplayName(name string) bool {
	return validText(name, 161)
}

func ValidIdempotencyKey(key string) bool {
	return validText(key, 128)
}

func validateChanges(title, description, date *string, tagIDs []string) error {
	switch {
	case title != nil && !validText(*title, 120):
		return ValidationError{Field: "title"}
	case description != nil && !validText(*description, 1500):
		return ValidationError{Field: "description"}
	case date != nil && !ValidDate(*date):
		return ValidationError{Field: "date"}
	case len(tagIDs) != 0:
		return ValidationError{Field: "tagIds"}
	default:
		return nil
	}
}

func validText(value string, maxLength int) bool {
	// PostgreSQL text cannot store NUL, even in a valid UTF-8 string.
	return strings.TrimSpace(value) != "" && !strings.ContainsRune(value, '\x00') &&
		utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength
}
