package repo

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
	"github.com/redis/go-redis/v9"
)

const (
	accessKeyPrefix  = "auth:session:access:"
	refreshKeyPrefix = "auth:session:refresh:"
)

type Sessions struct {
	client *redis.Client
}

func NewSessions(client *redis.Client) *Sessions {
	return &Sessions{client: client}
}

// Write both token indexes as one operation. Rotation consumes the previous refresh key.
var saveSession = redis.NewScript(`
	if #KEYS == 4 and redis.call('EXISTS', KEYS[4]) == 0 then
		return 0
	end
	if redis.call('EXISTS', KEYS[1], KEYS[2]) > 0 then
		return redis.error_reply('session token collision')
	end
	redis.call('SET', KEYS[1], ARGV[1], 'PXAT', ARGV[2])
	redis.call('SET', KEYS[2], ARGV[1], 'PXAT', ARGV[3])
	if #KEYS == 4 then
		redis.call('DEL', KEYS[3], KEYS[4])
	end
	return 1
`)

func (r *Sessions) CreateSession(ctx context.Context, session service.StoredSession) error {
	return r.writeSession(ctx, session)
}

func (r *Sessions) FindSession(ctx context.Context, accessHash []byte) (service.StoredSession, error) {
	return r.readSession(ctx, accessKeyPrefix+hex.EncodeToString(accessHash))
}

func (r *Sessions) FindRefreshSession(ctx context.Context, refreshHash []byte) (service.StoredSession, error) {
	return r.readSession(ctx, refreshKeyPrefix+hex.EncodeToString(refreshHash))
}

func (r *Sessions) RotateSession(ctx context.Context, previous service.SessionKeys, session service.StoredSession) error {
	return r.writeSession(ctx, session, sessionKeys(previous)...)
}

func (r *Sessions) DeleteSession(ctx context.Context, accessHash, refreshHash []byte) error {
	keys := sessionKeys(service.SessionKeys{AccessHash: accessHash, RefreshHash: refreshHash})
	var deleteKeys []string
	for _, key := range keys {
		session, err := r.readSession(ctx, key)
		if errors.Is(err, service.ErrUnauthenticated) {
			continue
		}
		if err != nil {
			return err
		}
		deleteKeys = append(deleteKeys, sessionKeys(session.Keys)...)
	}
	if len(deleteKeys) > 0 {
		if err := r.client.Del(ctx, deleteKeys...).Err(); err != nil {
			return fmt.Errorf("delete Redis session: %w", err)
		}
	}
	return nil
}

func (r *Sessions) readSession(ctx context.Context, key string) (service.StoredSession, error) {
	raw, err := r.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return service.StoredSession{}, service.ErrUnauthenticated
	}
	if err != nil {
		return service.StoredSession{}, fmt.Errorf("read Redis session: %w", err)
	}
	var session service.StoredSession
	if err := json.Unmarshal(raw, &session); err != nil {
		return service.StoredSession{}, fmt.Errorf("decode Redis session: %w", err)
	}
	return session, nil
}

func (r *Sessions) writeSession(ctx context.Context, session service.StoredSession, previousKeys ...string) error {
	raw, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("encode Redis session: %w", err)
	}
	keys := append(sessionKeys(session.Keys), previousKeys...)
	written, err := saveSession.Run(ctx, r.client, keys, raw, session.AccessExpiresAt.UnixMilli(), session.RefreshExpiresAt.UnixMilli()).Int()
	if err != nil {
		return fmt.Errorf("write Redis session: %w", err)
	}
	if written == 0 {
		return service.ErrUnauthenticated
	}
	return nil
}

func sessionKeys(keys service.SessionKeys) []string {
	return []string{
		accessKeyPrefix + hex.EncodeToString(keys.AccessHash),
		refreshKeyPrefix + hex.EncodeToString(keys.RefreshHash),
	}
}
