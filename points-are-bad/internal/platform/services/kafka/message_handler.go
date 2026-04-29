package kafka

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

var DefaultMessageHandler MessageHandler = &PrintHandler{}

type MessageHandler interface {
	HandleMessage(*kafka.Message)
}

// Messsage handler which prints the incoming kafka message
type PrintHandler struct{}

func (h *PrintHandler) HandleMessage(m *kafka.Message) {
	fmt.Printf("Recieved message: %v\n", m)
}

// Message handler which does nothing with the incoming kafka message
type DoNothingHandler struct{}

func (h *DoNothingHandler) HandleMessage(m *kafka.Message) {}

// Message handler which sends the incoming kafka message to a channel
type ChannelHandler struct {
	OutputChannel chan *kafka.Message
}

func NewChannelHandler(outputChannel chan *kafka.Message) *ChannelHandler {
	return &ChannelHandler{OutputChannel: outputChannel}
}

func (h *ChannelHandler) HandleMessage(m *kafka.Message) {
	h.OutputChannel <- m
}
