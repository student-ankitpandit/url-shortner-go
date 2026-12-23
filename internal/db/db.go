package db

import (
	"log"

	"github.com/student-ankitpandit/url-shortner-go/internal/config"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)


var (
	Client *mongo.Client
	dbName string
)

func ConnectToDB() *mongo.Client {
	cfg := config.LoadConfig()
	dbName = cfg.DatabaseName

	clientOpts := options.Client().ApplyURI(cfg.DatabaseURL)

	client, err := mongo.Connect(clientOpts)
	if err != nil {
		log.Fatalf("Database can't be connected: %v", err)
	}

	Client = client
	return client
}

func OpenCollection(client *mongo.Client, collection string) *mongo.Collection {
	if dbName == "" {
		log.Fatal("Database name is not set in the configuration")
	}

	return client.Database(dbName).Collection(collection)
}