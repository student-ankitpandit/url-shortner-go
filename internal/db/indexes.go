package db

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreateIndexes() {
	indexModels := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "shortened_url", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "owner_id", Value: 1},
			},
		},
	}

	if Client == nil {
		log.Fatal("Database client is not initialized")
	}

	urlCollection := OpenCollection(Client, "urls")
	_, err := urlCollection.Indexes().CreateMany(context.Background(), indexModels)

	if err != nil {
		log.Fatalf("Failed to create indices: %v", err)
	}
}
