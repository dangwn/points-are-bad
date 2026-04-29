package config

import (
	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	IS_PROD bool = f.GetEnv("IS_PROD", false)

	NULL_PREDICTION_PENALTY int = f.GetEnv("NULL_PREDICTION_PENALTY", 10)

	SQL_USERNAME string = f.GetEnv("SQL_USERNAME", "test")
	SQL_PASSWORD string = f.GetEnv("SQL_PASSWORD", "password")
	SQL_HOST     string = f.GetEnv("SQL_HOST", "localhost")
	SQL_PORT     string = f.GetEnv("SQL_PORT", "5432")
	SQL_DB       string = f.GetEnv("SQL_DB_NAME", "db")
)
