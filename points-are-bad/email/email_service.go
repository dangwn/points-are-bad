package email

import "github.com/aws/aws-sdk-go/service/ses"

type AbstractEmailService interface {
	SendEmail(input *ses.SendEmailInput) (*ses.SendEmailOutput, error)
}

type EmptyEmailService struct{}

func (e *EmptyEmailService) SendEmail(input *ses.SendEmailInput) (*ses.SendEmailOutput, error) {
	return nil, nil
}
