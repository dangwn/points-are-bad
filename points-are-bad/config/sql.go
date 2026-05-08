package config

import f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"

var (
	// SQL (PostgreSQL)
	SQLUsername string = f.GetEnv("SQL_USERNAME", "test")
	SQLPassword string = f.GetEnv("SQL_PASSWORD", "password")
	SQLHost     string = f.GetEnv("SQL_HOST", "localhost")
	SQLPort     string = f.GetEnv("SQL_PORT", "5432")
	SQLDB       string = f.GetEnv("SQL_DB_NAME", "db")
)
