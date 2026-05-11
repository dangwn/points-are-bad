package whatsappmq

import (
	"context"
	"encoding/json"
	"math/rand"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	sheepio "github.com/dangwn/sheep/io"
	"github.com/rabbitmq/amqp091-go"
)

const publishTimeout = 5 * time.Second

type Config struct {
	URL        string
	Exchange   string
	RoutingKey string
}

type Sender struct {
	redis      redis.AbstractRedisClient
	connection *amqp091.Connection
	channel    *amqp091.Channel
	cfg        Config
}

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

func (s *Sender) Enqueue(phoneNumber string) error {
	token := s.createUserToken()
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

func (s *Sender) createUserToken() string {
	for {
		token := createVerificationToken()
		if existing, err := s.redis.Get(token); existing == "" && err != nil {
			return token
		}
	}
}

func createVerificationToken() string {
	b := make([]rune, config.TokenSize)
	n := len(config.Chars)
	for i := range b {
		b[i] = config.Chars[rand.Intn(n)]
	}

	return string(b)
}

func (s *Sender) Close() {
	if s.channel != nil {
		_ = s.channel.Close()
	}
	if s.connection != nil {
		_ = s.connection.Close()
	}
}
