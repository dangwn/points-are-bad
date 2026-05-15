package platform

// VerificationSender enqueues asynchronous verification delivery work.
type VerificationSender interface {
	Enqueue(string) error
}
