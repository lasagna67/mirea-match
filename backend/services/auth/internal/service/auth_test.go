package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRegisterValidatesInput(t *testing.T) {
	tests := []struct {
		name, email, password string
		role                  Role
	}{
		{"admin role", "user@example.test", "test-password", RoleAdmin},
		{"missing role", "user@example.test", "test-password", ""},
		{"unknown role", "user@example.test", "test-password", Role("other")},
		{"invalid email", "User <user@example.test>", "test-password", RoleStudent},
		{"short password", "user@example.test", "пароль", RoleStudent},
		{"long password", "user@example.test", strings.Repeat("ж", 129), RoleStudent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := NewAuth(nil, nil)
			_, err := auth.Register(t.Context(), tt.email, tt.password, tt.role)
			requireAuthError(t, err, ErrInvalidInput)
		})
	}
}

func TestRegisterStoresHashedPassword(t *testing.T) {
	for _, role := range []Role{RoleStudent, RoleTeacher} {
		t.Run(string(role), func(t *testing.T) {
			const email, password = "user@example.test", "пароль-1"
			wantUser := User{ID: "user-id", Email: email, Role: role}
			auth := newStubAuth(authStoreStub{
				createUser: func(gotEmail, hash string, gotRole Role) (User, error) {
					if gotEmail != email || gotRole != role || hash == password || !matchesPassword(password, hash) {
						t.Fatal("repository received incorrect registration data")
					}
					return wantUser, nil
				},
			})
			user, err := auth.Register(t.Context(), " "+email+" ", password, role)
			requireAuthError(t, err, nil)
			if user != wantUser {
				t.Fatalf("registered user = %+v, want %+v", user, wantUser)
			}
		})
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	hash := authTestPasswordHash(t, "correct-password")
	tests := []struct {
		name, email, password string
		lookupErr, wantErr    error
	}{
		{"invalid input", "invalid-email", "correct-password", nil, ErrInvalidInput},
		{"wrong password", "user@example.test", "wrong-password", nil, ErrUnauthenticated},
		{"missing account", "user@example.test", "correct-password", ErrUnauthenticated, ErrUnauthenticated},
		{"lookup canceled", "user@example.test", "correct-password", context.Canceled, context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := newStubAuth(authStoreStub{
				findCredentials: func(string) (Credentials, error) {
					if errors.Is(tt.wantErr, ErrInvalidInput) {
						t.Fatal("invalid input reached the repository")
					}
					if tt.lookupErr != nil {
						return Credentials{}, tt.lookupErr
					}
					return Credentials{PasswordHash: hash}, nil
				},
			})
			got, err := auth.Login(t.Context(), tt.email, tt.password)
			requireAuthError(t, err, tt.wantErr)
			if got != (IssuedSession{}) {
				t.Fatal("failed login returned a session")
			}
		})
	}
}

func TestLoginIssuesSessionForDatabaseAdmin(t *testing.T) {
	const email, password = "admin@example.test", "test-password"
	credentials := Credentials{
		User:         User{ID: "admin-id", Email: email, Role: RoleAdmin},
		PasswordHash: authTestPasswordHash(t, password),
	}
	var savedKeys SessionKeys
	auth := newStubAuth(authStoreStub{
		findCredentials: func(gotEmail string) (Credentials, error) {
			if gotEmail != email {
				t.Fatalf("credentials lookup received %q", gotEmail)
			}
			return credentials, nil
		},
		findCredentialsByID: func(id string) (Credentials, error) {
			if id != credentials.ID {
				t.Fatalf("credentials lookup received ID %q", id)
			}
			return credentials, nil
		},
		createSession: func(got StoredSession) error {
			if got.UserID != credentials.ID || got.PasswordVersion != sha256.Sum256([]byte(credentials.PasswordHash)) {
				t.Fatal("session creation received incorrect credentials")
			}
			savedKeys = got.Keys
			return nil
		},
	})
	start := time.Now()
	issued, err := auth.Login(t.Context(), " "+email+" ", password)
	requireAuthError(t, err, nil)
	finish := time.Now()
	if issued.User != credentials.User || issued.CSRFToken != savedKeys.CSRFToken || issued.CSRFToken == "" {
		t.Fatal("login returned incorrect session data")
	}
	assertTokenDigest(t, issued.AccessToken, savedKeys.AccessHash)
	assertTokenDigest(t, issued.RefreshToken, savedKeys.RefreshHash)
	if issued.AccessToken == issued.RefreshToken {
		t.Fatal("access and refresh tokens are identical")
	}
	assertExpiry(t, issued.AccessExpiresAt, start, finish, 15*time.Minute)
	assertExpiry(t, issued.RefreshExpiresAt, start, finish, 30*24*time.Hour)
}

func TestRefreshRotatesSession(t *testing.T) {
	previous := newToken()
	credentials := Credentials{User: User{ID: "user-id"}, PasswordHash: "test-hash"}
	refreshExpiry := time.Now().Add(time.Minute).UTC().Truncate(time.Millisecond)
	old := StoredSession{
		UserID:           credentials.ID,
		PasswordVersion:  sha256.Sum256([]byte(credentials.PasswordHash)),
		Keys:             SessionKeys{AccessHash: tokenHash(newToken()), RefreshHash: tokenHash(previous)},
		RefreshExpiresAt: refreshExpiry,
	}
	var savedKeys SessionKeys
	auth := newStubAuth(authStoreStub{
		findRefreshSession: func(hash []byte) (StoredSession, error) {
			assertTokenDigest(t, previous, hash)
			return old, nil
		},
		findCredentialsByID: func(id string) (Credentials, error) {
			if id != credentials.ID {
				t.Fatalf("credentials lookup received ID %q", id)
			}
			return credentials, nil
		},
		rotateSession: func(previousKeys SessionKeys, next StoredSession) error {
			if !bytes.Equal(previousKeys.AccessHash, old.Keys.AccessHash) || !bytes.Equal(previousKeys.RefreshHash, old.Keys.RefreshHash) {
				t.Fatal("incorrect session keys selected for rotation")
			}
			if !next.AccessExpiresAt.Equal(refreshExpiry) || !next.RefreshExpiresAt.Equal(refreshExpiry) {
				t.Fatal("rotation did not respect absolute session expiration")
			}
			savedKeys = next.Keys
			return nil
		},
	})
	issued, err := auth.Refresh(t.Context(), previous)
	requireAuthError(t, err, nil)
	if issued.User != credentials.User || issued.RefreshToken == previous || issued.CSRFToken != savedKeys.CSRFToken {
		t.Fatal("refresh did not return the rotated session")
	}
	assertTokenDigest(t, issued.AccessToken, savedKeys.AccessHash)
	assertTokenDigest(t, issued.RefreshToken, savedKeys.RefreshHash)
}

func TestPasswordChangeRevokesOldAccessAndRefreshTokens(t *testing.T) {
	token := newToken()
	session := StoredSession{
		UserID:          "user-id",
		PasswordVersion: sha256.Sum256([]byte("previous-password-hash")),
	}
	auth := newStubAuth(authStoreStub{
		findSession:        func([]byte) (StoredSession, error) { return session, nil },
		findRefreshSession: func([]byte) (StoredSession, error) { return session, nil },
		findCredentialsByID: func(id string) (Credentials, error) {
			return Credentials{User: User{ID: id}, PasswordHash: "updated-password-hash"}, nil
		},
	})
	_, err := auth.CurrentSession(t.Context(), token)
	requireAuthError(t, err, ErrUnauthenticated)
	_, err = auth.Refresh(t.Context(), token)
	requireAuthError(t, err, ErrUnauthenticated)
}

func TestSessionMethodsValidateTokens(t *testing.T) {
	auth := NewAuth(nil, nil)
	_, err := auth.Refresh(t.Context(), "")
	requireAuthError(t, err, ErrUnauthenticated)
	_, err = auth.CurrentSession(t.Context(), "invalid-token")
	requireAuthError(t, err, ErrUnauthenticated)
	requireAuthError(t, auth.Logout(t.Context(), "invalid-token", ""), ErrUnauthenticated)
}

func TestCurrentSessionAndLogoutUseTokenDigests(t *testing.T) {
	access, refresh := newToken(), newToken()
	wantSession := Session{User: User{ID: "user-id"}}
	auth := newStubAuth(authStoreStub{
		findSession: func(accessHash []byte) (StoredSession, error) {
			assertTokenDigest(t, access, accessHash)
			return StoredSession{
				UserID:          wantSession.User.ID,
				PasswordVersion: sha256.Sum256([]byte("test-hash")),
			}, nil
		},
		findCredentialsByID: func(id string) (Credentials, error) {
			return Credentials{User: User{ID: id}, PasswordHash: "test-hash"}, nil
		},
		deleteSession: func(accessHash, refreshHash []byte) error {
			if accessHash != nil {
				t.Fatal("logout should pass nil for the missing access token")
			}
			assertTokenDigest(t, refresh, refreshHash)
			return nil
		},
	})
	session, err := auth.CurrentSession(t.Context(), access)
	requireAuthError(t, err, nil)
	if session != wantSession {
		t.Fatal("current session did not return the repository result")
	}
	requireAuthError(t, auth.Logout(t.Context(), "", refresh), nil)
}

func TestChangePasswordVerifiesSessionAndCurrentPassword(t *testing.T) {
	const current, next = "old-password", "new-password"
	access := newToken()
	user := User{ID: "user-id", Email: "user@example.test"}
	oldHash := authTestPasswordHash(t, current)
	tests := []struct {
		name, current, next string
		sessionErr, wantErr error
	}{
		{"success", current, next, nil, nil},
		{"wrong password", "wrong-password", next, nil, ErrUnauthenticated},
		{"expired session", current, next, ErrUnauthenticated, ErrUnauthenticated},
		{"invalid new password", current, "short", nil, ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated := false
			auth := newStubAuth(authStoreStub{
				findSession: func(hash []byte) (StoredSession, error) {
					if errors.Is(tt.wantErr, ErrInvalidInput) {
						t.Fatal("invalid input reached the repository")
					}
					assertTokenDigest(t, access, hash)
					return StoredSession{UserID: user.ID, PasswordVersion: sha256.Sum256([]byte(oldHash))}, tt.sessionErr
				},
				findCredentialsByID: func(id string) (Credentials, error) {
					if id != user.ID || tt.sessionErr != nil {
						t.Fatal("credentials lookup did not use an authenticated session")
					}
					return Credentials{User: user, PasswordHash: oldHash}, nil
				},
				updatePassword: func(id, previousHash, newHash string) error {
					updated = true
					if id != user.ID || previousHash != oldHash || newHash == next || !matchesPassword(next, newHash) {
						t.Fatal("password update received incorrect data")
					}
					return nil
				},
			})
			err := auth.ChangePassword(t.Context(), access, tt.current, tt.next)
			requireAuthError(t, err, tt.wantErr)
			if updated != (tt.wantErr == nil) {
				t.Fatalf("password updated = %t with error %v", updated, err)
			}
		})
	}
}

type authStoreStub struct {
	createUser          func(string, string, Role) (User, error)
	findCredentials     func(string) (Credentials, error)
	findCredentialsByID func(string) (Credentials, error)
	createSession       func(StoredSession) error
	findSession         func([]byte) (StoredSession, error)
	findRefreshSession  func([]byte) (StoredSession, error)
	rotateSession       func(SessionKeys, StoredSession) error
	deleteSession       func([]byte, []byte) error
	updatePassword      func(string, string, string) error
}

func newStubAuth(stub authStoreStub) *Auth {
	return NewAuth(stub, stub)
}

func (s authStoreStub) CreateUser(_ context.Context, email, hash string, role Role) (User, error) {
	return s.createUser(email, hash, role)
}

func (s authStoreStub) FindCredentials(_ context.Context, email string) (Credentials, error) {
	return s.findCredentials(email)
}

func (s authStoreStub) FindCredentialsByID(_ context.Context, id string) (Credentials, error) {
	return s.findCredentialsByID(id)
}

func (s authStoreStub) ListStudentIDs(context.Context, string, string, string, int) ([]string, error) {
	return nil, nil
}

func (s authStoreStub) CreateSession(_ context.Context, session StoredSession) error {
	return s.createSession(session)
}

func (s authStoreStub) FindSession(_ context.Context, access []byte) (StoredSession, error) {
	return s.findSession(access)
}

func (s authStoreStub) FindRefreshSession(_ context.Context, refresh []byte) (StoredSession, error) {
	return s.findRefreshSession(refresh)
}

func (s authStoreStub) RotateSession(_ context.Context, previous SessionKeys, session StoredSession) error {
	return s.rotateSession(previous, session)
}

func (s authStoreStub) DeleteSession(_ context.Context, access, refresh []byte) error {
	return s.deleteSession(access, refresh)
}

func (s authStoreStub) UpdatePassword(_ context.Context, id, oldHash, newHash string) error {
	return s.updatePassword(id, oldHash, newHash)
}

func authTestPasswordHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := hashPassword(password)
	requireAuthError(t, err, nil)
	return hash
}

func requireAuthError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}

func assertTokenDigest(t *testing.T, token string, got []byte) {
	t.Helper()
	want := sha256.Sum256([]byte(token))
	if token == "" || !bytes.Equal(got, want[:]) {
		t.Fatal("repository token digest does not match the issued token")
	}
}

func assertExpiry(t *testing.T, got, start, finish time.Time, lifetime time.Duration) {
	t.Helper()
	if got.Before(start.Truncate(time.Millisecond).Add(lifetime)) || got.After(finish.Add(lifetime)) {
		t.Fatalf("expiration = %v, want a lifetime of %v", got, lifetime)
	}
}
