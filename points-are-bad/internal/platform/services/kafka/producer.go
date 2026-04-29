package kafka

import (
	"errors"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/datastructures"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

// Type alias for kafka configmap
type Config = kafka.ConfigMap

type AbstractProducer interface {
	// Send method for abstract producers
	// Topic string, key, value interface{}, headers map[string]interface{}
	Send(string, interface{}, interface{}, map[string]interface{}) error
}

/**********************************/
/***** Kafka Cluster Producer *****/
/**********************************/

// Kafka cluster producer
type Producer struct {
	// Config publicly available
	Config   *ProducerConfig
	producer *kafka.Producer

	// Delivery handling is performed by specified handler
	deliveryChannel chan kafka.Event
	deliveryHandler DeliveryHandler

	logger *logging.Logger
}

// Creates a new producer to interact with a kafka cluster.
// If no logger or delivery handler are specified in the config, a new logger
// and print delivery handler are created.
// Delivery handling begins in gorouting as soon as the producer is created.
func NewProducer(config *ProducerConfig) (*Producer, error) {
	deliveryChanel := make(chan kafka.Event, 1000)

	kafkaConfig := config.ToKafkaConfigMap()
	kafkaProducer, err := kafka.NewProducer(&kafkaConfig)
	if err != nil {
		return nil, err
	}

	if config.Logger == nil {
		config.Logger = logging.NewLogger()
	}

	if config.DeliveryHandler == nil {
		config.DeliveryHandler = NewPrintDeliveryHandler()
	}

	producer := &Producer{
		Config:          config,
		producer:        kafkaProducer,
		deliveryChannel: deliveryChanel,
		deliveryHandler: config.DeliveryHandler,
		logger:          config.Logger,
	}

	defer func() {
		go producer.handleDelivery()
	}()

	return producer, nil
}

// Creates a kafka message and sends it to the cluster
func (p *Producer) Send(topic string, key, value interface{}, headers map[string]interface{}) error {
	message, err := CreateKafkaMessage(topic, key, value, headers)
	if err != nil {
		return err
	}

	err = p.producer.Produce(message, p.deliveryChannel)

	return err
}

// Closes the connection of the internal producer
func (p *Producer) Close() {
	if p.producer != nil {
		p.producer.Close()
	}
}

// Internal method for implementing the delivery handler's handler method
func (p *Producer) handleDelivery() {
	p.deliveryHandler.HandleDelivery(p.deliveryChannel)
}

/*******************************/
/***** Local Mock Producer *****/
/*******************************/

// Producer for local testing
type LocalProducer struct {
	data datastructures.Deque
}

// Creates a local producer
func NewLocalProducer(maxlen int) (*LocalProducer, error) {
	data, err := datastructures.NewDeque(maxlen)
	if err != nil {
		return nil, err
	}

	return &LocalProducer{
		data: *data,
	}, nil
}

func (p *LocalProducer) Send(topic string, key, value interface{}, headers map[string]interface{}) error {
	message, err := CreateKafkaMessage(topic, key, value, headers)
	if err != nil {
		return err
	}

	p.data.Append(message)
	return nil
}

func (p *LocalProducer) Len() int {
	return p.data.Len()
}

func (p *LocalProducer) Get(index int) (*Message, error) {
	msg, err := p.data.Get(index)
	if err != nil {
		return nil, err
	}

	switch m := msg.(type) {
	case *Message:
		return m, nil
	}
	return nil, errors.New("found non-message type in data")
}
