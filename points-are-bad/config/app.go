package config

import (
	"strings"
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

const (
	VerificationMessageBase = `Welcome to Points are Bad! Please verify your account using the link below, and create your account:
	`

	VerificationQueueSize = 1000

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

	WhatsAppEnabled            bool   = f.GetEnv("WHATSAPP_ENABLED", false)
	WhatsAppAuthDBPath         string = f.GetEnv("WHATSAPP_AUTH_DB_PATH", "./auth.db")
	WhatsAppInternalToken      string = f.GetEnv("WHATSAPP_INTERNAL_TOKEN", "")
	WhatsAppQueueSize          int    = f.GetEnv("WHATSAPP_QUEUE_SIZE", VerificationQueueSize)
	WhatsAppSendTimeoutSeconds int    = f.GetEnv("WHATSAPP_SEND_TIMEOUT", 10)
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
