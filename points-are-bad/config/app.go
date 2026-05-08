package config

import (
	"strings"
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

const (
	EmailSubject = "Points are Bad - Email Verification"
	EmailBase    = `Welcome to Points are Bad! Please verify your email using the link below, and create your account:
	`

	EmailBufferSize = 1000

	TokenSize = 40

	MatchCacheKeyPrefix               = "match_cache__"
	MatchDayCurrentNextCacheKeyPrefix = "match_day_current_next_cache__"

	RefreshTokenName   = "X-Refresh-Token"
	RefreshTokenMaxAge = 2592000 // 30 days
)

var (
	IsProd  bool   = f.GetEnv("IS_PROD", false)
	APIPort string = f.GetEnv("API_PORT", "9000")

	// Points
	NullPredictionPenalty int = f.GetEnv("NULL_PREDICTION_PENALTY", 10)

	// Gateway
	FrontendDomain   string        = f.GetEnv("FRONTEND_DOMAIN", "http://localhost:3000")
	TopLevelDomain   string        = f.GetEnv("TOP_LEVEL_DOMAIN", ".localhost:3000")
	MatchCacheExpire time.Duration = 5 * time.Minute

	SignupTokenURL string = createSignUpTokenURL()
)

func createSignUpTokenURL() string {
	host := strings.TrimSpace(f.GetEnv("WEB_HOST_NAME", "http://localhost:3000"))
	if host == "" {
		host = "http://localhost:3000"
	}

	if !strings.HasSuffix(host, "/") {
		host += "/"
	}

	return host + "signup?token="
}
