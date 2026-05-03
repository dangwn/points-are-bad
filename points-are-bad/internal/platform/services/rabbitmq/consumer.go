package rabbitmq

import (
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	amqp "github.com/rabbitmq/amqp091-go"
)

// AbstractConsumer defines the interface for message consumers.
type AbstractConsumer interface {
	Run()
	Stop()
	Close()
	IsConsuming() bool
	GetQueues() []string
}

// RMQConsumer consumes messages from RabbitMQ queues.
type RMQConsumer struct {
	Config *ConsumerConfig

	conn    *amqp.Connection
	channel *amqp.Channel

	isConsuming bool
	handler     ConsumerHandler
	queues      map[string]chan bool

	logger *logging.Logger

	startCondition func() bool
}

// NewRMQConsumer connects to RabbitMQ and returns a consumer.
func NewRMQConsumer(config *ConsumerConfig) (*RMQConsumer, error) {
	url := constructRabbitMQURL(config.Username, config.Password, config.Hostname, config.Port)
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if config.Logger == nil {
		config.Logger = logging.NewLogger()
	}
	if config.Handler == nil {
		config.Handler = &DoNothingConsumerHandler{}
	}

	queues := make(map[string]chan bool, len(config.Queues))
	for _, q := range config.Queues {
		queues[q] = make(chan bool, 1)
	}

	if config.StartCondition == nil {
		config.StartCondition = func() bool { return true }
	}

	return &RMQConsumer{
		Config:         config,
		conn:           conn,
		channel:        channel,
		isConsuming:    false,
		handler:        config.Handler,
		queues:         queues,
		logger:         config.Logger,
		startCondition: config.StartCondition,
	}, nil
}

func (c *RMQConsumer) consume(queueName string, stopChannel chan bool) error {
	deliveryChannel, err := c.channel.Consume(queueName, "", true, false, false, false, nil)
	if err != nil {
		c.logger.Error(err)
		return err
	}

	for {
		select {
		case msg := <-deliveryChannel:
			c.handler.Handle(msg)
		case <-stopChannel:
			c.logger.Info("Stopping consumption on channel " + queueName)
			return nil
		}
	}
}

// Run blocks until the start condition is met, then begins consuming on all queues.
func (c *RMQConsumer) Run() {
	for !c.startCondition() {
		time.Sleep(time.Second)
	}
	c.logger.Info("Consumer start condition met")

	for q := range c.queues {
		go c.consume(q, c.queues[q])
	}
	c.isConsuming = true
}

// Stop signals all queue consumers to halt.
func (c *RMQConsumer) Stop() {
	c.logger.Info("Stopping consuming...")
	for q := range c.queues {
		c.queues[q] <- true
		c.logger.Info("Consumption stopped on channel " + q)
	}
	c.isConsuming = false
}

// Close releases the RabbitMQ channel and connection.
func (c *RMQConsumer) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}

// IsConsuming reports whether the consumer is actively processing messages.
func (c *RMQConsumer) IsConsuming() bool {
	return c.isConsuming
}

// GetQueues returns the list of queues being consumed.
func (c *RMQConsumer) GetQueues() []string {
	queues := make([]string, 0, len(c.queues))
	for q := range c.queues {
		queues = append(queues, q)
	}
	return queues
}

// LocalConsumer is a no-op consumer for local development.
type LocalConsumer struct {
	isConsuming bool
}

// NewLocalConsumer returns a LocalConsumer.
func NewLocalConsumer() *LocalConsumer {
	return &LocalConsumer{isConsuming: false}
}

func (c *LocalConsumer) Run()              { c.isConsuming = true }
func (c *LocalConsumer) Stop()             { c.isConsuming = false }
func (c *LocalConsumer) Close()            {}
func (c *LocalConsumer) IsConsuming() bool { return c.isConsuming }
func (c *LocalConsumer) GetQueues() []string {
	return []string{}
}
