package errors

import "errors"

var (
	ErrProfileNotFound          = errors.New("profile not found")
	ErrDatabaseUnavailable      = errors.New("profile database is unavailable")
	ErrInvalidCatalogInput      = errors.New("invalid catalog input")
	ErrCatalogAdminRequired     = errors.New("catalog creation requires admin role")
	ErrInvalidPrivacyChanges    = errors.New("invalid profile privacy changes")
	ErrInvalidTelegram          = errors.New("invalid telegram username")
	ErrInvalidPortfolioURL      = errors.New("invalid portfolio URL")
	ErrInvalidAvatarLink        = errors.New("avatar link is required")
	ErrAvatarStorageUnavailable = errors.New("avatar storage is unavailable")
	ErrInvalidMediaObjectKey    = errors.New("invalid profile media object key")
	ErrMediaObjectNotFound      = errors.New("uploaded media object not found")
	ErrInvalidResumeLink        = errors.New("resume link is required")
	ErrViewerRequired           = errors.New("profile viewer is required")
	ErrMatchCheckUnavailable    = errors.New("profile match check is unavailable")
)
