package kafka

import (
	"context"
	"errors"
	"io"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

var Reader *kafka.Reader

func InitConsumer() {
	Reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{brokerAddress()},
		Topic:   "url-clicked",
		GroupID: "url-shortner-consumer",
	})
}

func ConsumeClicks(ctx context.Context) {
	for {
		message, err := Reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
				return
			}

			log.Printf("Error reading message (retrying in 1s): %v", err)
			timer := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			continue
		}

		log.Printf("Received the message: %s", string(message.Value))
	}
}