package config

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	Chars = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	TokenRedisExpTime time.Duration = redisExpDays()
)

func redisExpDays() time.Duration {
	d := f.GetEnv("REDIS_EXP_TIME", 30)
	return time.Duration(d) * 24 * time.Hour
}
