package sheepio

import "time"

// Mode controls which message paths are active.
type Mode uint8

const (
	ModeSend Mode = 1 << iota
	ModeReceive
	ModeBidirectional = ModeSend | ModeReceive
)

const (
	defaultSendTimeout          = 10 * time.Second
	defaultPairCodeLifetime     = 150 * time.Second
	defaultReconnectBaseBackoff = 1 * time.Second
	defaultReconnectMaxBackoff  = 10 * time.Second
)

// Logger provides lightweight leveled logging for the client.
type Logger interface {
	Info(msg string)
	Warn(msg string)
	Error(msg string)
}

// ReconnectPolicy controls reconnect backoff behavior.
type ReconnectPolicy struct {
	Base time.Duration
	Max  time.Duration
}

// Options configures the WhatsApp IO client.
type Options struct {
	AuthDBPath      string
	Mode            Mode
	BusBufferSize   int
	SendTimeout     time.Duration
	PairCodeTTL     time.Duration
	ReconnectPolicy ReconnectPolicy
	Logger          Logger
}

func (o *Options) setDefaults() {
	if o.Mode == 0 {
		o.Mode = ModeBidirectional
	}
	if o.BusBufferSize <= 0 {
		o.BusBufferSize = defaultMessageBusBufferSize
	}
	if o.SendTimeout <= 0 {
		o.SendTimeout = defaultSendTimeout
	}
	if o.PairCodeTTL <= 0 {
		o.PairCodeTTL = defaultPairCodeLifetime
	}
	if o.ReconnectPolicy.Base <= 0 {
		o.ReconnectPolicy.Base = defaultReconnectBaseBackoff
	}
	if o.ReconnectPolicy.Max <= 0 {
		o.ReconnectPolicy.Max = defaultReconnectMaxBackoff
	}
	if o.ReconnectPolicy.Base > o.ReconnectPolicy.Max {
		o.ReconnectPolicy.Base = o.ReconnectPolicy.Max
	}
}

func (m Mode) allowsSend() bool {
	return m&ModeSend != 0
}

func (m Mode) allowsReceive() bool {
	return m&ModeReceive != 0
}
