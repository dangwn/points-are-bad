package config

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

func createSignUpTokenUrl() string {
	host := f.GetEnv("WEB_HOST_NAME", "http://localhost:3000")
	if host[len(host)-1] != '/' {
		host += "/"
	}
	return host + "signup?token="
}

func getRedisExpDays() time.Duration {
	d := f.GetEnv("REDIS_EXP_TIME", 30)
	return time.Duration(d) * 24 * time.Hour
}

const (
	EMAIL_SUBJECT string = "Points are Bad - Email Verification"
	EMAIL_BASE    string = `Welcome to Points are Bad! Please verify your email using the link below, and create your account:
	`

	EMAIL_BUFFER_SIZE int = 1000

	TOKEN_SIZE int = 40

	MATCH_CACHE_KEY_PREFIX string = "match_cache__"

	REFRESH_TOKEN_NAME    string = "X-Refresh-Token"
	REFRESH_TOKEN_MAX_AGE int    = 2592000 // 30 days
)

var (
	IS_PROD bool   = f.GetEnv("IS_PROD", false)
	API_PORT string = f.GetEnv("API_PORT", "9000")

	// SQL (PostgreSQL)
	SQL_USERNAME string = f.GetEnv("SQL_USERNAME", "test")
	SQL_PASSWORD string = f.GetEnv("SQL_PASSWORD", "password")
	SQL_HOST     string = f.GetEnv("SQL_HOST", "localhost")
	SQL_PORT     string = f.GetEnv("SQL_PORT", "5432")
	SQL_DB       string = f.GetEnv("SQL_DB_NAME", "db")

	// Redis
	REDIS_HOST     string = f.GetEnv("REDIS_HOST", "localhost")
	REDIS_PORT     int    = f.GetEnv("REDIS_PORT", 6379)
	REDIS_PASSWORD string = f.GetEnv("REDIS_PASSWORD", "")
	REDIS_DB       int    = f.GetEnv("REDIS_DB", 0)

	// RabbitMQ
	RABBITMQ_USER     string = f.GetEnv("RABBITMQ_USER", "guest")
	RABBITMQ_PASSWORD string = f.GetEnv("RABBITMQ_PASSWORD", "guest")
	RABBITMQ_HOST     string = f.GetEnv("RABBITMQ_HOST", "localhost")
	RABBITMQ_PORT     string = f.GetEnv("RABBITMQ_PORT", "5672")

	// JWT
	ACCESS_TOKEN_SECRET  []byte        = f.GetEnv("ACCESS_TOKEN_SECRET", []byte("secret"))
	ACCESS_TOKEN_EXP     time.Duration = time.Minute * time.Duration(f.GetEnv("ACCESS_TOKEN_EXPIRE_MINUTES", 30))
	REFRESH_TOKEN_SECRET []byte        = f.GetEnv("REFRESH_TOKEN_SECRET", []byte("secret"))
	REFRESH_TOKEN_EXP    time.Duration = time.Hour * 24 * time.Duration(f.GetEnv("REFRESH_TOKEN_EXPIRE_DAYS", 30))

	// Points
	NULL_PREDICTION_PENALTY int = f.GetEnv("NULL_PREDICTION_PENALTY", 10)

	// Gateway
	FRONTEND_DOMAIN    string        = f.GetEnv("FRONTEND_DOMAIN", "http://localhost:3000")
	TOP_LEVEL_DOMAIN   string        = f.GetEnv("TOP_LEVEL_DOMAIN", ".localhost:3000")
	MATCH_CACHE_EXPIRE time.Duration = 5 * time.Minute

	// Email (AWS SES)
	AWS_ACCESS_KEY_ID     string = f.GetEnv("AWS_ACCESS_KEY_ID", "")
	AWS_SECRET_ACCESS_KEY string = f.GetEnv("AWS_SECRET_ACCESS_KEY", "")
	AWS_REGION            string = f.GetEnv("AWS_REGION", "us-east-1")
	AWS_SESSION_TOKEN     string = f.GetEnv("AWS_SESSION_TOKEN", "")
	SENDER_EMAIL          string = f.GetEnv("SENDER_EMAIL", "")

	CHARS []rune = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	VERIFICATION_QUEUE_NAME string = f.GetEnv("VERIFICATION_QUEUE_NAME", "email-verify")
	SIGNUP_TOKEN_URL        string = createSignUpTokenUrl()
	TOKEN_REDIS_EXP_TIME    time.Duration = getRedisExpDays()
)
