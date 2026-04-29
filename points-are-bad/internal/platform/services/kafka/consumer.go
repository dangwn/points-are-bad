package kafka

import (
	"fmt"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type AbstractConsumer interface {
	GetTopics() []string
	Run(...int)
	Subscribe(...string) error
	Stop()
}

/**********************************/
/***** Kafka Cluster Consumer *****/
/**********************************/

type Consumer struct {
	consumer *kafka.Consumer

	stopConsumingChannel chan bool
	topics               []string

	logger *logging.Logger

	startCondition func() bool
	messageHandler MessageHandler
}

func NewConsumer(config *ConsumerConfig) (*Consumer, error) {
	kafkaConfig := config.ToKafkaConfigMap()

	consumer, err := kafka.NewConsumer(&kafkaConfig)
	if err != nil {
		return nil, err
	}

	if config.Logger == nil {
		config.Logger = logging.NewLogger()
	}
	if config.MessageHandler == nil {
		config.MessageHandler = DefaultMessageHandler
	}

	return &Consumer{
		consumer:             consumer,
		topics:               []string{},
		stopConsumingChannel: make(chan bool, 1),
		logger:               config.Logger,
		startCondition:       config.StartCondition,
		messageHandler:       config.MessageHandler,
	}, nil
}

func (c *Consumer) Subscribe(topics ...string) error {
	c.logger.Info("Subscribing to topics")
	defer func() {
		c.logger.Info("Subscribed!")
	}()

	if err := c.consumer.SubscribeTopics(topics, nil); err != nil {
		return err
	}
	c.topics = topics
	return nil
}

func (c *Consumer) consume(timeout int) error {
	var run bool = true
	c.logger.Info("Starting to consume...")

	for run {
		event := c.consumer.Poll(timeout)
		switch e := event.(type) {
		case *kafka.Message:
			c.messageHandler.HandleMessage(e)
		case kafka.Error:
			c.logger.Error(fmt.Sprintf("Error reading kafka message: %v", e))
			run = false
		}

		// Need the select here with default to stop blocking when
		//	channel is empty
		select {
		case stopConsuming := <-c.stopConsumingChannel:
			c.logger.Info("Recieved logging termination signal")
			run = !stopConsuming
		default:
			continue
		}
	}

	return c.close()
}

func (c *Consumer) Run(timeout ...int) {
	var consumerTimeOut int
	if len(timeout) > 0 {
		consumerTimeOut = timeout[0]
	} else {
		consumerTimeOut = 1000
	}

	for {
		if c.startCondition() {
			c.logger.Info("Consumer start condition met")
			break
		}
	}

	go c.consume(consumerTimeOut)
}

func (c *Consumer) Stop() {
	c.logger.Info("Stopping consuming...")
	c.stopConsumingChannel <- false
}

func (c *Consumer) close() error {
	if c.consumer != nil {
		return c.consumer.Close()
	}

	defer func() {
		c.logger.Info("Consumer closed")
	}()
	return nil
}

func (c *Consumer) GetTopics() []string {
	return c.topics
}

/*******************************/
/***** Local Mock Consumer *****/
/*******************************/

type LocalConsumer struct {
	topics  []string
	Timeout int
}

func NewLocalConsumer() *LocalConsumer {
	return &LocalConsumer{
		topics:  []string{},
		Timeout: -1,
	}
}

func (c *LocalConsumer) Subscribe(topics ...string) error {
	c.topics = topics
	return nil
}

func (c *LocalConsumer) Run(timeout ...int) {
	if len(timeout) > 0 {
		c.Timeout = timeout[0]
	} else {
		c.Timeout = 1000
	}
}

func (c *LocalConsumer) Stop() {}

func (c *LocalConsumer) GetTopics() []string {
	return c.topics
}
