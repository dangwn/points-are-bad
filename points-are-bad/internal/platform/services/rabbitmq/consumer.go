package rabbitmq

import (
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	amqp "github.com/rabbitmq/amqp091-go"
)

type AbstractConsumer interface {
	Run()
	Stop()
	Close()
	IsConsuming() bool
	GetQueues() []string
}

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

func NewRMQConsumer(config *ConsumerConfig) (*RMQConsumer, error) {
	conn, err := amqp.Dial(config.ConstructRabbitMQUrl())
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

	queues := map[string]chan bool{}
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

func (c *RMQConsumer) Run() {
	for {
		if c.startCondition() {
			c.logger.Info("Consumer start condition met")
			break
		}
		time.Sleep(time.Second)
	}

	for q := range c.queues {
		go c.consume(q, c.queues[q])
	}

	c.isConsuming = true
}

func (c *RMQConsumer) Stop() {
	c.logger.Info("Stopping consuming...")
	for q := range c.queues {
		c.queues[q] <- true
		c.logger.Info("Consumption stopped on channel " + q)
	}
	c.isConsuming = false
}

func (c *RMQConsumer) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *RMQConsumer) IsConsuming() bool {
	return c.isConsuming
}

func (c *RMQConsumer) GetQueues() []string {
	// Supposedly this is quicker than using append
	queues := make([]string, len(c.queues))
	i := 0
	for q := range c.queues {
		queues[i] = q
		i++
	}
	return queues
}

/*******************************/
/***** Local Mock Consumer *****/
/*******************************/

type LocalConsumer struct {
	isConsuming bool
}

func NewLocalConsumer() *LocalConsumer {
	return &LocalConsumer{isConsuming: false}
}

func (c *LocalConsumer) Run() {
	c.isConsuming = true
}

func (c *LocalConsumer) Stop() {
	c.isConsuming = false
}

func (c *LocalConsumer) Close() {}

func (c *LocalConsumer) IsConsuming() bool {
	return c.isConsuming
}

func (c *LocalConsumer) GetQueues() []string {
	return []string{}
}
