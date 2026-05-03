package email

import "github.com/aws/aws-sdk-go/service/ses"

// AbstractEmailService abstracts email sending for testability.
type AbstractEmailService interface {
	SendEmail(input *ses.SendEmailInput) (*ses.SendEmailOutput, error)
}

type emptyEmailService struct{}

func (e *emptyEmailService) SendEmail(*ses.SendEmailInput) (*ses.SendEmailOutput, error) {
	return nil, nil
}
