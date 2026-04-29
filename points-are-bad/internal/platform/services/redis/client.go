package redis

import (
	"context"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/redis/go-redis/v9"
)

type AbstractRedisClient interface {
	Get(string) (string, error)
	Set(string, interface{}, time.Duration) error
	Del(...string) error
}

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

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

func (c *RedisClient) ResetContext(ctx ...context.Context) {
	if len(ctx) > 0 {
		c.ctx = ctx[0]
	} else {
		c.ctx = context.Background()
	}
}

func (c *RedisClient) Get(key string) (string, error) {
	return c.client.Get(c.ctx, key).Result()
}

func (c *RedisClient) Set(key string, value interface{}, exp time.Duration) error {
	return c.client.Set(c.ctx, key, value, exp).Err()
}

func (c *RedisClient) Del(keys ...string) error {
	num, err := c.client.Del(c.ctx, keys...).Result()
	if int(num) != len(keys) && err == nil {
		return errors.RedisError("number of deleted keys does not match desired number")
	}
	return err
}
