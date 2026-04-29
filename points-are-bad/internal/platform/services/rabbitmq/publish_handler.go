package rabbitmq

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

type PublishHandler interface {
	Handle(amqp.Publishing, error)
}

type DoNothingPublishHandler struct{}

func (h *DoNothingPublishHandler) Handle(amqp.Publishing, error) {}
