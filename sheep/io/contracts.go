package sheepio

// IncomingMessage represents a message received from WhatsApp.
type IncomingMessage struct {
	JID        string `json:"jid"`
	Chat       string `json:"chat"`
	PushName   string `json:"pushName"`
	Text       string `json:"text"`
	ReceivedAt int64  `json:"receivedAt"`
}

// OutgoingMessage represents a message sent to WhatsApp.
type OutgoingMessage struct {
	Chat      string `json:"chat"`
	Text      string `json:"text"`
	CreatedAt int64  `json:"createdAt"`
}

// MessageBus provides buffered channels for inbound and outbound messages.
type MessageBus struct {
	Incoming chan IncomingMessage
	Outgoing chan OutgoingMessage
}

const defaultMessageBusBufferSize = 100

// NewMessageBus creates a message bus with a configurable buffer size.
func NewMessageBus(bufferSize int) *MessageBus {
	if bufferSize <= 0 {
		bufferSize = defaultMessageBusBufferSize
	}

	return &MessageBus{
		Incoming: make(chan IncomingMessage, bufferSize),
		Outgoing: make(chan OutgoingMessage, bufferSize),
	}
}
