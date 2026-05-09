package whatsapp

import "time"

const defaultVerificationQueueSize = 1000

// VerificationMessage is the delivery payload for WhatsApp verification.
type VerificationMessage struct {
	PhoneNumber string
	CreatedAt   time.Time
}
