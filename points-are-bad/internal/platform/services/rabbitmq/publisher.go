package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/datastructures"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	amqp "github.com/rabbitmq/amqp091-go"
)

type AbstractPublisher interface {
	Send(string, interface{}, map[string]interface{}) error
	ResetContext(...context.Context)
	Close()
}

type RMQPublisher struct {
	Config *PublisherConfig

	conn    *amqp.Connection
	channel *amqp.Channel
	ctx     context.Context

	exchange string

	handler PublishHandler

	logger *logging.Logger
}

func NewRMQPublisher(config *PublisherConfig) (*RMQPublisher, error) {
	conn, err := amqp.Dial(config.ConstructRabbitMQUrl())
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
		Config: config,

		conn:    conn,
		channel: channel,
		ctx:     config.Context,

		exchange: config.Exchange,

		handler: config.PubHandler,

		logger: config.Logger,
	}, nil
}

func (p *RMQPublisher) Send(queue string, value interface{}, headers map[string]interface{}) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(p.ctx, PUB_TIMEOUT)
	defer cancel()

	pub := amqp.Publishing{
		Headers:     amqp.Table(headers),
		ContentType: "application/json",
		Body:        body,
		MessageId:   uuid.NewString(),
		AppId:       APP_NAME,
	}

	err = p.channel.PublishWithContext(ctx, p.exchange, queue, false, false, pub)
	p.handler.Handle(pub, err)

	return err
}

func (p *RMQPublisher) ResetContext(ctx ...context.Context) {
	if len(ctx) > 0 {
		p.ctx = ctx[0]
	} else {
		p.ctx = context.Background()
	}
}

func (p *RMQPublisher) Close() {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}

/********************************/
/***** Local Mock Publisher *****/
/********************************/

type LocalPublisher struct {
	data datastructures.Deque
}

func NewLocalPublisher(maxlen int) (*LocalPublisher, error) {
	data, err := datastructures.NewDeque(maxlen)
	if err != nil {
		return nil, err
	}

	return &LocalPublisher{
		data: *data,
	}, nil
}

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
		AppId:       APP_NAME,
	}

	p.data.Append(pub)
	return nil
}

func (p *LocalPublisher) Len() int {
	return p.data.Len()
}

func (p *LocalPublisher) Get(index int) (amqp.Publishing, error) {
	var pub amqp.Publishing
	msg, err := p.data.Get(index)
	if err != nil {
		return pub, err
	}

	switch m := msg.(type) {
	case amqp.Publishing:
		return m, nil
	}
	return pub, errors.New("found non-message type in data")
}

func (p *LocalPublisher) ResetContext(ctx ...context.Context) {}

func (p *LocalPublisher) Close() {}
