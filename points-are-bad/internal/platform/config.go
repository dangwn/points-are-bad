package platform

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
)

// PABConfig holds the configuration for the PAB API.
type PABConfig struct {
	VerificationSender VerificationSender

	UseRedis    bool
	RedisConfig *redis.RedisConfig

	UseSQL    bool
	SQLConfig *db.DriverConfig

	PredictionCutoffHoursBefore int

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
	if c.PredictionCutoffHoursBefore < 0 {
		return errors.PABConfigError("prediction cutoff hours must be non-negative")
	}
	return nil
}
