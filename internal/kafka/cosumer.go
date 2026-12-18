package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)


var Reader *kafka.Reader

func InitConsumer() {
	Reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{brokerAddress()},
		Topic: "url-clicked",
		GroupID: "url-shortner-consumer",
	})
}

func ConsumerClicks(ctx context.Context) {
	for {
		message, err := Reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return 
			}

			log.Printf("Error reading message: %v", err)
			return
		}
		
		log.Printf("Received the message: %s", string(message.Value))
	}
}