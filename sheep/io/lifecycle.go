package sheepio

import "time"

const (
	StatusAwaitingPhonePairing = "awaiting_phone_pairing"
	StatusPairingReady         = "pairing_ready"
	StatusPairCodeAvailable    = "pair_code_available"
	StatusAuthenticated        = "authenticated"
	StatusReconnecting         = "reconnecting"
	StatusTransportDropped     = "transport_dropped"
	StatusSessionStartFailed   = "session_start_failed"
	StatusAuthResetRequested   = "auth_reset_requested"
	StatusAuthResetFailed      = "auth_reset_failed"
)

func reconnectBackoff(base, max time.Duration, attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	backoff := base * time.Duration(1<<(attempt-1))
	if backoff > max {
		return max
	}

	return backoff
}
