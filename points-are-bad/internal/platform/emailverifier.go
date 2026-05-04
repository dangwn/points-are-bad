package platform

// EmailVerifier enqueues verification email work for asynchronous delivery.
type EmailVerifier interface {
	Enqueue(string) error
}
