package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
)

var ErrInvalidSession = errors.New("invalid session")

const AccessCookieName = "matcher_session"

type Session struct {
	UserID      string
	CSRFToken   string
	Roles       []string
	DisplayName string
}

type VerifySession func(ctx context.Context, sessionToken string) (Session, error)

type sessionKey struct{}

func RequireSession(verify VerifySession, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(AccessCookieName)
		if err != nil || cookie.Value == "" {
			httpresponse.Unauthorized(w, r)
			return
		}
		if verify == nil {
			httpresponse.Unavailable(w, r)
			return
		}
		session, err := verify(r.Context(), cookie.Value)
		if errors.Is(err, ErrInvalidSession) {
			httpresponse.Unauthorized(w, r)
			return
		}
		if err != nil || session.UserID == "" {
			httpresponse.Unavailable(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), sessionKey{}, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserID(ctx context.Context) string {
	return sessionFromContext(ctx).UserID
}

func Roles(ctx context.Context) []string {
	return sessionFromContext(ctx).Roles
}

func DisplayName(ctx context.Context) string {
	return sessionFromContext(ctx).DisplayName
}

func sessionFromContext(ctx context.Context) Session {
	session, _ := ctx.Value(sessionKey{}).(Session)
	return session
}
