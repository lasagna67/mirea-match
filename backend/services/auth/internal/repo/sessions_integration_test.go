package repo_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/auth/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
	redisinfra "github.com/lasagna67/mirea-match/backend/services/auth/pkg/redis"
)

func TestSessionsRepositoryExpirationAndLogout(t *testing.T) {
	ctx, store, redis := openSessionsRepository(t)
	now, err := redis.Client().Time(ctx).Result()
	requireRepositoryError(t, err, nil)
	expired := createAuthSession(t, ctx, store, now.Add(-2*time.Hour), now.Add(-time.Hour))

	_, err = store.FindSession(ctx, expired.Keys.AccessHash)
	requireRepositoryError(t, err, service.ErrUnauthenticated)
	_, err = store.FindRefreshSession(ctx, expired.Keys.RefreshHash)
	requireRepositoryError(t, err, service.ErrUnauthenticated)

	refreshable := createAuthSession(t, ctx, store, now.Add(-time.Hour), now.Add(time.Hour))
	accessKey := fmt.Sprintf("auth:session:access:%x", refreshable.Keys.AccessHash)
	refreshKey := fmt.Sprintf("auth:session:refresh:%x", refreshable.Keys.RefreshHash)
	ttl, err := redis.Client().PTTL(ctx, accessKey).Result()
	requireRepositoryError(t, err, nil)
	if ttl != -2 {
		t.Fatalf("Redis retained the expired access key, PTTL = %v", ttl)
	}
	ttl, err = redis.Client().PTTL(ctx, refreshKey).Result()
	requireRepositoryError(t, err, nil)
	if ttl <= 0 || ttl > time.Hour {
		t.Fatalf("refresh key Redis PTTL = %v, want a positive TTL up to one hour", ttl)
	}

	fromRefresh, err := store.FindRefreshSession(ctx, refreshable.Keys.RefreshHash)
	requireRepositoryError(t, err, nil)
	if !fromRefresh.RefreshExpiresAt.Equal(refreshable.RefreshExpiresAt) || fromRefresh.UserID != refreshable.UserID ||
		fromRefresh.PasswordVersion != refreshable.PasswordVersion {
		t.Fatal("refresh key did not return the stored session")
	}
	requireRepositoryError(t, store.DeleteSession(ctx, nil, refreshable.Keys.RefreshHash), nil)
	requireRepositoryError(t, store.DeleteSession(ctx, nil, refreshable.Keys.RefreshHash), nil)
	_, err = store.FindRefreshSession(ctx, refreshable.Keys.RefreshHash)
	requireRepositoryError(t, err, service.ErrUnauthenticated)
}

func TestSessionsRepositoryRefreshCanOnlySucceedOnce(t *testing.T) {
	ctx, store, _ := openSessionsRepository(t)
	now := time.Now()
	original := createAuthSession(t, ctx, store, now.Add(time.Hour), now.Add(2*time.Hour))

	type rotation struct {
		session service.StoredSession
		err     error
	}
	start := make(chan struct{})
	results := make(chan rotation, 2)
	for range 2 {
		go func() {
			next := original
			next.Keys = authSessionKeys()
			<-start
			err := store.RotateSession(ctx, original.Keys, next)
			results <- rotation{session: next, err: err}
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if winner.err != nil {
		winner, loser = loser, winner
	}
	requireRepositoryError(t, winner.err, nil)
	requireRepositoryError(t, loser.err, service.ErrUnauthenticated)

	session, err := store.FindSession(ctx, winner.session.Keys.AccessHash)
	requireRepositoryError(t, err, nil)
	if !bytes.Equal(session.Keys.RefreshHash, winner.session.Keys.RefreshHash) || session.Keys.CSRFToken != winner.session.Keys.CSRFToken {
		t.Fatal("stored session does not match the winning rotation")
	}
	for _, access := range [][]byte{original.Keys.AccessHash, loser.session.Keys.AccessHash} {
		_, err := store.FindSession(ctx, access)
		requireRepositoryError(t, err, service.ErrUnauthenticated)
	}
	_, err = store.FindRefreshSession(ctx, original.Keys.RefreshHash)
	requireRepositoryError(t, err, service.ErrUnauthenticated)

	requireRepositoryError(t, store.DeleteSession(ctx, winner.session.Keys.AccessHash, nil), nil)
	_, err = store.FindSession(ctx, winner.session.Keys.AccessHash)
	requireRepositoryError(t, err, service.ErrUnauthenticated)
	_, err = store.FindRefreshSession(ctx, winner.session.Keys.RefreshHash)
	requireRepositoryError(t, err, service.ErrUnauthenticated)
}

func openSessionsRepository(t *testing.T) (context.Context, *repo.Sessions, *redisinfra.Redis) {
	t.Helper()
	url := os.Getenv("AUTH_TEST_REDIS_URL")
	if url == "" {
		t.Skip("set AUTH_TEST_REDIS_URL to run Redis integration tests")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	redis, err := redisinfra.NewRedis(url)
	requireRepositoryError(t, err, nil)
	t.Cleanup(func() { _ = redis.Close() })
	return ctx, repo.NewSessions(redis.Client()), redis
}

func createAuthSession(t *testing.T, ctx context.Context, store *repo.Sessions, accessExpiry, refreshExpiry time.Time) service.StoredSession {
	t.Helper()
	session := service.StoredSession{
		UserID:           rand.Text(),
		PasswordVersion:  sha256.Sum256([]byte("test-password-hash")),
		Keys:             authSessionKeys(),
		AccessExpiresAt:  accessExpiry.UTC().Truncate(time.Millisecond),
		RefreshExpiresAt: refreshExpiry.UTC().Truncate(time.Millisecond),
	}
	requireRepositoryError(t, store.CreateSession(ctx, session), nil)
	return session
}

func authSessionKeys() service.SessionKeys {
	access := sha256.Sum256([]byte(rand.Text()))
	refresh := sha256.Sum256([]byte(rand.Text()))
	return service.SessionKeys{AccessHash: access[:], RefreshHash: refresh[:], CSRFToken: rand.Text()}
}
