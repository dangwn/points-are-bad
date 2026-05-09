package platform

// VerificationSender enqueues asynchronous verification delivery work.
type VerificationSender interface {
	VerifyRecipient(string) error
	Enqueue(string) error
	IsAuthenticated() bool
	PairingStatus() (string, int)
}
