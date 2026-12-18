package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port      string
	Env       string
	DatabaseName string
	KafkaAddress string
}

func LoadConfig() Config {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		panic("DATABASE_URL environment variable is not set")
	}
	
	databaseName := os.Getenv("DATABASE_NAME")
	if databaseName == "" {
		panic("DATABASE_NAME environment variable is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000" 
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	KafkaAddress := os.Getenv("KAFKA_ADDR")
	if KafkaAddress == "" {
		KafkaAddress = "loacalhost:9092"
	}

	return Config{
		DatabaseURL: databaseURL,
		Port:      port,
		Env:       env,
		DatabaseName: databaseName,
		KafkaAddress: KafkaAddress,
	}
}