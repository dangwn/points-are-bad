package auth

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	IS_PROD bool = f.GetEnv("IS_PROD", false)

	ACCESS_TOKEN_SECRET []byte        = f.GetEnv("ACCESS_TOKEN_SECRET", []byte("secret"))
	ACCESS_TOKEN_EXP    time.Duration = time.Minute * time.Duration(f.GetEnv(
		"ACCESS_TOKEN_EXPIRE_MINUTES", 30,
	))

	RABBITMQ_USER     string = f.GetEnv("RABBITMQ_USER", "guest")
	RABBITMQ_PASSWORD string = f.GetEnv("RABBITMQ_PASSWORD", "guest")
	RABBITMQ_HOST     string = f.GetEnv("RABBITMQ_HOST", "localhost")
	RABBITMQ_PORT     string = f.GetEnv("RABBITMQ_PORT", "5672")

	REFRESH_TOKEN_SECRET []byte        = f.GetEnv("REFRESH_TOKEN_SECRET", []byte("secret"))
	REFRESH_TOKEN_EXP    time.Duration = time.Hour * 24 * time.Duration(f.GetEnv(
		"REFRESH_TOKEN_EXPIRE_DAYS", 30,
	))

	SQL_USERNAME string = f.GetEnv("SQL_USERNAME", "test")
	SQL_PASSWORD string = f.GetEnv("SQL_PASSWORD", "password")
	SQL_HOST     string = f.GetEnv("SQL_HOST", "localhost")
	SQL_PORT     string = f.GetEnv("SQL_PORT", "5432")
	SQL_DB       string = f.GetEnv("SQL_DB_NAME", "db")
)
