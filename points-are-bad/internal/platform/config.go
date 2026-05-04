package platform

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
)

// PABConfig holds the configuration for the PAB API.
type PABConfig struct {
	EmailVerifier EmailVerifier

	UseRedis    bool
	RedisConfig *redis.RedisConfig

	UseSQL    bool
	SQLConfig *db.DriverConfig

	OmitHTTPLogging bool
}

// Validate checks that required sub-configs are present when their features are enabled.
func (c *PABConfig) Validate() error {
	if c.EmailVerifier == nil {
		return errors.PABConfigError("email verifier not defined")
	}
	if c.UseRedis && c.RedisConfig == nil {
		return errors.PABConfigError("Redis enabled but redis config not defined")
	}
	if c.UseSQL && c.SQLConfig == nil {
		return errors.PABConfigError("SQL enabled but sql config not defined")
	}
	return nil
}
