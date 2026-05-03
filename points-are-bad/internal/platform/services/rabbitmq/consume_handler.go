package rabbitmq

import (
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ConsumerHandler processes incoming RabbitMQ deliveries.
type ConsumerHandler interface {
	Handle(amqp.Delivery)
}

// DoNothingConsumerHandler discards all messages.
type DoNothingConsumerHandler struct{}

func (h *DoNothingConsumerHandler) Handle(amqp.Delivery) {}

// PrintConsumerHandler prints received messages to stdout.
type PrintConsumerHandler struct{}

func (h *PrintConsumerHandler) Handle(d amqp.Delivery) {
	var message interface{}
	if err := json.Unmarshal(d.Body, &message); err != nil {
		fmt.Println("Error decoding json:", err)
	}
	fmt.Println("Received message:", message)
}
