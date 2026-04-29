package rabbitmq

import (
	"context"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
)

type PublisherConfig struct {
	Username string
	Password string
	Hostname string
	Port     string

	Exchange string

	PubHandler PublishHandler

	Context context.Context
	Logger  *logging.Logger
}

func (c *PublisherConfig) ConstructRabbitMQUrl() string {
	return "amqp://" + c.Username + ":" + c.Password + "@" + c.Hostname + ":" + c.Port + "/"
}

type ConsumerConfig struct {
	Username string
	Password string
	Hostname string
	Port     string

	Queues []string

	StartCondition func() bool
	Handler        ConsumerHandler

	Logger *logging.Logger
}

func (c *ConsumerConfig) ConstructRabbitMQUrl() string {
	return "amqp://" + c.Username + ":" + c.Password + "@" + c.Hostname + ":" + c.Port + "/"
}
