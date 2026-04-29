package main

import (
	"github.com/gin-gonic/gin"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/email"
	"github.com/dangwn/points-are-bad/points-are-bad/gateway"
	db "github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	rmq "github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
)

func init() {
	if config.IS_PROD {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}

func main() {
	emailHandler, err := email.NewEmailDeliveryHandler(&redis.RedisConfig{
		Host:     config.REDIS_HOST,
		Port:     config.REDIS_PORT,
		Password: config.REDIS_PASSWORD,
		DB:       config.REDIS_DB,
	})
	if err != nil {
		panic("failed to create email handler: " + err.Error())
	}

	pabConfig := &platform.PABConfig{
		UseRabbitMQ: true,
		PublisherConfig: &rmq.PublisherConfig{
			Username: config.RABBITMQ_USER,
			Password: config.RABBITMQ_PASSWORD,
			Hostname: config.RABBITMQ_HOST,
			Port:     config.RABBITMQ_PORT,
		},
		ConsumerConfig: &rmq.ConsumerConfig{
			Username:       config.RABBITMQ_USER,
			Password:       config.RABBITMQ_PASSWORD,
			Hostname:       config.RABBITMQ_HOST,
			Port:           config.RABBITMQ_PORT,
			Queues:         []string{config.VERIFICATION_QUEUE_NAME},
			Handler:        emailHandler,
			StartCondition: func() bool { return true },
		},
		UseRedis: true,
		RedisConfig: &redis.RedisConfig{
			Host:     config.REDIS_HOST,
			Port:     config.REDIS_PORT,
			Password: config.REDIS_PASSWORD,
			DB:       config.REDIS_DB,
		},
		UseSql: true,
		SqlConfig: &db.DriverConfig{
			Username: config.SQL_USERNAME,
			Password: config.SQL_PASSWORD,
			Host:     config.SQL_HOST,
			Port:     config.SQL_PORT,
			DBName:   config.SQL_DB,
		},
		OmitHttpLogging: config.IS_PROD,
	}

	api, err := platform.FromConfig(pabConfig)
	if err != nil {
		panic("failed to create API: " + err.Error())
	}

	api.AddMiddleware(gateway.CorsMiddleware())

	router := gateway.BuildRouter()
	api.AddRouters(router)

	if err := api.Compile(); err != nil {
		panic("failed to compile API: " + err.Error())
	}

	addr := ":" + config.API_PORT
	if err := api.Run(addr); err != nil {
		panic("failed to run API: " + err.Error())
	}
}
