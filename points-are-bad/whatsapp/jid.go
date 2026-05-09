package whatsapp

import (
	"context"
	"errors"

	waTypes "go.mau.fi/whatsmeow/types"
)

var ErrPhoneNumberNotOnWhatsApp = errors.New("phone number is not registered on WhatsApp")

func resolveJID(ctx context.Context, client Client, phoneNumber string) (waTypes.JID, error) {
	queryNumber := "+" + phoneNumber
	responses, err := client.IsOnWhatsApp(ctx, []string{queryNumber})
	if err != nil {
		return waTypes.EmptyJID, err
	}
	if len(responses) != 1 || !responses[0].IsIn {
		return waTypes.EmptyJID, ErrPhoneNumberNotOnWhatsApp
	}

	jid := responses[0].JID
	if jid.IsEmpty() {
		return waTypes.EmptyJID, ErrPhoneNumberNotOnWhatsApp
	}

	return jid, nil
}
