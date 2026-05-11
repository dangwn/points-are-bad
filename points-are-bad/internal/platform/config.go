package platform

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/timeutil"
)

// PABConfig holds the configuration for the PAB API.
type PABConfig struct {
	VerificationSender VerificationSender

	UseRedis    bool
	RedisConfig *redis.RedisConfig

	UseSQL    bool
	SQLConfig *db.DriverConfig

	PredictionCutoffTimeUTC string

	OmitHTTPLogging bool
}

// Validate checks that required sub-configs are present when their features are enabled.
func (c *PABConfig) Validate() error {
	if c.VerificationSender == nil {
		return errors.PABConfigError("verification sender not defined")
	}
	if c.UseRedis && c.RedisConfig == nil {
		return errors.PABConfigError("Redis enabled but redis config not defined")
	}
	if c.UseSQL && c.SQLConfig == nil {
		return errors.PABConfigError("SQL enabled but sql config not defined")
	}
	normalizedCutoff, err := timeutil.NormalizeHHMM(c.PredictionCutoffTimeUTC)
	if err != nil {
		return errors.PABConfigError("prediction cutoff time must be in HH:MM format")
	}
	c.PredictionCutoffTimeUTC = normalizedCutoff
	return nil
}
