package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func SaveToBlacklist(ctx context.Context, rdb *redis.Client, token string, expiration time.Duration) error {
	key := "blacklist:" + token
	return rdb.Set(ctx, key, "1", expiration).Err()
}

func IsBlacklisted(ctx context.Context, rdb *redis.Client, token string) (bool, error) {
	key := "blacklist:" + token
	n, err := rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
