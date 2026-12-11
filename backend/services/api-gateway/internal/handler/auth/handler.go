package auth

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"slices"
	"unicode/utf8"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	refreshCookieName = "matcher_refresh"
	accessCookiePath  = "/api/v1"
	refreshCookiePath = "/api/v1/auth"
	maxLoginBody      = 8 * 1024
)

// Backend is the HTTP adapter's dependency. The Auth team's gRPC client
// will be adapted to this interface once their wire contract is available.
type Backend interface {
	Login(ctx context.Context, email, password string) (IssuedSession, error)
	Refresh(ctx context.Context, refreshToken string) (IssuedSession, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	CurrentSession(ctx context.Context, accessToken string) (SessionInfo, error)
}

type Account struct {
	UserID       string   `json:"userId"`
	Email        string   `json:"email"`
	Roles        []string `json:"roles"`
	ProfileState string   `json:"profileState"`
}

type SessionInfo struct {
	Account         Account `json:"account"`
	CSRFToken       string  `json:"csrfToken"`
	AccessExpiresIn int     `json:"accessExpiresIn"`
	DisplayName     string  `json:"-"`
}

type IssuedSession struct {
	Info             SessionInfo
	AccessToken      string
	RefreshToken     string
	RefreshExpiresIn int
}

type Handler struct {
	Backend        Backend
	AllowedOrigins []string
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", h.logout)
	mux.HandleFunc("GET /api/v1/me", h.me)
}

func (h Handler) VerifySession(ctx context.Context, token string) (middleware.Session, error) {
	session, err := h.Backend.CurrentSession(ctx, token)
	if status.Code(err) == codes.Unauthenticated {
		return middleware.Session{}, middleware.ErrInvalidSession
	}
	if err != nil {
		return middleware.Session{}, err
	}
	if !validSessionInfo(session) {
		return middleware.Session{}, errors.New("Auth returned an invalid session")
	}
	return middleware.Session{
		UserID: session.Account.UserID, CSRFToken: session.CSRFToken, Roles: session.Account.Roles,
		DisplayName: session.DisplayName,
	}, nil
}

func (h Handler) login(w http.ResponseWriter, r *http.Request) {
	if !h.checkOrigin(w, r) {
		return
	}
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	fields, err := httpinput.DecodeObject(w, r, maxLoginBody, &body)
	if err != nil || len(fields) != 2 || fields["email"] == nil || fields["password"] == nil || !validCredentials(body.Email, body.Password) {
		httpresponse.BadRequest(w, r, "Некорректный формат email или пароля.")
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	session, err := h.Backend.Login(r.Context(), body.Email, body.Password)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests)
		return
	}
	writeSession(w, r, session)
}

func (h Handler) refresh(w http.ResponseWriter, r *http.Request) {
	if !h.checkOrigin(w, r) {
		return
	}
	token := cookieValue(r, refreshCookieName)
	if token == "" {
		httpresponse.Unauthorized(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	session, err := h.Backend.Refresh(r.Context(), token)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests)
		return
	}
	writeSession(w, r, session)
}

func (h Handler) logout(w http.ResponseWriter, r *http.Request) {
	if !h.checkOrigin(w, r) {
		return
	}
	access := cookieValue(r, middleware.AccessCookieName)
	refresh := cookieValue(r, refreshCookieName)
	if access == "" && refresh == "" {
		httpresponse.Unauthorized(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	if err := h.Backend.Logout(r.Context(), access, refresh); err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized, http.StatusForbidden)
		return
	}
	http.SetCookie(w, sessionCookie(middleware.AccessCookieName, "", accessCookiePath, -1))
	http.SetCookie(w, sessionCookie(refreshCookieName, "", refreshCookiePath, -1))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) me(w http.ResponseWriter, r *http.Request) {
	token := cookieValue(r, middleware.AccessCookieName)
	if token == "" {
		httpresponse.Unauthorized(w, r)
		return
	}
	if h.Backend == nil {
		httpresponse.Unavailable(w, r)
		return
	}
	session, err := h.Backend.CurrentSession(r.Context(), token)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusUnauthorized)
		return
	}
	if !validSessionInfo(session) {
		httpresponse.Unavailable(w, r)
		return
	}
	httpresponse.JSON(w, http.StatusOK, session)
}

func (h Handler) checkOrigin(w http.ResponseWriter, r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 1 && origins[0] != "" && origins[0] != "null" && slices.Contains(h.AllowedOrigins, origins[0]) {
		return true
	}
	httpresponse.Forbidden(w, r)
	return false
}

func cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func validCredentials(email, password string) bool {
	if !validEmail(email) {
		return false
	}
	length := utf8.RuneCountInString(password)
	return length >= 1 && length <= 128
}

func validEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func validSessionInfo(info SessionInfo) bool {
	if !httpinput.IsUUID(info.Account.UserID) || !validEmail(info.Account.Email) ||
		len(info.Account.Roles) == 0 || info.CSRFToken == "" || info.AccessExpiresIn < 1 {
		return false
	}
	for i, role := range info.Account.Roles {
		if (role != "STUDENT" && role != "ADMIN") || slices.Contains(info.Account.Roles[:i], role) {
			return false
		}
	}
	return info.Account.ProfileState == "INCOMPLETE" || info.Account.ProfileState == "COMPLETE"
}

func writeSession(w http.ResponseWriter, r *http.Request, session IssuedSession) {
	access := sessionCookie(middleware.AccessCookieName, session.AccessToken, accessCookiePath, session.Info.AccessExpiresIn)
	refresh := sessionCookie(refreshCookieName, session.RefreshToken, refreshCookiePath, session.RefreshExpiresIn)
	if session.AccessToken == "" || session.RefreshToken == "" || session.RefreshExpiresIn < 1 ||
		access.Valid() != nil || refresh.Valid() != nil || !validSessionInfo(session.Info) {
		httpresponse.Unavailable(w, r)
		return
	}
	http.SetCookie(w, access)
	http.SetCookie(w, refresh)
	httpresponse.JSON(w, http.StatusOK, session.Info)
}

func sessionCookie(name, value, path string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}
