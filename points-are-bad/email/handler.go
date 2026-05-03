package email

import (
	"encoding/json"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ses"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	amq "github.com/rabbitmq/amqp091-go"
)

// EmailDeliveryHandler processes email verification messages from RabbitMQ.
type EmailDeliveryHandler struct {
	emailService AbstractEmailService
	redis        redis.AbstractRedisClient
	logger       *logging.Logger
}

// NewEmailDeliveryHandler creates an EmailDeliveryHandler with the given Redis config.
func NewEmailDeliveryHandler(config *redis.RedisConfig) (*EmailDeliveryHandler, error) {
	var redisClient redis.AbstractRedisClient
	if config == nil {
		redisClient = redis.NewLocalClient(true)
	} else {
		redisClient = redis.NewClient(config)
	}

	if isProd {
		sess, err := session.NewSession(&aws.Config{
			Credentials: credentials.NewStaticCredentials(
				awsAccessKeyID, awsSecretAccessKey, awsSessionToken,
			),
			Region: aws.String(awsRegion),
		})
		if err != nil {
			return nil, err
		}
		return &EmailDeliveryHandler{
			emailService: ses.New(sess),
			redis:        redisClient,
			logger:       logging.NewLogger(),
		}, nil
	}

	return &EmailDeliveryHandler{
		emailService: &emptyEmailService{},
		redis:        redisClient,
		logger:       logging.NewLogger(),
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
				Data:    aws.String(emailSubject),
			},
		},
		Source: aws.String(senderEmail),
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

// Handle processes an incoming RabbitMQ delivery containing an email address.
func (h *EmailDeliveryHandler) Handle(d amq.Delivery) {
	var message map[string]string
	if err := json.Unmarshal(d.Body, &message); err != nil {
		h.logger.Error("Error decoding json:" + err.Error())
		return
	}

	email, ok := message["email"]
	if !ok {
		h.logger.Error("Message not of correct format")
		return
	}

	token := h.createUserToken()
	if err := h.redis.Set(token, email, tokenRedisExpiry); err != nil {
		h.logger.Error("Error sending to redis: " + err.Error())
		return
	}

	if isProd {
		if err := h.sendEmail(token, email); err != nil {
			h.logger.Error(err)
			return
		}
		h.logger.Info("Token email sent")
	} else {
		h.logger.Info("Signup link for [" + email + "]: " + signupTokenURL + token)
	}
}
