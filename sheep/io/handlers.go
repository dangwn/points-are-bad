package sheepio

import (
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

func extractText(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if c := msg.GetConversation(); c != "" {
		return c
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil {
		if t := ext.GetText(); t != "" {
			return t
		}
	}
	return ""
}

func mapIncomingMessage(evt *events.Message) IncomingMessage {
	return IncomingMessage{
		JID:        evt.Info.Sender.String(),
		Chat:       evt.Info.Chat.String(),
		PushName:   evt.Info.PushName,
		Text:       extractText(evt.Message),
		ReceivedAt: time.Now().UnixMilli(),
	}
}
