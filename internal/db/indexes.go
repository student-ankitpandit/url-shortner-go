package db

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreateIndexes() {
	indexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "shortened_url", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}

	client := ConnectToDB()
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("Failed to disconnect from the database: %v", err)
		}
	}()

	urlCollection := OpenCollection(client, "urls")
	_, err := urlCollection.Indexes().CreateOne(context.Background(), indexModel)

	if err != nil {
		log.Fatalf("Failed to create indices: %v", err)
	}
}
