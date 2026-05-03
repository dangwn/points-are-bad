package rabbitmq

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

// PublishHandler processes publish confirmations.
type PublishHandler interface {
	Handle(amqp.Publishing, error)
}

// DoNothingPublishHandler discards all publish events.
type DoNothingPublishHandler struct{}

func (h *DoNothingPublishHandler) Handle(amqp.Publishing, error) {}
