package platform

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	rmq "github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	db "github.com/dangwn/points-are-bad/points-are-bad/internal/db"
)

// Config struct for PAP API
type PABConfig struct {
	// If rabbitmq is enabled, publisher and consumer configs
	// must be defined
	UseRabbitMQ     bool
	PublisherConfig *rmq.PublisherConfig
	ConsumerConfig  *rmq.ConsumerConfig

	// If redis is enabled, redis config must be defined
	// If not enabled, local redis is used
	UseRedis    bool
	RedisConfig *redis.RedisConfig

	// If sql is enabled, sql config must be defined
	// No local sql equivalent, cannot ref Driver if not
	// using sql
	UseSql    bool
	SqlConfig *db.DriverConfig

	// Whether to use gin's in-build http logging
	OmitHttpLogging bool
}

// Method for validating config for PAB API
func (c *PABConfig) Validate() error {
	if c.UseRabbitMQ && (c.PublisherConfig == nil || c.ConsumerConfig == nil) {
		err := "kafka enabled in config but producer/consumer configs not specified"
		return errors.PABConfigError(err)
	}

	if c.UseRedis && c.RedisConfig == nil {
		err := "redis enabled in config but redis config not defined"
		return errors.PABConfigError(err)
	}

	if c.UseSql && c.SqlConfig == nil {
		err := "sql enabled in config but sql config not defined"
		return errors.PABConfigError(err)
	}

	return nil
}
