package repo_test

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
)

func TestUsersRepository(t *testing.T) {
	ctx, store, pool := openUsersRepository(t)
	credentials := createAuthUser(t, ctx, store, pool)
	user := credentials.User
	if user.ID == "" || user.Role != service.RoleTeacher || user.CreatedAt.IsZero() || !user.UpdatedAt.Equal(user.CreatedAt) {
		t.Fatalf("unexpected user fields: %+v", user)
	}
	if user.Email != strings.ToLower(user.Email) {
		t.Fatalf("stored email = %q, want lowercase", user.Email)
	}

	found, err := store.FindCredentials(ctx, strings.ToUpper(user.Email))
	requireRepositoryError(t, err, nil)
	if found.User != user || found.PasswordHash != credentials.PasswordHash {
		t.Fatal("case-insensitive lookup returned incorrect credentials")
	}
	_, err = store.CreateUser(ctx, strings.ToUpper(user.Email), "other-hash", service.RoleStudent)
	requireRepositoryError(t, err, service.ErrEmailTaken)
	_, err = store.FindCredentials(ctx, "missing-"+user.Email)
	requireRepositoryError(t, err, service.ErrUnauthenticated)
}

func TestUsersRepositoryPasswordUpdate(t *testing.T) {
	ctx, store, pool := openUsersRepository(t)
	user := createAuthUser(t, ctx, store, pool)

	const newHash = "changed-password-hash"
	requireRepositoryError(t, store.UpdatePassword(ctx, user.ID, "stale-password-hash", newHash), service.ErrUnauthenticated)
	found, err := store.FindCredentialsByID(ctx, user.ID)
	requireRepositoryError(t, err, nil)
	if found.PasswordHash != user.PasswordHash || !found.UpdatedAt.Equal(user.UpdatedAt) {
		t.Fatal("stale password update modified the account")
	}

	requireRepositoryError(t, store.UpdatePassword(ctx, user.ID, user.PasswordHash, newHash), nil)
	found, err = store.FindCredentialsByID(ctx, user.ID)
	requireRepositoryError(t, err, nil)
	if found.PasswordHash != newHash || !found.UpdatedAt.After(user.UpdatedAt) {
		t.Fatal("password update did not persist the new hash and timestamp")
	}
}

func TestListStudentIDs(t *testing.T) {
	ctx, store, pool := openUsersRepository(t)
	viewer := createUserWithRole(t, ctx, store, pool, service.RoleStudent)
	nonStudent := createUserWithRole(t, ctx, store, pool, service.RoleTeacher)
	want := []string{
		createUserWithRole(t, ctx, store, pool, service.RoleStudent).ID,
		createUserWithRole(t, ctx, store, pool, service.RoleStudent).ID,
	}
	slices.Sort(want)
	auth := service.NewAuth(store, nil)
	var found []string
	after := ""
	for {
		ids, more, err := auth.ListStudentIDs(ctx, viewer.ID, after, "", 1)
		requireRepositoryError(t, err, nil)
		if len(ids) == 1 {
			after = ids[0]
			if after == viewer.ID || after == nonStudent.ID {
				t.Fatalf("unexpected candidate ID %s", after)
			}
			if slices.Contains(want, after) {
				found = append(found, after)
			}
		}
		if !more {
			break
		}
	}
	if !slices.Equal(found, want) {
		t.Fatalf("student IDs = %v, want %v", found, want)
	}
	for _, candidate := range []string{want[0], nonStudent.ID} {
		ids, more, err := auth.ListStudentIDs(ctx, viewer.ID, "", candidate, 1)
		requireRepositoryError(t, err, nil)
		if more || candidate == want[0] && !slices.Equal(ids, []string{candidate}) || candidate == nonStudent.ID && len(ids) != 0 {
			t.Fatalf("exact candidate %s returned %v, hasMore=%v", candidate, ids, more)
		}
	}
}

func openUsersRepository(t *testing.T) (context.Context, *repo.Users, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("AUTH_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set AUTH_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid Auth test DSN")
	}
	t.Cleanup(pool.Close)
	return ctx, repo.NewUsers(pool), pool
}

func createAuthUser(t *testing.T, ctx context.Context, store *repo.Users, pool *pgxpool.Pool) service.Credentials {
	t.Helper()
	return createUserWithRole(t, ctx, store, pool, service.RoleTeacher)
}

func createUserWithRole(t *testing.T, ctx context.Context, store *repo.Users, pool *pgxpool.Pool, role service.Role) service.Credentials {
	t.Helper()
	const hash = "test-password-hash"
	email := rand.Text() + "@EXAMPLE.TEST"
	user, err := store.CreateUser(ctx, email, hash, role)
	requireRepositoryError(t, err, nil)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1::text::uuid", user.ID); err != nil {
			t.Errorf("clean up repository test user: %v", err)
		}
	})
	return service.Credentials{User: user, PasswordHash: hash}
}

func requireRepositoryError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}
