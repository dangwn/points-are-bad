package sheepio

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	waTypes "go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestExtractText(t *testing.T) {
	t.Parallel()

	t.Run("conversation", func(t *testing.T) {
		t.Parallel()
		msg := &waE2E.Message{Conversation: proto.String("hello")}
		if got := extractText(msg); got != "hello" {
			t.Fatalf("expected hello, got %q", got)
		}
	})

	t.Run("extended text", func(t *testing.T) {
		t.Parallel()
		msg := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String("world")}}
		if got := extractText(msg); got != "world" {
			t.Fatalf("expected world, got %q", got)
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		if got := extractText(nil); got != "" {
			t.Fatalf("expected empty, got %q", got)
		}
	})
}

func TestMapIncomingMessage(t *testing.T) {
	t.Parallel()

	evt := &events.Message{
		Info: waTypes.MessageInfo{
			MessageSource: waTypes.MessageSource{
				Chat:   waTypes.NewJID("123", waTypes.DefaultUserServer),
				Sender: waTypes.NewJID("456", waTypes.DefaultUserServer),
			},
			PushName: "Bob",
		},
		Message: &waE2E.Message{Conversation: proto.String("hi")},
	}

	out := mapIncomingMessage(evt)
	if out.Chat == "" || out.JID == "" || out.Text != "hi" || out.PushName != "Bob" || out.ReceivedAt <= 0 {
		t.Fatalf("unexpected mapped message: %+v", out)
	}
}
