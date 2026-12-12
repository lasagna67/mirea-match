package domain

import "unicode/utf8"

type Category struct {
	Code           string
	Title          string
	DefaultEnabled bool
}

func (c Category) Validate() error {
	switch {
	case !validCategoryCode(c.Code):
		return ValidationError{Field: "categoryCode"}
	case !utf8.ValidString(c.Title):
		return ValidationError{Field: "title"}
	default:
		return nil
	}
}

type CategorySetting struct {
	UserID       string
	CategoryCode string
	Enabled      bool
}

func (s CategorySetting) Validate() error {
	switch {
	case !ValidID(s.UserID):
		return ValidationError{Field: "userId"}
	case !validCategoryCode(s.CategoryCode):
		return ValidationError{Field: "categoryCode"}
	default:
		return nil
	}
}
