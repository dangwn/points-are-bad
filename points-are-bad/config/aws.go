package config

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	// Email (AWS SES)
	AWSAccessKeyID     string = f.GetEnv("AWS_ACCESS_KEY_ID", "")
	AWSSecretAccessKey string = f.GetEnv("AWS_SECRET_ACCESS_KEY", "")
	AWSRegion          string = f.GetEnv("AWS_REGION", "us-east-1")
	AWSSessionToken    string = f.GetEnv("AWS_SESSION_TOKEN", "")
	SenderEmail        string = f.GetEnv("SENDER_EMAIL", "")

	Chars = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	TokenRedisExpTime time.Duration = redisExpDays()
)

func redisExpDays() time.Duration {
	d := f.GetEnv("REDIS_EXP_TIME", 30)
	return time.Duration(d) * 24 * time.Hour
}
