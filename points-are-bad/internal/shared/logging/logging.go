package logging

import (
	"fmt"
	"log"
	"time"
)

type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

var LogLevelStrings = map[LogLevel]string{
	DebugLevel: "DEBUG",
	InfoLevel:  "INFO",
	WarnLevel:  "WARN",
	ErrorLevel: "ERROR",
}

type LogMessage struct {
	Level     LogLevel    `json:"log_level"`
	Timestamp time.Time   `json:"timestamp"`
	Message   interface{} `json:"message"`
}

type Logger struct {
}

func NewLogger() *Logger {
	return &Logger{}
}

func (l *Logger) Debug(message interface{}) {
	l.log(DebugLevel, message)
}

func (l *Logger) Info(message interface{}) {
	l.log(InfoLevel, message)
}

func (l *Logger) Warning(message interface{}) {
	l.log(WarnLevel, message)
}

func (l *Logger) Error(message interface{}) {
	l.log(ErrorLevel, message)
}

func (l *Logger) log(level LogLevel, message interface{}) {
	levelString := LogLevelStrings[level]

	logMessage := fmt.Sprintf("%v | %s | %v", time.Now().Format("2006-01-02 15:04:05"), levelString, message)

	log.Println(logMessage)
}
