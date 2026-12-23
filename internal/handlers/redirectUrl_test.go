package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	kafkago "github.com/segmentio/kafka-go"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"github.com/student-ankitpandit/url-shortner-go/internal/kafka"
	"github.com/student-ankitpandit/url-shortner-go/internal/model"
	"github.com/student-ankitpandit/url-shortner-go/internal/redis"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type noopProducer struct{}

func (noopProducer) WriteMessages(context.Context, ...kafkago.Message) error {
	return nil
}

func BenchmarkRedirectHandler(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)

	redis.ConnectRedis()
	defer redis.RedisClient.Close()

	router := gin.New()

	router.GET("/redirect/:shortcode", RedirectUrl())

	err := redis.RedisClient.Set(
		context.Background(),
		"url:000001",
		"http://example.com",
		0,
	).Err()

	if err != nil {
		b.Fatal(err)
	}
	defer redis.RedisClient.Del(context.Background(), "url:000001")

	b.ResetTimer()

	req := httptest.NewRequest("GET", "/redirect/000001", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusFound {
		b.Fatalf("Expected status code %d, got %d: %s", http.StatusFound, recorder.Code, recorder.Body.String())
	}
}

func TestRedirectHandler(t *testing.T) {
	err := godotenv.Load("../../.env")

	if err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)

	prevProducer := kafka.Producer
	kafka.Producer = noopProducer{}
	defer func() { kafka.Producer = prevProducer }()

	client := db.ConnectToDB()

	if client == nil {
		t.Fatal("MongoDB client is nil")
	}

	db.Client = client

	defer client.Disconnect(context.Background())

	redis.ConnectRedis()

	defer redis.RedisClient.Close()

	router := gin.New()

	router.GET("/redirect/:shortcode", RedirectUrl())

	ctx := context.Background()

	originalURL := "https://example.com"

	shortcode := bson.NewObjectID().Hex()

	urlID := bson.NewObjectID().Hex()

	urlCollection := db.OpenCollection(db.Client, "urls")
	clicksCollection := db.OpenCollection(db.Client, "clicks")

	url := &model.URL{
		ID:           urlID,
		OriginalURL:  originalURL,
		ShortenedUrl: shortcode,
		CreatedAt:    time.Now(),
	}

	_, err = urlCollection.InsertOne(ctx, url)

	if err != nil {
		t.Fatal(err)
	}

	defer urlCollection.DeleteOne(ctx, bson.D{{Key: "_id", Value: urlID}})
	defer clicksCollection.DeleteMany(ctx, bson.D{{Key: "short_code", Value: shortcode}})
	defer redis.RedisClient.Del(ctx, "url:"+shortcode)

	req := httptest.NewRequest("GET", "/redirect/"+shortcode, nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusFound, recorder.Code, recorder.Body.String())
	}
}