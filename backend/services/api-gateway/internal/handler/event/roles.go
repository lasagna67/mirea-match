package event

import (
	"context"
	"net/http"
	"slices"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

func requireOrganizer(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roles := middleware.Roles(r.Context())
		if !slices.Contains(roles, "ADMIN") && !slices.Contains(roles, "TEACHER") {
			httpresponse.Forbidden(w, r)
			return
		}
		next(w, r)
	}
}

// Event uses ADMIN for organizer permissions. Keep the authenticated role unchanged in the session.
func organizerRoles(ctx context.Context) []string {
	roles := middleware.Roles(ctx)
	if slices.Contains(roles, "TEACHER") && !slices.Contains(roles, "ADMIN") {
		return append(slices.Clone(roles), "ADMIN")
	}
	return roles
}
