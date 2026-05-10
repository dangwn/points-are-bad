package rabbitmq

import (
	"context"
	"errors"
	"testing"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
)

type fakeSender struct {
	err error
}

func (f fakeSender) Send(ctx context.Context, msg sheepio.OutgoingMessage) error {
	return f.err
}

func TestProcessDeliveryBody(t *testing.T) {
	t.Parallel()

	t.Run("reject malformed JSON", func(t *testing.T) {
		t.Parallel()
		c := &Consumer{sender: fakeSender{}}
		if action := c.processDeliveryBody(context.Background(), []byte("{")); action != actionReject {
			t.Fatalf("expected reject action, got %v", action)
		}
	})

	t.Run("reject invalid payload", func(t *testing.T) {
		t.Parallel()
		c := &Consumer{sender: fakeSender{}}
		if action := c.processDeliveryBody(context.Background(), []byte(`{"chat":"","text":"x"}`)); action != actionReject {
			t.Fatalf("expected reject action, got %v", action)
		}
	})

	t.Run("nack on transient sender error", func(t *testing.T) {
		t.Parallel()
		c := &Consumer{sender: fakeSender{err: errors.New("temporary")}}
		if action := c.processDeliveryBody(context.Background(), []byte(`{"chat":"123@s.whatsapp.net","text":"x","createdAt":1}`)); action != actionNackRequeue {
			t.Fatalf("expected nack action, got %v", action)
		}
	})

	t.Run("ack on success", func(t *testing.T) {
		t.Parallel()
		c := &Consumer{sender: fakeSender{}}
		if action := c.processDeliveryBody(context.Background(), []byte(`{"chat":"123@s.whatsapp.net","text":"x","createdAt":1}`)); action != actionAck {
			t.Fatalf("expected ack action, got %v", action)
		}
	})
}
