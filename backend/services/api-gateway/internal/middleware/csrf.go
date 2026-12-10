package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
)

func RequireCSRF(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expected := sessionFromContext(r.Context()).CSRFToken
		values := r.Header.Values("X-CSRF-Token")
		if expected == "" || len(values) != 1 || subtle.ConstantTimeCompare([]byte(values[0]), []byte(expected)) != 1 {
			httpresponse.Forbidden(w, r)
			return
		}
		next(w, r)
	}
}
