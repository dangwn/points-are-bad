package rabbitmq

import (
	"context"
	"fmt"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

const (
	defaultReconnectBase = 1 * time.Second
	defaultReconnectMax  = 10 * time.Second
	outgoingPrefetch     = 20
)

// Config contains RabbitMQ topology settings.
type Config struct {
	URL           string
	Exchange      string
	IncomingQueue string
	OutgoingQueue string
}

// Client is a thin wrapper around AMQP connection/channel.
type Client struct {
	cfg         Config
	conn        *amqp091.Connection
	channel     *amqp091.Channel
	reconnected chan struct{}
}

// NewClient dials RabbitMQ and declares required topology.
func NewClient(cfg Config) (*Client, error) {
	c := &Client{cfg: cfg, reconnected: make(chan struct{}, 1)}
	if err := c.connect(); err != nil {
		return nil, err
	}
	return c, nil
}

// RunReconnectLoop reconnects with bounded backoff on connection closure.
func (c *Client) RunReconnectLoop(ctx context.Context) {
	for {
		if c.conn == nil {
			if !c.retryConnect(ctx) {
				return
			}
		}

		closeErr := <-c.conn.NotifyClose(make(chan *amqp091.Error, 1))
		if closeErr == nil {
			return
		}
		c.conn = nil
		c.channel = nil
		if !c.retryConnect(ctx) {
			return
		}
	}
}

func (c *Client) retryConnect(ctx context.Context) bool {
	attempt := 0
	for {
		attempt++
		if err := c.connect(); err == nil {
			select {
			case c.reconnected <- struct{}{}:
			default:
			}
			return true
		}

		backoff := reconnectBackoff(defaultReconnectBase, defaultReconnectMax, attempt)
		t := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			t.Stop()
			return false
		case <-t.C:
		}
	}
}

func (c *Client) connect() error {
	conn, err := amqp091.Dial(c.cfg.URL)
	if err != nil {
		return fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("create rabbitmq channel: %w", err)
	}

	if err := declareTopology(ch, c.cfg); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	if err := ch.Qos(outgoingPrefetch, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return fmt.Errorf("set qos: %w", err)
	}

	c.conn = conn
	c.channel = ch
	return nil
}

func declareTopology(ch *amqp091.Channel, cfg Config) error {
	if err := ch.ExchangeDeclare(cfg.Exchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange: %w", err)
	}

	if _, err := ch.QueueDeclare(cfg.IncomingQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare incoming queue: %w", err)
	}
	if _, err := ch.QueueDeclare(cfg.OutgoingQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare outgoing queue: %w", err)
	}

	if err := ch.QueueBind(cfg.IncomingQueue, cfg.IncomingQueue, cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind incoming queue: %w", err)
	}
	if err := ch.QueueBind(cfg.OutgoingQueue, cfg.OutgoingQueue, cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind outgoing queue: %w", err)
	}

	return nil
}

func reconnectBackoff(base, max time.Duration, attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}
	backoff := base * time.Duration(1<<(attempt-1))
	if backoff > max {
		return max
	}
	return backoff
}

// Channel returns the active AMQP channel.
func (c *Client) Channel() *amqp091.Channel {
	return c.channel
}

// Reconnected returns a signal channel for topology reconnects.
func (c *Client) Reconnected() <-chan struct{} {
	return c.reconnected
}

// Close closes AMQP resources.
func (c *Client) Close() {
	if c.channel != nil {
		_ = c.channel.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
