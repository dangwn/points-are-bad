package rabbitmq

import (
	"context"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
)

func constructRabbitMQURL(username, password, hostname, port string) string {
	return "amqp://" + username + ":" + password + "@" + hostname + ":" + port + "/"
}

// PublisherConfig holds connection and handler settings for a RabbitMQ publisher.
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

// ConsumerConfig holds connection and handler settings for a RabbitMQ consumer.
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
