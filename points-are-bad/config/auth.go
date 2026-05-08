package config

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	// JWT (gateway token decoding + auth token creation/verification)
	AccessTokenSecret []byte        = f.GetEnv("ACCESS_TOKEN_SECRET", []byte("secret"))
	AccessTokenExp    time.Duration = time.Minute * time.Duration(f.GetEnv("ACCESS_TOKEN_EXPIRE_MINUTES", 30))

	RefreshTokenSecret []byte        = f.GetEnv("REFRESH_TOKEN_SECRET", []byte("secret"))
	RefreshTokenExp    time.Duration = time.Hour * 24 * time.Duration(f.GetEnv("REFRESH_TOKEN_EXPIRE_DAYS", 30))
)
