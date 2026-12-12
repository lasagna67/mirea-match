package service

import (
	"errors"
	"fmt"
)

var (
	ErrProfilesUnavailable    = errors.New("profile lookup is unavailable")
	ErrInvalidProfileResponse = fmt.Errorf("%w: invalid profile response", ErrProfilesUnavailable)
	ErrStorageUnavailable     = errors.New("event storage is unavailable")
)
