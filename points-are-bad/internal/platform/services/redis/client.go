package redis

import (
	"context"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/redis/go-redis/v9"
)

// AbstractRedisClient defines the interface for key-value cache operations.
type AbstractRedisClient interface {
	Get(string) (string, error)
	Set(string, interface{}, time.Duration) error
	Del(...string) error
	FlushAll() error
}

// RedisClient wraps a go-redis client.
type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

// NewClient creates a RedisClient from the given config.
func NewClient(config *RedisConfig) *RedisClient {
	options := config.toRedisOptions()

	if config.Context == nil {
		config.Context = context.Background()
	}

	return &RedisClient{
		client: redis.NewClient(options),
		ctx:    config.Context,
	}
}

// Get returns the value associated with key.
func (c *RedisClient) Get(key string) (string, error) {
	return c.client.Get(c.ctx, key).Result()
}

// Set stores key with the provided value and expiration.
func (c *RedisClient) Set(key string, value interface{}, exp time.Duration) error {
	return c.client.Set(c.ctx, key, value, exp).Err()
}

// Del removes all provided keys.
func (c *RedisClient) Del(keys ...string) error {
	num, err := c.client.Del(c.ctx, keys...).Result()
	if int(num) != len(keys) && err == nil {
		return errors.RedisError("number of deleted keys does not match desired number")
	}
	return err
}

// FlushAll removes all keys from the Redis instance.
func (c *RedisClient) FlushAll() error {
	return c.client.FlushAll(c.ctx).Err()
}
