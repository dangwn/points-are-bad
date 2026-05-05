package logging

import (
	"log"
	"time"
)

// LogLevel represents the severity of a log message.
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

var logLevelStrings = map[LogLevel]string{
	DebugLevel: "DEBUG",
	InfoLevel:  "INFO",
	WarnLevel:  "WARN",
	ErrorLevel: "ERROR",
}

// Logger provides structured logging with severity levels.
type Logger struct{}

// NewLogger returns a new Logger.
func NewLogger() *Logger {
	return &Logger{}
}

// Debug logs a debug-level message.
func (l *Logger) Debug(message interface{}) { l.log(DebugLevel, message) }

// Info logs an info-level message.
func (l *Logger) Info(message interface{}) { l.log(InfoLevel, message) }

// Warning logs a warning-level message.
func (l *Logger) Warning(message interface{}) { l.log(WarnLevel, message) }

// Error logs an error-level message.
func (l *Logger) Error(message interface{}) { l.log(ErrorLevel, message) }

func (l *Logger) log(level LogLevel, message interface{}) {
	log.Printf("%v | %s | %v\n", time.Now().Format("2006-01-02 15:04:05"), logLevelStrings[level], message)
}
