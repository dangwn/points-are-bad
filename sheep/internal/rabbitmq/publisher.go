package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
	"github.com/rabbitmq/amqp091-go"
)

// Publisher publishes inbound WhatsApp messages to RabbitMQ.
type Publisher struct {
	client *Client
	config Config
}

// NewPublisher creates an inbound publisher.
func NewPublisher(client *Client, config Config) *Publisher {
	return &Publisher{client: client, config: config}
}

// PublishIncoming publishes one incoming message payload.
func (p *Publisher) PublishIncoming(ctx context.Context, msg sheepio.IncomingMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal incoming message: %w", err)
	}

	return p.client.Channel().PublishWithContext(ctx, p.config.Exchange, p.config.IncomingQueue, false, false, amqp091.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}
