package kafka

import (
	"context"
	"errors"

	"github.com/segmentio/kafka-go"
	"github.com/student-ankitpandit/url-shortner-go/internal/config"
)

type messageProducer interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

var Producer messageProducer

func brokerAddress() string {
	cfg := config.LoadConfig()
	return cfg.KafkaAddress
}

func InitProducer() {
	Producer = &kafka.Writer{
		Addr: kafka.TCP(brokerAddress()),
		Topic: "url-clicked",
		Balancer: &kafka.LeastBytes{},
	}
}

func PublishClick(ctx context.Context, message []byte) error {
	if Producer == nil {
		return errors.New("Producer not initialized")
	}
	return Producer.WriteMessages(ctx, kafka.Message{
		Value: message,
	})
}

func CloseProducer() error {
	if closer, ok := Producer.(interface{ Close() error }); ok {
		return closer.Close()
	}
	return nil
}