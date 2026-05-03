package auth

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	accessTokenSecret []byte        = f.GetEnv("ACCESS_TOKEN_SECRET", []byte("secret"))
	accessTokenExp    time.Duration = time.Minute * time.Duration(f.GetEnv("ACCESS_TOKEN_EXPIRE_MINUTES", 30))

	refreshTokenSecret []byte        = f.GetEnv("REFRESH_TOKEN_SECRET", []byte("secret"))
	refreshTokenExp    time.Duration = time.Hour * 24 * time.Duration(f.GetEnv("REFRESH_TOKEN_EXPIRE_DAYS", 30))
)
