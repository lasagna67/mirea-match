package errors

import "errors"

var (
	ErrProfileNotFound          = errors.New("profile not found")
	ErrDatabaseUnavailable      = errors.New("profile database is unavailable")
	ErrInvalidCatalogInput      = errors.New("invalid catalog input")
	ErrUnknownProfileTag        = errors.New("profile tag does not exist")
	ErrUnknownProfileGoal       = errors.New("profile goal does not exist")
	ErrCatalogAdminRequired     = errors.New("catalog creation requires admin role")
	ErrInvalidPrivacyChanges    = errors.New("invalid profile privacy changes")
	ErrInvalidTelegram          = errors.New("invalid telegram username")
	ErrInvalidPortfolioURL      = errors.New("invalid portfolio URL")
	ErrInvalidAvatarLink        = errors.New("avatar link is required")
	ErrInvalidProfilePhoto      = errors.New("invalid profile photo")
	ErrPhotoPositionUnavailable = errors.New("profile photo position is unavailable")
	ErrInvalidPhotoSize         = errors.New("invalid profile photo size")
	ErrInvalidPhotoFormat       = errors.New("invalid profile photo format")
	ErrPhotoObjectChanged       = errors.New("uploaded photo changed during confirmation")
	ErrAvatarStorageUnavailable = errors.New("avatar storage is unavailable")
	ErrInvalidMediaObjectKey    = errors.New("invalid profile media object key")
	ErrMediaObjectNotFound      = errors.New("uploaded media object not found")
	ErrInvalidResumeLink        = errors.New("resume link is required")
	ErrViewerRequired           = errors.New("profile viewer is required")
	ErrMatchCheckUnavailable    = errors.New("profile match check is unavailable")
)
