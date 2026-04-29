package platform

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	rmq "github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/requests"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	db "github.com/dangwn/points-are-bad/points-are-bad/internal/db"
)

func createEngine(omitHttpLogging bool) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	if !omitHttpLogging {
		engine.Use(gin.Logger())
	}
	return engine
}

// Method for building PAB API from config definition
func FromConfig(config *PABConfig) (*PABApi, error) {
	var err error

	// Validate config
	if err = config.Validate(); err != nil {
		return nil, err
	}

	// Get hostname
	var hostname string
	hostname, err = os.Hostname()
	if err != nil {
		return nil, err
	}

	// Build engine and logger
	engine := createEngine(config.OmitHttpLogging)
	logger := logging.NewLogger()

	// Build rabbitmq publisher
	var publisher rmq.AbstractPublisher
	if config.UseRabbitMQ {
		publisher, err = rmq.NewRMQPublisher(config.PublisherConfig)
	} else {
		publisher, err = rmq.NewLocalPublisher(1000)
	}
	if err != nil {
		return nil, err
	}

	// Build rabbitmq consumer
	var consumer rmq.AbstractConsumer
	if config.UseRabbitMQ {
		consumer, err = rmq.NewRMQConsumer(config.ConsumerConfig)
	} else {
		consumer = rmq.NewLocalConsumer()
	}
	if err != nil {
		return nil, err
	}

	// Build redis client
	var redisClient redis.AbstractRedisClient
	if config.UseRedis {
		redisClient = redis.NewClient(config.RedisConfig)
	} else {
		redisClient = redis.NewLocalClient()
	}

	var sqlDriver *db.Driver = nil
	if config.UseSql {
		sqlDriver, err = db.NewDriver(config.SqlConfig)
		if err != nil {
			return nil, err
		}
	}

	api := &PABApi{
		id:       uuid.NewString(),
		hostname: hostname,

		engine:  engine,
		routers: []*PABRouter{},

		config:   config,
		compiled: false,

		Client: requests.BasicClient(),

		Publisher: publisher,
		Consumer:  consumer,

		Redis: redisClient,

		Driver: sqlDriver,

		Logger: logger,
	}

	return api, nil
}
