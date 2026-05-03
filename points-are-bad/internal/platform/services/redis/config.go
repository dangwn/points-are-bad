package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// RedisConfig holds Redis connection parameters.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int

	Context context.Context
}

func (c *RedisConfig) toRedisOptions() *redis.Options {
	return &redis.Options{
		Addr:     fmt.Sprintf("%s:%v", c.Host, c.Port),
		Password: c.Password,
		DB:       c.DB,
	}
}
