package domain

import "errors"

var (
	ErrIdentityRequired        = errors.New("verified user ID is required")
	ErrEventNotFound           = errors.New("event not found")
	ErrMemberRejected          = errors.New("event participation was rejected")
	ErrForbidden               = errors.New("operation forbidden")
	ErrIdempotencyConflict     = errors.New("idempotency key already used for a different payload")
	ErrInvalidRequest          = errors.New("invalid event request")
	ErrTagFilteringUnsupported = errors.New("event tag filtering is unavailable")
	ErrAuthorNameUnavailable   = errors.New("verified organizer name is unavailable")
)

type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field " + e.Field }
