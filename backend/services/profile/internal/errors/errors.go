package errors

import "errors"

var (
	ErrProfileNotFound       = errors.New("profile not found")
	ErrDatabaseUnavailable   = errors.New("profile database is unavailable")
	ErrInvalidCatalogInput   = errors.New("invalid catalog input")
	ErrInvalidPrivacyChanges = errors.New("invalid profile privacy changes")
	ErrInvalidAvatarLink     = errors.New("avatar link is required")
	ErrInvalidResumeLink     = errors.New("resume link is required")
	ErrViewerRequired        = errors.New("profile viewer is required")
	ErrMatchCheckUnavailable = errors.New("profile match check is unavailable")
)
