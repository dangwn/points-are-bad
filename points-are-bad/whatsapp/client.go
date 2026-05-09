package whatsapp

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"
)

func createClient(ctx context.Context, authDBPath string) (*whatsmeow.Client, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", authDBPath)
	container, err := sqlstore.New(ctx, "sqlite", dsn, waLog.Stdout("WhatsAppDB", "WARN", true))
	if err != nil {
		return nil, err
	}

	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, err
	}

	return whatsmeow.NewClient(device, waLog.Stdout("WhatsApp", "WARN", true)), nil
}
