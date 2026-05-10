package rabbitmq

import (
	"testing"
	"time"
)

func TestReconnectBackoff(t *testing.T) {
	t.Parallel()

	if got := reconnectBackoff(time.Second, 10*time.Second, 0); got != 0 {
		t.Fatalf("attempt 0 expected 0 got %s", got)
	}
	if got := reconnectBackoff(time.Second, 10*time.Second, 1); got != time.Second {
		t.Fatalf("attempt 1 expected 1s got %s", got)
	}
	if got := reconnectBackoff(time.Second, 10*time.Second, 4); got != 8*time.Second {
		t.Fatalf("attempt 4 expected 8s got %s", got)
	}
	if got := reconnectBackoff(time.Second, 10*time.Second, 5); got != 10*time.Second {
		t.Fatalf("attempt 5 expected cap 10s got %s", got)
	}
}
