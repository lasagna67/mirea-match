package domain

import "slices"

type Actor struct {
	ID    string
	Roles []string
}

func (a Actor) RequireAdmin() error {
	if !ValidID(a.ID) {
		return ErrIdentityRequired
	}
	if !slices.Contains(a.Roles, "ADMIN") {
		return ErrForbidden
	}
	return nil
}
