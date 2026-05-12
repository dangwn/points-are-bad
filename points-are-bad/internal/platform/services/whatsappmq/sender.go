package whatsappmq

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	sheepio "github.com/dangwn/sheep/io"
	"github.com/rabbitmq/amqp091-go"
)

const publishTimeout = 5 * time.Second

// Config contains RabbitMQ publish configuration for verification messages.
type Config struct {
	URL        string
	Exchange   string
	RoutingKey string
}

// Sender publishes verification messages and stores token mappings in Redis.
type Sender struct {
	redis      redis.AbstractRedisClient
	connection *amqp091.Connection
	channel    *amqp091.Channel
	cfg        Config
}

// NewSender creates a verification sender backed by RabbitMQ and Redis.
func NewSender(cfg Config, redisConfig *redis.RedisConfig) (*Sender, error) {
	if redisConfig == nil {
		redisConfig = &redis.RedisConfig{}
	}

	connection, err := amqp091.Dial(cfg.URL)
	if err != nil {
		return nil, err
	}

	channel, err := connection.Channel()
	if err != nil {
		_ = connection.Close()
		return nil, err
	}

	if err := channel.ExchangeDeclare(cfg.Exchange, "direct", true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return nil, err
	}
	if _, err := channel.QueueDeclare(cfg.RoutingKey, true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return nil, err
	}
	if err := channel.QueueBind(cfg.RoutingKey, cfg.RoutingKey, cfg.Exchange, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return nil, err
	}

	return &Sender{
		redis:      redis.NewClient(redisConfig),
		connection: connection,
		channel:    channel,
		cfg:        cfg,
	}, nil
}

// Enqueue stores a signup token and publishes a verification message.
func (s *Sender) Enqueue(phoneNumber string) error {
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

	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()

	return s.channel.PublishWithContext(ctx, s.cfg.Exchange, s.cfg.RoutingKey, false, false, amqp091.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}

func (s *Sender) createUserToken() (string, error) {
	for {
		token, err := createVerificationToken()
		if err != nil {
			return "", err
		}

		if existing, err := s.redis.Get(token); existing == "" && err != nil {
			return token, nil
		}
	}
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
	if s.channel != nil {
		_ = s.channel.Close()
	}
	if s.connection != nil {
		_ = s.connection.Close()
	}
}
