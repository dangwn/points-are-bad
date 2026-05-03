package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/datastructures"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

// AbstractPublisher defines the interface for message publishers.
type AbstractPublisher interface {
	Send(string, interface{}, map[string]interface{}) error
	ResetContext(...context.Context)
	Close()
}

// RMQPublisher publishes messages to RabbitMQ.
type RMQPublisher struct {
	Config *PublisherConfig

	conn    *amqp.Connection
	channel *amqp.Channel
	ctx     context.Context

	exchange string
	handler  PublishHandler
	logger   *logging.Logger
}

// NewRMQPublisher connects to RabbitMQ and returns a publisher.
func NewRMQPublisher(config *PublisherConfig) (*RMQPublisher, error) {
	url := constructRabbitMQURL(config.Username, config.Password, config.Hostname, config.Port)
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if config.Context == nil {
		config.Context = context.Background()
	}
	if config.Logger == nil {
		config.Logger = logging.NewLogger()
	}
	if config.PubHandler == nil {
		config.PubHandler = &DoNothingPublishHandler{}
	}

	return &RMQPublisher{
		Config:   config,
		conn:     conn,
		channel:  channel,
		ctx:      config.Context,
		exchange: config.Exchange,
		handler:  config.PubHandler,
		logger:   config.Logger,
	}, nil
}

// Send publishes a JSON-encoded message to the given queue.
func (p *RMQPublisher) Send(queue string, value interface{}, headers map[string]interface{}) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(p.ctx, pubTimeout)
	defer cancel()

	pub := amqp.Publishing{
		Headers:     amqp.Table(headers),
		ContentType: "application/json",
		Body:        body,
		MessageId:   uuid.NewString(),
		AppId:       appName,
	}

	err = p.channel.PublishWithContext(ctx, p.exchange, queue, false, false, pub)
	p.handler.Handle(pub, err)
	return err
}

// ResetContext replaces the publisher's context, defaulting to context.Background.
func (p *RMQPublisher) ResetContext(ctx ...context.Context) {
	if len(ctx) > 0 {
		p.ctx = ctx[0]
	} else {
		p.ctx = context.Background()
	}
}

// Close releases the RabbitMQ channel and connection.
func (p *RMQPublisher) Close() {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}

// LocalPublisher is an in-memory publisher for local development.
type LocalPublisher struct {
	data datastructures.Deque
}

// NewLocalPublisher returns a LocalPublisher with the given max queue length.
func NewLocalPublisher(maxlen int) (*LocalPublisher, error) {
	data, err := datastructures.NewDeque(maxlen)
	if err != nil {
		return nil, err
	}
	return &LocalPublisher{data: *data}, nil
}

// Send stores a message in the local queue.
func (p *LocalPublisher) Send(queue string, value interface{}, headers map[string]interface{}) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}

	pub := amqp.Publishing{
		Headers:     amqp.Table(headers),
		ContentType: "application/json",
		Body:        body,
		MessageId:   uuid.NewString(),
		AppId:       appName,
	}

	p.data.Append(pub)
	return nil
}

// Len returns the number of queued messages.
func (p *LocalPublisher) Len() int {
	return p.data.Len()
}

// Get returns the message at the given index.
func (p *LocalPublisher) Get(index int) (amqp.Publishing, error) {
	var pub amqp.Publishing
	msg, err := p.data.Get(index)
	if err != nil {
		return pub, err
	}

	if m, ok := msg.(amqp.Publishing); ok {
		return m, nil
	}
	return pub, errors.New("found non-message type in data")
}

func (p *LocalPublisher) ResetContext(...context.Context) {}
func (p *LocalPublisher) Close()                          {}
