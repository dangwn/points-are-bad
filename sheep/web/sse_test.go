package web

import (
	"testing"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
)

func TestLateSubscriberReceivesLatestStatus(t *testing.T) {
	t.Parallel()

	hub := NewSSEHub()
	hub.BroadcastStatus(sheepio.Status{State: sheepio.StatusPairingReady, Reason: sheepio.StatusPairingReady})

	client := hub.register()
	defer hub.remove(client.id)

	select {
	case ev := <-client.events:
		if ev == "" {
			t.Fatalf("expected non-empty event")
		}
	default:
		t.Fatalf("expected cached status event for late subscriber")
	}
}
