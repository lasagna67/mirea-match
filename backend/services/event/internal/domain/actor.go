package domain

import "slices"

type Actor struct {
	ID    string
	Roles []string
}

func (a Actor) RequireOrganizer() error {
	if !ValidID(a.ID) {
		return ErrIdentityRequired
	}
	if !slices.Contains(a.Roles, "ADMIN") && !slices.Contains(a.Roles, "TEACHER") {
		return ErrForbidden
	}
	return nil
}
