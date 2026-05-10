package sheepio

import "time"

// Status is a machine-readable lifecycle snapshot.
type Status struct {
	State        string    `json:"state"`
	Reason       string    `json:"reason"`
	PairCode     string    `json:"pair_code,omitempty"`
	PairCodeTTL  int       `json:"pair_code_ttl_seconds,omitempty"`
	LastError    string    `json:"last_error,omitempty"`
	UpdatedAtUTC time.Time `json:"updated_at_utc"`
}

// Status returns the latest lifecycle status snapshot.
func (c *Client) Status() Status {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	status := c.status
	if c.currentPairCode != "" {
		status.PairCode = c.currentPairCode
		ttl := int(time.Until(c.currentPairCodeExp).Seconds())
		if ttl > 0 {
			status.PairCodeTTL = ttl
		}
	}
	return status
}

func (c *Client) setStatus(state, reason, lastErr string) {
	c.stateMu.Lock()
	c.status.State = state
	c.status.Reason = reason
	c.status.LastError = lastErr
	c.status.UpdatedAtUTC = time.Now().UTC()
	c.stateMu.Unlock()
}
