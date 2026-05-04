package email

import (
	"github.com/dangwn/points-are-bad/points-are-bad/config"
)

var (
	isProd           = config.IsProd
	emailSubject     = config.EmailSubject
	emailBase        = config.EmailBase
	emailBufferSize  = config.EmailBufferSize
	tokenSize        = config.TokenSize
	chars            = config.Chars
	senderEmail      = config.SenderEmail
	signupTokenURL   = config.SignupTokenURL
	tokenRedisExpiry = config.TokenRedisExpTime

	awsAccessKeyID     = config.AWSAccessKeyID
	awsSecretAccessKey = config.AWSSecretAccessKey
	awsRegion          = config.AWSRegion
	awsSessionToken    = config.AWSSessionToken
)
