package platform

// VerificationSender enqueues asynchronous verification delivery work.
type VerificationSender interface {
	VerifyRecipient(string) error
	Enqueue(string) error
	IsAuthenticated() bool
	CreatePhonePairingCode(string) (string, int, error)
	PairingReason() string
	ResetAuth() error
}
