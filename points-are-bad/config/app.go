package config

import (
	"strings"
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

const (
	VerificationMessageBase = `Welcome to Points are Bad! Please verify your number and create your account using the link:
	`

	TokenSize = 40

	MatchCacheKeyPrefix               = "match_cache__"
	MatchDayCurrentNextCacheKeyPrefix = "match_day_current_next_cache__"
	MatchCacheAllMatchDaysKey         = "matches_cache_all_match_days"
	MatchCacheMatchesByDayKeyPrefix   = "matches_cache_matches_by_day_"
	MatchCacheAdminMatchesByDayPrefix = "matches_cache_admin_matches_by_day_"
	PredictionMatrixCacheKeyPrefix    = "prediction_matrix_cache_v2__"

	RefreshTokenName   = "X-Refresh-Token"
	RefreshTokenMaxAge = 2592000 // 30 days
)

var (
	IsProd  bool   = f.GetEnv("IS_PROD", false)
	APIPort string = f.GetEnv("API_PORT", "9000")

	// Points
	NullPredictionPenalty       int = f.GetEnv("NULL_PREDICTION_PENALTY", 10)
	PredictionCutoffHoursBefore int = f.GetEnv("PREDICTION_CUTOFF_HOURS_BEFORE", 4)

	// Gateway
	FrontendDomain              string        = f.GetEnv("FRONTEND_DOMAIN", "http://localhost:3000")
	TopLevelDomain              string        = f.GetEnv("TOP_LEVEL_DOMAIN", ".localhost:3000")
	MatchCacheExpire            time.Duration = 5 * time.Minute
	PredictionMatrixCacheExpire time.Duration = 24 * time.Hour

	SignupTokenURL string = createSignUpTokenURL()

	PredictAPIURL string = f.GetEnv("PREDICT_API_URL", "http://localhost:9000")

	RabbitMQURL           string = f.GetEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	RabbitMQExchange      string = f.GetEnv("RABBITMQ_EXCHANGE", "whatsapp-io")
	RabbitMQOutgoingQueue string = f.GetEnv("RABBITMQ_OUTGOING_QUEUE", "outgoing-messages")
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
