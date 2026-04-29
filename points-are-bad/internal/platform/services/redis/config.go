package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int

	Context context.Context
}

func (c *RedisConfig) toRedisOptions() *redis.Options {
	addr := fmt.Sprintf("%s:%v", c.Host, c.Port)

	return &redis.Options{
		Addr:     addr,
		Password: c.Password,
		DB:       c.DB,
	}
}
