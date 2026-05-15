// @title Points Are Bad API
// @version 1.0
// @description API for authentication, matches, predictions, and points.
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	_ "github.com/dangwn/points-are-bad/points-are-bad/docs"
	"github.com/dangwn/points-are-bad/points-are-bad/gateway"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/whatsappmq"
)

func init() {
	if config.IsProd {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}

func main() {
	_, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	verificationSender, err := whatsappmq.NewSender(whatsappmq.Config{
		URL:        config.RabbitMQURL,
		Exchange:   config.RabbitMQExchange,
		RoutingKey: config.RabbitMQOutgoingQueue,
	}, &redis.RedisConfig{
		Host:     config.RedisHost,
		Port:     config.RedisPort,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
	})
	if err != nil {
		panic("failed to create verification sender: " + err.Error())
	}
	defer verificationSender.Close()

	pabConfig := &platform.PABConfig{
		VerificationSender: verificationSender,
		UseRedis:           true,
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
		PredictionCutoffHoursBefore: config.PredictionCutoffHoursBefore,
		OmitHTTPLogging:             config.IsProd,
	}

	api, err := platform.FromConfig(pabConfig)
	if err != nil {
		panic("failed to create API: " + err.Error())
	}

	api.AddMiddleware(gateway.CorsMiddleware())
	api.AddMiddleware(gateway.AttachSessionUserMiddleware())

	routers := gateway.BuildRouters()
	api.AddRouters(routers...)
	api.AddGINHandler("GET", "/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	if err := api.Compile(); err != nil {
		panic("failed to compile API: " + err.Error())
	}

	addr := ":" + config.APIPort
	if err := api.Run(addr); err != nil {
		panic("failed to run API: " + err.Error())
	}
}
