package whatsappmq

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	sheepio "github.com/dangwn/sheep/io"
	"github.com/rabbitmq/amqp091-go"
)

const publishTimeout = 5 * time.Second

const (
	maxPublishAttempts = 3
	retryBaseDelay     = 200 * time.Millisecond
	retryMaxDelay      = 2 * time.Second
)

var moduleLogger = logging.NewLogger()

type amqpConnection interface {
	Channel() (amqpChannel, error)
	Close() error
	IsClosed() bool
	NotifyClose(receiver chan *amqp091.Error) chan *amqp091.Error
}

type amqpChannel interface {
	ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error)
	QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error
	Close() error
	IsClosed() bool
	NotifyClose(receiver chan *amqp091.Error) chan *amqp091.Error
}

type dialFunc func(url string) (amqpConnection, error)

type rabbitConnection struct {
	inner *amqp091.Connection
}

func (c *rabbitConnection) Channel() (amqpChannel, error) {
	ch, err := c.inner.Channel()
	if err != nil {
		return nil, err
	}

	return &rabbitChannel{inner: ch}, nil
}

func (c *rabbitConnection) Close() error { return c.inner.Close() }

func (c *rabbitConnection) IsClosed() bool { return c.inner.IsClosed() }

func (c *rabbitConnection) NotifyClose(receiver chan *amqp091.Error) chan *amqp091.Error {
	return c.inner.NotifyClose(receiver)
}

type rabbitChannel struct {
	inner *amqp091.Channel
}

func (c *rabbitChannel) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error {
	return c.inner.ExchangeDeclare(name, kind, durable, autoDelete, internal, noWait, args)
}

func (c *rabbitChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error) {
	return c.inner.QueueDeclare(name, durable, autoDelete, exclusive, noWait, args)
}

func (c *rabbitChannel) QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error {
	return c.inner.QueueBind(name, key, exchange, noWait, args)
}

func (c *rabbitChannel) PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error {
	return c.inner.PublishWithContext(ctx, exchange, key, mandatory, immediate, msg)
}

func (c *rabbitChannel) Close() error { return c.inner.Close() }

func (c *rabbitChannel) IsClosed() bool { return c.inner.IsClosed() }

func (c *rabbitChannel) NotifyClose(receiver chan *amqp091.Error) chan *amqp091.Error {
	return c.inner.NotifyClose(receiver)
}

func defaultDial(url string) (amqpConnection, error) {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, err
	}

	return &rabbitConnection{inner: conn}, nil
}

func loggerf(level logLevel, format string, v ...interface{}) {
	if moduleLogger == nil {
		return
	}

	message := fmt.Sprintf(format, v...)
	if level == warnLevel {
		moduleLogger.Warning(message)
		return
	}
	moduleLogger.Debug(message)
}

type logLevel int

const (
	debugLevel logLevel = iota
	warnLevel
)

// Config contains RabbitMQ publish configuration for verification messages.
type Config struct {
	URL        string
	Exchange   string
	RoutingKey string
}

// Sender publishes verification messages and stores token mappings in Redis.
type Sender struct {
	redis redis.AbstractRedisClient
	cfg   Config

	dial dialFunc

	mu         sync.Mutex
	connection amqpConnection
	channel    amqpChannel

	publishTimeout     time.Duration
	maxPublishAttempts int
	retryBaseDelay     time.Duration
	retryMaxDelay      time.Duration
	sleep              func(time.Duration)
}

// NewSender creates a verification sender backed by RabbitMQ and Redis.
func NewSender(cfg Config, redisConfig *redis.RedisConfig) (*Sender, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	if redisConfig == nil {
		redisConfig = &redis.RedisConfig{}
	}

	sender := &Sender{
		redis:              redis.NewClient(redisConfig),
		cfg:                cfg,
		dial:               defaultDial,
		publishTimeout:     publishTimeout,
		maxPublishAttempts: maxPublishAttempts,
		retryBaseDelay:     retryBaseDelay,
		retryMaxDelay:      retryMaxDelay,
		sleep:              time.Sleep,
	}

	if _, err := sender.ensureConnected(); err != nil {
		loggerf(warnLevel, "whatsappmq sender initial connection failed: %v", err)
		return nil, err
	}

	return sender, nil
}

// Enqueue stores a signup token and publishes a verification message.
func (s *Sender) Enqueue(phoneNumber string) error {
	phoneNumber = strings.TrimSpace(phoneNumber)
	if phoneNumber == "" {
		return errors.New("phone number cannot be empty")
	}

	token, err := s.createUserToken()
	if err != nil {
		return err
	}

	if err := s.redis.Set(token, phoneNumber, config.TokenRedisExpTime); err != nil {
		return err
	}

	text := config.VerificationMessageBase + config.SignupTokenURL + token
	number := phoneNumber
	msg := sheepio.OutgoingMessage{
		Number:    &number,
		Text:      text,
		CreatedAt: time.Now().UnixMilli(),
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	if err := s.publishWithRetry(body); err != nil {
		loggerf(warnLevel, "whatsappmq publish failed after retries: %v", err)
		if cleanupErr := s.redis.Del(token); cleanupErr != nil {
			loggerf(warnLevel, "whatsappmq token cleanup failed after publish error: %v", cleanupErr)
			return errors.Join(err, cleanupErr)
		}
		loggerf(debugLevel, "whatsappmq token cleanup succeeded after publish failure")
		return err
	}

	return nil
}

func (s *Sender) publishWithRetry(body []byte) error {
	attempts := s.maxPublishAttempts
	if attempts < 1 {
		attempts = 1
	}

	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		attemptNum := attempt + 1
		channel, err := s.ensureConnected()
		if err != nil {
			loggerf(warnLevel, "whatsappmq publish attempt %d/%d unable to ensure connection: %v", attemptNum, attempts, err)
			lastErr = err
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), s.publishTimeout)
			err = channel.PublishWithContext(ctx, s.cfg.Exchange, s.cfg.RoutingKey, false, false, amqp091.Publishing{
				ContentType: "application/json",
				Body:        body,
			})
			cancel()
			if err == nil {
				if attempt > 0 {
					loggerf(debugLevel, "whatsappmq publish succeeded on retry %d/%d", attemptNum, attempts)
				}
				return nil
			}
			loggerf(warnLevel, "whatsappmq publish attempt %d/%d failed: %v", attemptNum, attempts, err)
			lastErr = err
		}

		s.invalidateConnection()

		if attempt == attempts-1 {
			break
		}

		delay := s.nextRetryDelay(attempt)
		if delay > 0 {
			loggerf(debugLevel, "whatsappmq retrying publish in %s", delay)
			s.sleep(delay)
		}
	}

	if lastErr == nil {
		return errors.New("failed to publish signup verification message")
	}

	return lastErr
}

func (s *Sender) nextRetryDelay(attempt int) time.Duration {
	delay := s.retryBaseDelay
	for i := 0; i < attempt; i++ {
		delay *= 2
		if delay >= s.retryMaxDelay {
			return s.retryMaxDelay
		}
	}

	if delay > s.retryMaxDelay {
		return s.retryMaxDelay
	}

	return delay
}

func (s *Sender) ensureConnected() (amqpChannel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.connection != nil && s.channel != nil && !s.connection.IsClosed() && !s.channel.IsClosed() {
		return s.channel, nil
	}

	loggerf(debugLevel, "whatsappmq establishing RabbitMQ connection")

	if err := s.connectLocked(); err != nil {
		loggerf(warnLevel, "whatsappmq failed to establish RabbitMQ connection: %v", err)
		return nil, err
	}

	loggerf(debugLevel, "whatsappmq RabbitMQ connection established")

	return s.channel, nil
}

func (s *Sender) connectLocked() error {
	s.closeLocked()

	connection, err := s.dial(s.cfg.URL)
	if err != nil {
		return err
	}

	channel, err := connection.Channel()
	if err != nil {
		_ = connection.Close()
		return err
	}

	if err := channel.ExchangeDeclare(s.cfg.Exchange, "direct", true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return err
	}
	if _, err := channel.QueueDeclare(s.cfg.RoutingKey, true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return err
	}
	if err := channel.QueueBind(s.cfg.RoutingKey, s.cfg.RoutingKey, s.cfg.Exchange, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return err
	}

	s.connection = connection
	s.channel = channel
	s.watchConnectionClose(connection, channel)

	return nil
}

func (s *Sender) watchConnectionClose(connection amqpConnection, channel amqpChannel) {
	connectionNotify := connection.NotifyClose(make(chan *amqp091.Error, 1))
	channelNotify := channel.NotifyClose(make(chan *amqp091.Error, 1))

	go func() {
		if err, ok := <-connectionNotify; ok && err != nil {
			loggerf(warnLevel, "whatsappmq connection closed: %v", err)
			s.invalidateIfCurrent(connection, channel)
		}
	}()

	go func() {
		if err, ok := <-channelNotify; ok && err != nil {
			loggerf(warnLevel, "whatsappmq channel closed: %v", err)
			s.invalidateIfCurrent(connection, channel)
		}
	}()
}

func (s *Sender) invalidateIfCurrent(connection amqpConnection, channel amqpChannel) {
	s.mu.Lock()
	if s.connection != connection || s.channel != channel {
		s.mu.Unlock()
		return
	}
	s.closeLocked()
	s.mu.Unlock()
}

func (s *Sender) invalidateConnection() {
	s.mu.Lock()
	s.closeLocked()
	s.mu.Unlock()
}

func (s *Sender) closeLocked() {
	if s.channel != nil {
		_ = s.channel.Close()
		s.channel = nil
	}
	if s.connection != nil {
		_ = s.connection.Close()
		s.connection = nil
	}
}

func (s *Sender) createUserToken() (string, error) {
	for {
		token, err := createVerificationToken()
		if err != nil {
			return "", err
		}

		if _, err := s.redis.Get(token); err != nil {
			return token, nil
		}
	}
}

func validateConfig(cfg Config) error {
	if strings.TrimSpace(cfg.URL) == "" {
		return errors.New("rabbitmq url cannot be empty")
	}

	if strings.TrimSpace(cfg.Exchange) == "" {
		return errors.New("rabbitmq exchange cannot be empty")
	}

	if strings.TrimSpace(cfg.RoutingKey) == "" {
		return errors.New("rabbitmq routing key cannot be empty")
	}

	return nil
}

func createVerificationToken() (string, error) {
	n := len(config.Chars)
	if n == 0 {
		return "", errors.New("verification token charset cannot be empty")
	}

	b := make([]rune, config.TokenSize)
	max := big.NewInt(int64(n))
	for i := range b {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = config.Chars[idx.Int64()]
	}

	return string(b), nil
}

// Close closes underlying AMQP resources.
func (s *Sender) Close() {
	s.invalidateConnection()
}
