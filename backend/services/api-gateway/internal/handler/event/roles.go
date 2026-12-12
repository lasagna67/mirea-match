package event

import (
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
