package platform

import (
	"os"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/requests"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func createEngine(omitHTTPLogging bool) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	if !omitHTTPLogging {
		engine.Use(gin.Logger())
	}
	return engine
}

// FromConfig builds a PABApi from the provided configuration.
func FromConfig(config *PABConfig) (*PABApi, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	engine := createEngine(config.OmitHTTPLogging)
	logger := logging.NewLogger()

	var publisher rabbitmq.AbstractPublisher
	if config.UseRabbitMQ {
		publisher, err = rabbitmq.NewRMQPublisher(config.PublisherConfig)
	} else {
		publisher, err = rabbitmq.NewLocalPublisher(1000)
	}
	if err != nil {
		return nil, err
	}

	var consumer rabbitmq.AbstractConsumer
	if config.UseRabbitMQ {
		consumer, err = rabbitmq.NewRMQConsumer(config.ConsumerConfig)
	} else {
		consumer = rabbitmq.NewLocalConsumer()
	}
	if err != nil {
		return nil, err
	}

	var redisClient redis.AbstractRedisClient
	if config.UseRedis {
		redisClient = redis.NewClient(config.RedisConfig)
	} else {
		redisClient = redis.NewLocalClient()
	}

	var sqlDriver *db.Driver
	if config.UseSQL {
		sqlDriver, err = db.NewDriver(config.SQLConfig)
		if err != nil {
			return nil, err
		}
	}

	return &PABApi{
		id:       uuid.NewString(),
		hostname: hostname,

		engine:  engine,
		routers: []*PABRouter{},
		routes:  []ginRoute{},

		config:   config,
		compiled: false,

		Client: requests.BasicClient(),

		Publisher: publisher,
		Consumer:  consumer,

		Redis: redisClient,

		Driver: sqlDriver,

		Logger: logger,
	}, nil
}
