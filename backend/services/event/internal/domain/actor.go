package domain

import (
	"slices"
	"strings"
)

type Actor struct {
	ID    string
	Name  string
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

func (a Actor) OrganizerName() string {
	if ValidDisplayName(a.Name) && strings.TrimSpace(a.Name) != "" {
		return a.Name
	}
	return ""
}
