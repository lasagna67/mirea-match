package redis

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

func NewRedis(url string) (*Redis, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, errors.New("invalid Redis connection configuration")
	}
	return &Redis{client: redis.NewClient(options)}, nil
}

func (r *Redis) Client() *redis.Client {
	return r.client
}

func (r *Redis) Healthy(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Close() error {
	return r.client.Close()
}
