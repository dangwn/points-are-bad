package rabbitmq

import (
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type ConsumerHandler interface {
	Handle(amqp.Delivery)
}

type DoNothingConsumerHandler struct{}

func (h *DoNothingConsumerHandler) Handle(amqp.Delivery) {}

type PrintConsumerHandler struct{}

func (h *PrintConsumerHandler) Handle(d amqp.Delivery) {
	var message interface{}
	if err := json.Unmarshal(d.Body, &message); err != nil {
		fmt.Println("Error decoding json:", err)
	}

	fmt.Println("Recieved message:", message)
}
