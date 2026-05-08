package config

import f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"

var (
	// Redis
	RedisHost     string = f.GetEnv("REDIS_HOST", "localhost")
	RedisPort     int    = f.GetEnv("REDIS_PORT", 6379)
	RedisPassword string = f.GetEnv("REDIS_PASSWORD", "")
	RedisDB       int    = f.GetEnv("REDIS_DB", 0)
)
