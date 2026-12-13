package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Role string

const (
	RoleStudent Role = "student"
	RoleTeacher Role = "teacher"
	RoleAdmin   Role = "admin"

	accessLifetime  = 15 * time.Minute
	refreshLifetime = 30 * 24 * time.Hour
	tokenSize       = 32
)

var (
	ErrInvalidInput       = errors.New("invalid email, password or role")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrUnauthenticated    = errors.New("invalid credentials or session")
	ErrInvalidStudentPage = errors.New("invalid student page")
)

type User struct {
	ID        string
	Email     string
	Role      Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Credentials struct {
	User
	PasswordHash string
}

type Session struct {
	User             User
	CSRFToken        string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type IssuedSession struct {
	Session
	AccessToken  string
	RefreshToken string
}

type SessionKeys struct {
	AccessHash  []byte
	RefreshHash []byte
	CSRFToken   string
}

type StoredSession struct {
	UserID           string
	PasswordVersion  [sha256.Size]byte
	Keys             SessionKeys
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type UserStore interface {
	CreateUser(ctx context.Context, email, passwordHash string, role Role) (User, error)
	FindCredentials(ctx context.Context, email string) (Credentials, error)
	FindCredentialsByID(ctx context.Context, userID string) (Credentials, error)
	UpdatePassword(ctx context.Context, userID, oldHash, newHash string) error
	ListStudentIDs(ctx context.Context, viewerID, afterID, candidateID string, limit int) ([]string, error)
}

type SessionStore interface {
	CreateSession(ctx context.Context, session StoredSession) error
	FindSession(ctx context.Context, accessHash []byte) (StoredSession, error)
	FindRefreshSession(ctx context.Context, refreshHash []byte) (StoredSession, error)
	RotateSession(ctx context.Context, previous SessionKeys, session StoredSession) error
	DeleteSession(ctx context.Context, accessHash, refreshHash []byte) error
}

type Auth struct {
	users    UserStore
	sessions SessionStore
}

func NewAuth(users UserStore, sessions SessionStore) *Auth {
	return &Auth{users: users, sessions: sessions}
}

func (a *Auth) ListStudentIDs(ctx context.Context, viewerID, afterID, candidateID string, limit int) ([]string, bool, error) {
	if !validUserID(viewerID) || (afterID != "" && !validUserID(afterID)) ||
		(candidateID != "" && !validUserID(candidateID)) || limit < 1 || limit > 100 {
		return nil, false, ErrInvalidStudentPage
	}
	ids, err := a.users.ListStudentIDs(ctx, viewerID, afterID, candidateID, limit+1)
	if err != nil {
		return nil, false, err
	}
	if len(ids) > limit {
		return ids[:limit], true, nil
	}
	return ids, false, nil
}

func validUserID(value string) bool {
	var id pgtype.UUID
	return id.Scan(value) == nil && strings.EqualFold(value, id.String())
}

func (a *Auth) Register(ctx context.Context, email, password string, role Role) (User, error) {
	email = strings.TrimSpace(email)
	if !validEmail(email) || !validPassword(password, 8) || (role != RoleStudent && role != RoleTeacher) {
		return User{}, ErrInvalidInput
	}

	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	return a.users.CreateUser(ctx, email, hash, role)
}

func (a *Auth) Login(ctx context.Context, email, password string) (IssuedSession, error) {
	email = strings.TrimSpace(email)
	if !validEmail(email) || !validPassword(password, 1) {
		return IssuedSession{}, ErrInvalidInput
	}

	credentials, err := a.users.FindCredentials(ctx, email)
	if err != nil && !errors.Is(err, ErrUnauthenticated) {
		return IssuedSession{}, err
	}
	if !matchesPassword(password, credentials.PasswordHash) || err != nil {
		return IssuedSession{}, ErrUnauthenticated
	}

	issued, keys := newSessionTokens()
	now := sessionTime()
	session := StoredSession{
		UserID:           credentials.ID,
		PasswordVersion:  sha256.Sum256([]byte(credentials.PasswordHash)),
		Keys:             keys,
		AccessExpiresAt:  now.Add(accessLifetime),
		RefreshExpiresAt: now.Add(refreshLifetime),
	}
	current, err := a.sessionCredentials(ctx, session)
	if err != nil {
		return IssuedSession{}, err
	}
	if err := a.sessions.CreateSession(ctx, session); err != nil {
		return IssuedSession{}, err
	}
	issued.Session = session.withUser(current.User)
	return issued, nil
}

func (a *Auth) Refresh(ctx context.Context, refreshToken string) (IssuedSession, error) {
	hash := tokenHash(refreshToken)
	if hash == nil {
		return IssuedSession{}, ErrUnauthenticated
	}
	session, err := a.sessions.FindRefreshSession(ctx, hash)
	if err != nil {
		return IssuedSession{}, err
	}
	credentials, err := a.sessionCredentials(ctx, session)
	if err != nil {
		return IssuedSession{}, err
	}

	issued, keys := newSessionTokens()
	previous := session.Keys
	session.Keys = keys
	session.AccessExpiresAt = sessionTime().Add(accessLifetime)
	if session.AccessExpiresAt.After(session.RefreshExpiresAt) {
		session.AccessExpiresAt = session.RefreshExpiresAt
	}
	if err := a.sessions.RotateSession(ctx, previous, session); err != nil {
		return IssuedSession{}, err
	}
	issued.Session = session.withUser(credentials.User)
	return issued, nil
}

func (a *Auth) Logout(ctx context.Context, accessToken, refreshToken string) error {
	accessHash, refreshHash := tokenHash(accessToken), tokenHash(refreshToken)
	if accessHash == nil && refreshHash == nil {
		return ErrUnauthenticated
	}
	return a.sessions.DeleteSession(ctx, accessHash, refreshHash)
}

func (a *Auth) CurrentSession(ctx context.Context, accessToken string) (Session, error) {
	session, credentials, err := a.accessCredentials(ctx, accessToken)
	if err != nil {
		return Session{}, err
	}
	return session.withUser(credentials.User), nil
}

func (a *Auth) ChangePassword(ctx context.Context, accessToken, currentPassword, newPassword string) error {
	if !validPassword(currentPassword, 1) || !validPassword(newPassword, 8) {
		return ErrInvalidInput
	}

	_, credentials, err := a.accessCredentials(ctx, accessToken)
	if err != nil {
		return err
	}
	if !matchesPassword(currentPassword, credentials.PasswordHash) {
		return ErrUnauthenticated
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	return a.users.UpdatePassword(ctx, credentials.ID, credentials.PasswordHash, hash)
}

func (a *Auth) accessCredentials(ctx context.Context, accessToken string) (StoredSession, Credentials, error) {
	hash := tokenHash(accessToken)
	if hash == nil {
		return StoredSession{}, Credentials{}, ErrUnauthenticated
	}
	session, err := a.sessions.FindSession(ctx, hash)
	if err != nil {
		return StoredSession{}, Credentials{}, err
	}
	credentials, err := a.sessionCredentials(ctx, session)
	return session, credentials, err
}

// Compare with current credentials so rotating a token cannot bypass password revocation.
func (a *Auth) sessionCredentials(ctx context.Context, session StoredSession) (Credentials, error) {
	credentials, err := a.users.FindCredentialsByID(ctx, session.UserID)
	if err != nil {
		return Credentials{}, err
	}
	if sha256.Sum256([]byte(credentials.PasswordHash)) != session.PasswordVersion {
		return Credentials{}, ErrUnauthenticated
	}
	return credentials, nil
}

func (s StoredSession) withUser(user User) Session {
	return Session{
		User:             user,
		CSRFToken:        s.Keys.CSRFToken,
		AccessExpiresAt:  s.AccessExpiresAt,
		RefreshExpiresAt: s.RefreshExpiresAt,
	}
}

func sessionTime() time.Time {
	return time.Now().UTC().Truncate(time.Millisecond)
}

func validEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func newSessionTokens() (IssuedSession, SessionKeys) {
	issued := IssuedSession{AccessToken: newToken(), RefreshToken: newToken()}
	return issued, SessionKeys{
		AccessHash: tokenHash(issued.AccessToken), RefreshHash: tokenHash(issued.RefreshToken), CSRFToken: newToken(),
	}
}

func newToken() string {
	var bytes [tokenSize]byte
	rand.Read(bytes[:])
	return base64.RawURLEncoding.EncodeToString(bytes[:])
}

func tokenHash(token string) []byte {
	if len(token) != base64.RawURLEncoding.EncodedLen(tokenSize) {
		return nil
	}
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
