package redis

import (
	"errors"

	shared "github.com/lasagna67/mirea-match/backend/pkg/redis"
)

type Redis = shared.Redis

func NewRedis(url string) (*Redis, error) {
	if url == "" {
		return nil, errors.New("set AUTH_REDIS_URL")
	}
	return shared.NewRedis(url)
}
