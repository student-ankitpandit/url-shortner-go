package db

import (
	"log"

	"github.com/student-ankitpandit/url-shortner-go/internal/config"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)


func ConnectToDB() *mongo.Client {
	cfg := config.LoadConfig()
	
	clientOpts := options.Client().ApplyURI(cfg.DatabaseURL)
	
	client, err := mongo.Connect(clientOpts)
	if err != nil {
		log.Fatalf("Database can't be connected: %v", err)
	}
	
	return client
}

var Client *mongo.Client

func OpenCollection(client *mongo.Client, collection string) *mongo.Collection {
	cfg := config.LoadConfig()
	
	dbName := cfg.DatabaseName
	
	if dbName == "" {
		log.Fatal("Database name is not set in the configuration")
	}

	coll := client.Database(dbName).Collection(collection)
	return coll
}