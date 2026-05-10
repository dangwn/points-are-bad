package app

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dangwn/points-are-bad/sheep/internal/config"
	"github.com/dangwn/points-are-bad/sheep/internal/rabbitmq"
	sheepio "github.com/dangwn/points-are-bad/sheep/io"
	"github.com/dangwn/points-are-bad/sheep/web"
)

// Run wires and runs sheepd until context cancellation.
func Run(ctx context.Context, cfg config.Config) error {
	if err := os.MkdirAll(filepath.Dir(cfg.WhatsAppAuthDBPath), 0o755); err != nil {
		return err
	}

	client, err := sheepio.NewClient(sheepio.Options{
		AuthDBPath:    cfg.WhatsAppAuthDBPath,
		Mode:          cfg.WhatsAppMode,
		SendTimeout:   time.Duration(cfg.WhatsAppSendTimeoutSecond) * time.Second,
		BusBufferSize: 100,
	})
	if err != nil {
		return err
	}
	if err := client.Start(ctx); err != nil {
		return err
	}
	defer client.Stop()

	rmqConfig := rabbitmq.Config{
		URL:           cfg.RabbitMQURL,
		Exchange:      cfg.RabbitMQExchange,
		IncomingQueue: cfg.RabbitMQIncomingQueue,
		OutgoingQueue: cfg.RabbitMQOutgoingQueue,
	}
	rmqClient, err := rabbitmq.NewClient(rmqConfig)
	if err != nil {
		return err
	}
	defer rmqClient.Close()

	go rmqClient.RunReconnectLoop(ctx)

	publisher := rabbitmq.NewPublisher(rmqClient, rmqConfig)
	consumer := rabbitmq.NewConsumer(rmqClient, rmqConfig, client)

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case incoming := <-client.Incoming():
				_ = publisher.PublishIncoming(ctx, incoming)
			}
		}
	}()

	go func() {
		_ = consumer.Run(ctx)
	}()

	hub := web.NewSSEHub()
	handler := web.NewHandlerFromClient(client, hub)
	hub.BroadcastStatus(client.Status())
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				hub.BroadcastStatus(client.Status())
			}
		}
	}()
	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: handler,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	return server.ListenAndServe()
}
