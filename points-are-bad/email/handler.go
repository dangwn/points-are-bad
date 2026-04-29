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

type EmailDeliveryHandler struct {
	emailService AbstractEmailService
	redis        redis.AbstractRedisClient
	logger       *logging.Logger
}

func NewEmailDeliveryHandler(config *redis.RedisConfig) (*EmailDeliveryHandler, error) {
	var redisClient redis.AbstractRedisClient
	if config == nil {
		redisClient = redis.NewLocalClient(true)
	} else {
		redisClient = redis.NewClient(config)
	}

	if IS_PROD {
		if sess, err := session.NewSession(
			&aws.Config{
				Credentials: credentials.NewStaticCredentials(
					AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_SESSION_TOKEN,
				),
				Region: aws.String(AWS_REGION),
			},
		); err != nil {
			return nil, err
		} else {
			return &EmailDeliveryHandler{
				emailService: ses.New(sess),
				redis:        redisClient,
				logger:       logging.NewLogger(),
			}, nil
		}
	}
	return &EmailDeliveryHandler{
		emailService: &EmptyEmailService{},
		redis:        redisClient,
		logger:       logging.NewLogger(),
	}, nil
}

func (h *EmailDeliveryHandler) sendEmail(token, recipientEmail string) error {
	body := createEmailBody(token)
	html := createEmailHtml(token)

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
				Data:    aws.String(EMAIL_SUBJECT),
			},
		},
		Source: aws.String(SENDER_EMAIL),
	}
	_, err := h.emailService.SendEmail(input)
	return err
}

func (h *EmailDeliveryHandler) createUserToken() string {
	var token string
	for {
		token = createVerificationToken()
		if s, err := h.redis.Get(token); s == "" && err != nil {
			break
		}
	}
	return token
}

func createSignupLinkLog(token, email string) string {
	return "Signup link for [" + email + "]: " + SIGNUP_TOKEN_URL + token
}

func (h *EmailDeliveryHandler) Handle(d amq.Delivery) {
	var message map[string]string
	if err := json.Unmarshal(d.Body, &message); err != nil {
		h.logger.Error("Error decoding json:" + err.Error())
	}

	email, ok := message["email"]
	if !ok {
		h.logger.Error("Message not of correct format")
		return
	}

	token := h.createUserToken()
	if err := h.redis.Set(token, email, TOKEN_REDIS_EXP_TIME); err != nil {
		h.logger.Error("Error sending to redis: " + err.Error())
		return
	}

	if IS_PROD {
		if err := h.sendEmail(token, email); err != nil {
			h.logger.Error(err)
			return
		}
		h.logger.Info("Token email sent")
	} else {
		h.logger.Info(createSignupLinkLog(token, email))
	}
}
