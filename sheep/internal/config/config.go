package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
)

// Config contains runtime configuration for sheepd.
type Config struct {
	HTTPAddr                  string
	LogLevel                  string
	WhatsAppAuthDBPath        string
	WhatsAppSendTimeoutSecond int
	WhatsAppMode              sheepio.Mode
	RabbitMQURL               string
	RabbitMQExchange          string
	RabbitMQIncomingQueue     string
	RabbitMQOutgoingQueue     string
}

// Load reads configuration from env vars with defaults.
func Load() (Config, error) {
	mode, err := parseMode(getEnv("WHATSAPP_MODE", "both"))
	if err != nil {
		return Config{}, err
	}

	timeoutSeconds, err := strconv.Atoi(getEnv("WHATSAPP_SEND_TIMEOUT_SECONDS", "10"))
	if err != nil || timeoutSeconds <= 0 {
		return Config{}, fmt.Errorf("invalid WHATSAPP_SEND_TIMEOUT_SECONDS")
	}

	cfg := Config{
		HTTPAddr:                  getEnv("SHEEP_HTTP_ADDR", ":8484"),
		LogLevel:                  getEnv("SHEEP_LOG_LEVEL", "info"),
		WhatsAppAuthDBPath:        getEnv("WHATSAPP_AUTH_DB_PATH", "~/.sheep/auth.db"),
		WhatsAppSendTimeoutSecond: timeoutSeconds,
		WhatsAppMode:              mode,
		RabbitMQURL:               getEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"),
		RabbitMQExchange:          getEnv("RABBITMQ_EXCHANGE", "whatsapp-io"),
		RabbitMQIncomingQueue:     getEnv("RABBITMQ_INCOMING_QUEUE", "incoming-messages"),
		RabbitMQOutgoingQueue:     getEnv("RABBITMQ_OUTGOING_QUEUE", "outgoing-messages"),
	}

	cfg.WhatsAppAuthDBPath = expandHome(cfg.WhatsAppAuthDBPath)

	return cfg, nil
}

func parseMode(mode string) (sheepio.Mode, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "send":
		return sheepio.ModeSend, nil
	case "receive":
		return sheepio.ModeReceive, nil
	case "both":
		return sheepio.ModeBidirectional, nil
	default:
		return 0, fmt.Errorf("invalid WHATSAPP_MODE: %s", mode)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

func expandHome(path string) string {
	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return home
	}

	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~/"))
	}

	return path
}
