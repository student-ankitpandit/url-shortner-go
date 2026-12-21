package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/student-ankitpandit/url-shortner-go/internal/config"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"github.com/student-ankitpandit/url-shortner-go/internal/kafka"
	"github.com/student-ankitpandit/url-shortner-go/internal/middleware"
	"github.com/student-ankitpandit/url-shortner-go/internal/redis"
	"github.com/student-ankitpandit/url-shortner-go/internal/routes"
)

func main() {
	router := gin.Default()

	router.Use(middleware.RequestId())

	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using environment variables", err)
	}

	client := db.ConnectToDB()

	db.Client = client

	cfg := config.LoadConfig()

	err = client.Ping(context.Background(), nil)

	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}
	log.Println("MongoDB connected successfully!")

	db.CreateIndexes()
	redis.ConnectRedis()

	kafka.InitProducer()
	kafka.InitConsumer()

	consumerCtx, stopConsumer := context.WithCancel(context.Background())

	consumerDone := make(chan struct{})

	go func() {
		defer close(consumerDone)
		kafka.ConsumeClicks(consumerCtx)
	}()

	defer func() {
		if err := redis.RedisClient.Close(); err != nil {
			log.Printf("Failed to disconnect from Redis: %v", err)
		}
	}()

	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Fatalf("Failed to disconnect from MongoDB: %v", err)
		}
	}()

	routes.RegisterRoutes(router)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start!!")
		}
	}()

	if err := kafka.Reader.Close(); err != nil {
		log.Printf("Failed to close Kafka consumer: %v", err)
	}
	<-consumerDone

	log.Println("Consumer shut down successfully.")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case sig := <-quit:
		log.Printf("Received %s, shutting down", sig)
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Printf("Server failed: %v", err)
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	
	log.Println("Shutting down server...")
	stopConsumer()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown failed: %v", err)
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Server close failed: %v", closeErr)
		}
	}

	log.Println("Server shut down successfully.")
}
