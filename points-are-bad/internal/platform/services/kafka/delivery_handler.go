package kafka

import (
	"fmt"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type DeliveryHandler interface {
	HandleDelivery(chan kafka.Event)
}

// Delivery handler that prints out the delivery report
type PrintDeliveryHandler struct {
	logger *logging.Logger
}

func NewPrintDeliveryHandler(logger ...*logging.Logger) *PrintDeliveryHandler {
	if len(logger) > 0 {
		if logger != nil {
			return &PrintDeliveryHandler{
				logger: logger[0],
			}
		}
	}
	return &PrintDeliveryHandler{
		logger: logging.NewLogger(),
	}
}

func (h *PrintDeliveryHandler) HandleDelivery(deliveryChannel chan kafka.Event) {
	h.logger.Info("Checking for events")
	for event := range deliveryChannel {
		var logMsg string
		switch ev := event.(type) {
		case *kafka.Message:
			if ev.TopicPartition.Error != nil {
				logMsg = fmt.Sprintf("Failed to deliver message: %v", ev.TopicPartition)
				h.logger.Error(logMsg)
			} else {
				logMsg = fmt.Sprintf("Successfully produced record to topic %s partition [%d] @ offset %v",
					*ev.TopicPartition.Topic, ev.TopicPartition.Partition, ev.TopicPartition.Offset)
				h.logger.Info(logMsg)
			}
		case *kafka.Error:
			logMsg = fmt.Sprintf("Error when delivering message: %v", ev)
			h.logger.Error(logMsg)
		}
	}
}
