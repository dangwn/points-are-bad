package kafka

import (
	"encoding/json"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type Message = kafka.Message
type TopicPartition = kafka.TopicPartition
type Header = kafka.Header

func CreateKafkaMessage(topic string, key, value interface{}, headers map[string]interface{}) (*kafka.Message, error) {
	messageTopicPartition := kafka.TopicPartition{
		Topic: &topic,
	}

	messageKey, err := json.Marshal(key)
	if err != nil {
		return nil, err
	}

	messageValue, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	messageHeaders := []kafka.Header{}
	for k, v := range headers {
		if headerValue, err := json.Marshal(v); err != nil {
			return nil, err
		} else {
			messageHeaders = append(messageHeaders, kafka.Header{
				Key:   k,
				Value: headerValue,
			})
		}
	}

	return &kafka.Message{
		TopicPartition: messageTopicPartition,
		Key:            messageKey,
		Value:          messageValue,
		Headers:        messageHeaders,
		Timestamp:      time.Now(),
	}, nil
}

func GetRawHeaders(m *Message) map[string][]byte {
	rawHeaders := make(map[string][]byte)
	for _, h := range m.Headers {
		rawHeaders[h.Key] = h.Value
	}
	return rawHeaders
}
