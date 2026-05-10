package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
	"github.com/rabbitmq/amqp091-go"
)

// Sender is the subset of sheep client used by outgoing consumer.
type Sender interface {
	Send(ctx context.Context, msg sheepio.OutgoingMessage) error
}

// Consumer consumes outgoing messages from RabbitMQ and sends to WhatsApp.
type Consumer struct {
	client *Client
	config Config
	sender Sender
}

type deliveryAction uint8

const (
	actionAck deliveryAction = iota
	actionNackRequeue
	actionReject
)

// NewConsumer creates an outgoing consumer.
func NewConsumer(client *Client, config Config, sender Sender) *Consumer {
	return &Consumer{client: client, config: config, sender: sender}
}

// Run starts consuming deliveries until context cancellation.
func (c *Consumer) Run(ctx context.Context) error {
	deliveries, err := c.client.Channel().Consume(c.config.OutgoingQueue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume outgoing queue: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return errors.New("outgoing consumer channel closed")
			}
			c.handleDelivery(ctx, d)
		}
	}
}

func (c *Consumer) handleDelivery(ctx context.Context, d amqp091.Delivery) {
	action := c.processDeliveryBody(ctx, d.Body)
	switch action {
	case actionAck:
		_ = d.Ack(false)
	case actionNackRequeue:
		_ = d.Nack(false, true)
	case actionReject:
		_ = d.Reject(false)
	}
}

func (c *Consumer) processDeliveryBody(ctx context.Context, body []byte) deliveryAction {
	var msg sheepio.OutgoingMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return actionReject
	}
	if msg.Chat == "" || msg.Text == "" {
		return actionReject
	}

	if err := c.sender.Send(ctx, msg); err != nil {
		return actionNackRequeue
	}

	return actionAck
}
