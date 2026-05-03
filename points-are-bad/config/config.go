package config

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

const (
	EmailSubject string = "Points are Bad - Email Verification"
	EmailBase    string = `Welcome to Points are Bad! Please verify your email using the link below, and create your account:
	`

	EmailBufferSize int = 1000

	TokenSize int = 40

	MatchCacheKeyPrefix string = "match_cache__"

	RefreshTokenName   string = "X-Refresh-Token"
	RefreshTokenMaxAge int    = 2592000 // 30 days
)

var (
	IsProd  bool   = f.GetEnv("IS_PROD", false)
	APIPort string = f.GetEnv("API_PORT", "9000")

	// SQL (PostgreSQL)
	SQLUsername string = f.GetEnv("SQL_USERNAME", "test")
	SQLPassword string = f.GetEnv("SQL_PASSWORD", "password")
	SQLHost     string = f.GetEnv("SQL_HOST", "localhost")
	SQLPort     string = f.GetEnv("SQL_PORT", "5432")
	SQLDB       string = f.GetEnv("SQL_DB_NAME", "db")

	// Redis
	RedisHost     string = f.GetEnv("REDIS_HOST", "localhost")
	RedisPort     int    = f.GetEnv("REDIS_PORT", 6379)
	RedisPassword string = f.GetEnv("REDIS_PASSWORD", "")
	RedisDB       int    = f.GetEnv("REDIS_DB", 0)

	// RabbitMQ
	RabbitMQUser     string = f.GetEnv("RABBITMQ_USER", "guest")
	RabbitMQPassword string = f.GetEnv("RABBITMQ_PASSWORD", "guest")
	RabbitMQHost     string = f.GetEnv("RABBITMQ_HOST", "localhost")
	RabbitMQPort     string = f.GetEnv("RABBITMQ_PORT", "5672")

	// Points
	NullPredictionPenalty int = f.GetEnv("NULL_PREDICTION_PENALTY", 10)

	// JWT (gateway token decoding)
	AccessTokenSecret []byte = f.GetEnv("ACCESS_TOKEN_SECRET", []byte("secret"))

	// Gateway
	FrontendDomain   string        = f.GetEnv("FRONTEND_DOMAIN", "http://localhost:3000")
	TopLevelDomain   string        = f.GetEnv("TOP_LEVEL_DOMAIN", ".localhost:3000")
	MatchCacheExpire time.Duration = 5 * time.Minute

	// Email (AWS SES)
	AWSAccessKeyID     string = f.GetEnv("AWS_ACCESS_KEY_ID", "")
	AWSSecretAccessKey string = f.GetEnv("AWS_SECRET_ACCESS_KEY", "")
	AWSRegion          string = f.GetEnv("AWS_REGION", "us-east-1")
	AWSSessionToken    string = f.GetEnv("AWS_SESSION_TOKEN", "")
	SenderEmail        string = f.GetEnv("SENDER_EMAIL", "")

	Chars []rune = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	VerificationQueueName string        = f.GetEnv("VERIFICATION_QUEUE_NAME", "email-verify")
	SignupTokenURL        string        = createSignUpTokenURL()
	TokenRedisExpTime     time.Duration = redisExpDays()
)

func createSignUpTokenURL() string {
	host := f.GetEnv("WEB_HOST_NAME", "http://localhost:3000")
	if host[len(host)-1] != '/' {
		host += "/"
	}
	return host + "signup?token="
}

func redisExpDays() time.Duration {
	d := f.GetEnv("REDIS_EXP_TIME", 30)
	return time.Duration(d) * 24 * time.Hour
}
