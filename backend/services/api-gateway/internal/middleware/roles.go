package middleware

import (
	"net/http"
	"slices"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
)

func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(sessionFromContext(r.Context()).Roles, "ADMIN") {
			httpresponse.Forbidden(w, r)
			return
		}
		next(w, r)
	}
}
