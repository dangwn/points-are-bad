package email

import (
	"errors"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ses"
	c "github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
)

var errEmailQueueFull = errors.New("email verification queue is full")

// EmailDeliveryHandler processes queued email verification requests.
type EmailDeliveryHandler struct {
	emailService AbstractEmailService
	redis        redis.AbstractRedisClient
	logger       *logging.Logger
	queue        chan string
}

// NewEmailDeliveryHandler creates an EmailDeliveryHandler with the given Redis config.
func NewEmailDeliveryHandler(config *redis.RedisConfig) (*EmailDeliveryHandler, error) {
	var redisClient redis.AbstractRedisClient
	if config == nil {
		redisClient = redis.NewLocalClient(true)
	} else {
		redisClient = redis.NewClient(config)
	}

	if c.IsProd {
		sess, err := session.NewSession(&aws.Config{
			Credentials: credentials.NewStaticCredentials(
				c.AWSAccessKeyID, c.AWSSecretAccessKey, c.AWSSessionToken,
			),
			Region: aws.String(c.AWSRegion),
		})
		if err != nil {
			return nil, err
		}
		return &EmailDeliveryHandler{
			emailService: ses.New(sess),
			redis:        redisClient,
			logger:       logging.NewLogger(),
			queue:        make(chan string, c.EmailBufferSize),
		}, nil
	}

	return &EmailDeliveryHandler{
		emailService: &emptyEmailService{},
		redis:        redisClient,
		logger:       logging.NewLogger(),
		queue:        make(chan string, c.EmailBufferSize),
	}, nil
}

func (h *EmailDeliveryHandler) sendEmail(token, recipientEmail string) error {
	body := createEmailBody(token)
	html := createEmailHTML(token)

	input := &ses.SendEmailInput{
		Destination: &ses.Destination{
			ToAddresses: []*string{aws.String(recipientEmail)},
		},
		Message: &ses.Message{
			Body: &ses.Body{
				Html: &ses.Content{
					Charset: aws.String("UTF-8"),
					Data:    aws.String(html),
				},
				Text: &ses.Content{
					Charset: aws.String("UTF-8"),
					Data:    aws.String(body),
				},
			},
			Subject: &ses.Content{
				Charset: aws.String("UTF-8"),
				Data:    aws.String(c.EmailSubject),
			},
		},
		Source: aws.String(c.SenderEmail),
	}
	_, err := h.emailService.SendEmail(input)
	return err
}

func (h *EmailDeliveryHandler) createUserToken() string {
	for {
		token := createVerificationToken()
		if s, err := h.redis.Get(token); s == "" && err != nil {
			return token
		}
	}
}

// Enqueue adds an email verification request to the bounded worker queue.
func (h *EmailDeliveryHandler) Enqueue(email string) error {
	select {
	case h.queue <- email:
		return nil
	default:
		return errEmailQueueFull
	}
}

// Run starts the asynchronous queue worker.
func (h *EmailDeliveryHandler) Run() {
	go func() {
		for email := range h.queue {
			h.process(email)
		}
	}()
}

func (h *EmailDeliveryHandler) process(email string) {
	if email == "" {
		h.logger.Error("Message not of correct format")
		return
	}

	token := h.createUserToken()
	if err := h.redis.Set(token, email, c.TokenRedisExpTime); err != nil {
		h.logger.Error("Error sending to redis: " + err.Error())
		return
	}

	if c.IsProd {
		if err := h.sendEmail(token, email); err != nil {
			h.logger.Error(err)
			return
		}
		h.logger.Info("Token email sent")
	} else {
		h.logger.Info("Signup link for [" + email + "]: " + c.SignupTokenURL + token)
	}
}
