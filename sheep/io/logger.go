package sheepio

import "log"

type stdLogger struct{}

func (stdLogger) Info(msg string) {
	log.Printf("INFO: %s", msg)
}

func (stdLogger) Warn(msg string) {
	log.Printf("WARN: %s", msg)
}

func (stdLogger) Error(msg string) {
	log.Printf("ERROR: %s", msg)
}
