package sheepio

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
)

// PairCode creates or returns a non-expired phone-link pair code.
func (c *Client) PairCode(ctx context.Context, phone string) (string, int, error) {
	if strings.TrimSpace(phone) == "" {
		return "", 0, ErrInvalidPhone
	}
	if c.IsAuthenticated() {
		return "", 0, ErrAlreadyAuthenticated
	}

	c.stateMu.Lock()
	if c.currentPairCode != "" && c.currentPairCodePhone == phone {
		remaining := int(time.Until(c.currentPairCodeExp).Seconds())
		if remaining > 0 {
			code := c.currentPairCode
			c.stateMu.Unlock()
			c.setStatus(StatusPairCodeAvailable, StatusPairCodeAvailable, "")
			return code, remaining, nil
		}
		c.currentPairCode = ""
		c.currentPairCodePhone = ""
		c.currentPairCodeExp = time.Time{}
	}
	ready := c.pairingReadyForPhone
	c.stateMu.Unlock()

	if !ready {
		return "", 0, ErrPairingNotReady
	}

	pairCtx, cancel := context.WithTimeout(ctx, c.opts.SendTimeout)
	defer cancel()

	code, err := c.getWA().PairPhone(pairCtx, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		return "", 0, fmt.Errorf("failed to create phone pairing code: %w", err)
	}

	c.stateMu.Lock()
	c.currentPairCode = code
	c.currentPairCodePhone = phone
	c.currentPairCodeExp = time.Now().Add(c.opts.PairCodeTTL)
	c.stateMu.Unlock()

	c.setStatus(StatusPairCodeAvailable, StatusPairCodeAvailable, "")
	return code, int(c.opts.PairCodeTTL.Seconds()), nil
}

// ResetAuth clears local session state and requests reconnect + re-pairing.
func (c *Client) ResetAuth(ctx context.Context) error {
	_ = ctx
	c.authed.Store(false)
	c.clearPairCodeState()
	c.setStatus(StatusAuthResetRequested, StatusAuthResetRequested, "")
	c.requestReconnect("reset_auth")
	return nil
}

func (c *Client) markPairingReady() {
	c.stateMu.Lock()
	c.pairingReadyForPhone = true
	c.currentPairCode = ""
	c.currentPairCodePhone = ""
	c.currentPairCodeExp = time.Time{}
	c.stateMu.Unlock()
}

func (c *Client) clearPairCodeState() {
	c.stateMu.Lock()
	c.pairingReadyForPhone = false
	c.currentPairCode = ""
	c.currentPairCodePhone = ""
	c.currentPairCodeExp = time.Time{}
	c.stateMu.Unlock()
}
