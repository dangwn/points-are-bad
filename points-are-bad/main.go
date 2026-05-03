// @title Points Are Bad API
// @version 1.0
// @description API for authentication, matches, predictions, and points.
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	_ "github.com/dangwn/points-are-bad/points-are-bad/docs"
	"github.com/dangwn/points-are-bad/points-are-bad/email"
	"github.com/dangwn/points-are-bad/points-are-bad/gateway"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
)

func init() {
	if config.IsProd {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}

func main() {
	emailHandler, err := email.NewEmailDeliveryHandler(&redis.RedisConfig{
		Host:     config.RedisHost,
		Port:     config.RedisPort,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
	})
	if err != nil {
		panic("failed to create email handler: " + err.Error())
	}

	pabConfig := &platform.PABConfig{
		UseRabbitMQ: true,
		PublisherConfig: &rabbitmq.PublisherConfig{
			Username: config.RabbitMQUser,
			Password: config.RabbitMQPassword,
			Hostname: config.RabbitMQHost,
			Port:     config.RabbitMQPort,
		},
		ConsumerConfig: &rabbitmq.ConsumerConfig{
			Username:       config.RabbitMQUser,
			Password:       config.RabbitMQPassword,
			Hostname:       config.RabbitMQHost,
			Port:           config.RabbitMQPort,
			Queues:         []string{config.VerificationQueueName},
			Handler:        emailHandler,
			StartCondition: func() bool { return true },
		},
		UseRedis: true,
		RedisConfig: &redis.RedisConfig{
			Host:     config.RedisHost,
			Port:     config.RedisPort,
			Password: config.RedisPassword,
			DB:       config.RedisDB,
		},
		UseSQL: true,
		SQLConfig: &db.DriverConfig{
			Username: config.SQLUsername,
			Password: config.SQLPassword,
			Host:     config.SQLHost,
			Port:     config.SQLPort,
			DBName:   config.SQLDB,
		},
		OmitHTTPLogging: config.IsProd,
	}

	api, err := platform.FromConfig(pabConfig)
	if err != nil {
		panic("failed to create API: " + err.Error())
	}

	api.AddMiddleware(gateway.CorsMiddleware())

	router := gateway.BuildRouter()
	api.AddRouters(router)
	api.AddGINHandler("GET", "/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	if err := api.Compile(); err != nil {
		panic("failed to compile API: " + err.Error())
	}

	addr := ":" + config.APIPort
	if err := api.Run(addr); err != nil {
		panic("failed to run API: " + err.Error())
	}
}
