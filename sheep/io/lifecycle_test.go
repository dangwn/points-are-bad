package sheepio

import (
	"testing"
	"time"
)

func TestReconnectBackoff(t *testing.T) {
	t.Parallel()

	base := time.Second
	max := 10 * time.Second

	if got := reconnectBackoff(base, max, 0); got != 0 {
		t.Fatalf("attempt 0 expected 0 got %s", got)
	}
	if got := reconnectBackoff(base, max, 1); got != time.Second {
		t.Fatalf("attempt 1 expected 1s got %s", got)
	}
	if got := reconnectBackoff(base, max, 2); got != 2*time.Second {
		t.Fatalf("attempt 2 expected 2s got %s", got)
	}
	if got := reconnectBackoff(base, max, 5); got != 10*time.Second {
		t.Fatalf("attempt 5 expected cap at 10s got %s", got)
	}
}
