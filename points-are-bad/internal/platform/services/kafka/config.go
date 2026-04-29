package kafka

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type ConfigMap = kafka.ConfigMap
type ConfigValue = kafka.ConfigValue

type KafkaConfig interface {
	ToKafkaConfigMap() ConfigMap
}

type ProducerConfig struct {
	BootstrapServers ConfigValue
	ClientId         ConfigValue

	DeliveryHandler DeliveryHandler

	Logger *logging.Logger
}

type ConsumerConfig struct {
	BootstrapServers ConfigValue
	GroupId          ConfigValue
	AutoOffsetReset  ConfigValue

	Logger *logging.Logger

	StartCondition func() bool
	MessageHandler MessageHandler
}

func (c *ProducerConfig) ToKafkaConfigMap() ConfigMap {
	cm := make(map[string]ConfigValue)

	cm["bootstrap.servers"] = c.BootstrapServers
	cm["client.id"] = c.ClientId

	return cm
}

func (c *ConsumerConfig) ToKafkaConfigMap() ConfigMap {
	cm := make(map[string]ConfigValue)

	cm["bootstrap.servers"] = c.BootstrapServers
	cm["group.id"] = c.GroupId
	cm["auto.offset.reset"] = c.AutoOffsetReset

	return cm
}
