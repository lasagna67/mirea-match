package domain

import (
	"encoding/base64"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	uuidPattern         = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	categoryCodePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)
)

func ValidID(id string) bool {
	return uuidPattern.MatchString(id)
}

func validCategoryCode(code string) bool {
	return categoryCodePattern.MatchString(code)
}

func validTextLength(value string, maxLength int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength
}

func validPushEndpoint(value string) bool {
	if !strings.HasPrefix(value, "https://") || strings.ContainsAny(value, " \t\r\n") {
		return false
	}
	endpoint, err := url.Parse(value)
	return err == nil && endpoint.Hostname() != ""
}

func validBase64URL(value string) bool {
	if value == "" || strings.ContainsAny(value, "\r\n") {
		return false
	}
	encoding := base64.RawURLEncoding
	if strings.HasSuffix(value, "=") {
		encoding = base64.URLEncoding
	}
	_, err := encoding.Strict().DecodeString(value)
	return err == nil
}
