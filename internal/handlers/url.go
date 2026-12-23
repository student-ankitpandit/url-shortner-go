package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	redisv9 "github.com/redis/go-redis/v9"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"github.com/student-ankitpandit/url-shortner-go/internal/kafka"
	"github.com/student-ankitpandit/url-shortner-go/internal/model"
	appredis "github.com/student-ankitpandit/url-shortner-go/internal/redis"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/sync/singleflight"
)

var urlGroup singleflight.Group

func GetUrls() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userIDValue, exists := ctx.Get("user_id")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userID, ok := userIDValue.(string)
		if !ok {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user ID"})
			return
		}

		var userCollection *mongo.Collection = db.OpenCollection(db.Client, "users")

		requestCtx, cancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
		defer cancel()

		userFilter := bson.D{{Key: "_id", Value: userID}}

		var user model.User
		err := userCollection.FindOne(requestCtx, userFilter).Decode(&user)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "User not found", "details": err.Error()})
			return
		}

		var urls []model.URL
		urls = user.URLs

		if len(urls) == 0 {
			ctx.JSON(http.StatusOK, gin.H{"message": "No URLs found for the user"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"urls": urls})
	}
}

func ShortendUrl() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userIDValue, exists := ctx.Get("user_id")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userID, ok := userIDValue.(string)
		if !ok || userID == "" {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "User ID is invalid"})
			return
		}

		var request struct {
			URL string `json:"url" binding:"required,url"`
		}
		if err := ctx.ShouldBindJSON(&request); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   `Invalid request body; provide a valid URL in the "url" field`,
				"details": err.Error(),
			})
			return
		}

		requestCtx, cancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
		defer cancel()

		userCollection := db.OpenCollection(db.Client, "users")
		userFilter := bson.D{{Key: "_id", Value: userID}}

		var user model.User
		err := userCollection.FindOne(requestCtx, userFilter).Decode(&user)
		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": "User was not found"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve the user", "details": err.Error()})
			return
		}

		counterCollection := db.OpenCollection(db.Client, "counters")

		counterFilter := bson.D{
			{Key: "_id", Value: "url"},
		}

		update := bson.D{
			{Key: "$inc", Value: bson.D{
				{Key: "sequence", Value: 1},
			}},
		}

		opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)

		var counter model.Counter

		err = counterCollection.FindOneAndUpdate(
			requestCtx,
			counterFilter,
			update,
			opts,
		).Decode(&counter)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create/update counter", "details": err.Error()})
			return
		}

		num := big.NewInt(counter.Sequence)
		shortCode := num.Text(62)

		for len(shortCode) < 6 {
			shortCode = "0" + shortCode
		}

		url := &model.URL{}

		url.ID = bson.NewObjectID().Hex()
		url.OriginalURL = request.URL
		url.ShortenedUrl = shortCode
		url.OwnerID = userID
		url.CreatedAt = time.Now()

		_, err = userCollection.UpdateOne(requestCtx,
			bson.D{
				{Key: "_id", Value: user.ID},
				{Key: "urls", Value: nil},
			},
			bson.D{
				{Key: "$set", Value: bson.D{
					{Key: "urls", Value: bson.A{}},
				}},
			},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize the user's URL list", "details": err.Error()})
			return
		}

		urlCollection := db.OpenCollection(db.Client, "urls")
		_, err = urlCollection.InsertOne(requestCtx, url)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the URL", "details": err.Error()})
			return
		}

		updateResult, err := db.OpenCollection(db.Client, "users").UpdateOne(requestCtx, bson.D{
			{Key: "_id", Value: userID},
		}, bson.D{
			{Key: "$push", Value: bson.D{
				{Key: "urls", Value: url},
			}},
		})

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "The URL was saved, but failed to add it to the user's URL list", "details": err.Error()})
			return
		}

		if updateResult.MatchedCount == 0 {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "The URL was saved, but the user record was not updated"})
			return
		}

		scheme := "http"
		if ctx.Request.TLS != nil {
			scheme = "https"
		}
		shortURL := fmt.Sprintf("%s://%s/redirect/%s", scheme, ctx.Request.Host, shortCode)

		ctx.JSON(http.StatusCreated, gin.H{
			"message":    "URL shortened successfully",
			"short_url":  shortURL,
			"short_code": shortCode,
		})
	}
}

func RedirectUrl() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		shortcode := ctx.Param("shortcode")

		key := "url:" + shortcode
		redisGetCtx, redisGetCancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
		defer redisGetCancel()

		originalURL, err := appredis.RedisClient.Get(redisGetCtx, key).Result()
		if err != nil && !errors.Is(err, redisv9.Nil) {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read URL from cache", "details": err.Error()})
			return
		}

		if errors.Is(err, redisv9.Nil) {
			log.Printf("Redis cache MISS: shortcode=%s", shortcode)
			value, lookupErr, _ := urlGroup.Do(shortcode, func() (interface{}, error) {
				mongoCtx, mongoCancel := context.WithTimeout(ctx.Request.Context(), 3*time.Second)
				defer mongoCancel()
				urlCollection := db.OpenCollection(db.Client, "urls")

				filter := bson.D{{Key: "shortened_url", Value: shortcode}}

				var url model.URL
				if err := urlCollection.FindOne(mongoCtx, filter).Decode(&url); err != nil {
					return nil, err
				}

				redisSetCtx, redisSetCancel := context.WithTimeout(ctx.Request.Context(), 3*time.Second)
				defer redisSetCancel()
				if err := appredis.RedisClient.Set(redisSetCtx, key, url.OriginalURL, time.Hour).Err(); err != nil {
					return nil, fmt.Errorf("failed to cache URL: %w", err)
				}

				return url.OriginalURL, nil
			})
			if lookupErr != nil {
				if errors.Is(lookupErr, mongo.ErrNoDocuments) {
					ctx.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
					return
				}
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve short URL", "details": lookupErr.Error()})
				return
			}

			var ok bool
			originalURL, ok = value.(string)
			if !ok {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve short URL"})
				return
			}
		} else {
			log.Printf("Redis cache HIT: with shortcode=%s", shortcode)
		}

		if err := RecordClick(shortcode); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to record click",
				"details": err.Error(),
			})
			return
		}

		ctx.Redirect(http.StatusFound, originalURL)
	}
}

func RecordClick(shortcode string) error {
	clicksColl := db.OpenCollection(db.Client, "clicks")

	click := model.Click{
		ID:        uuid.New().String(),
		ShortCode: shortcode,
		ClickedAt: time.Now(),
	}

	message, err := json.Marshal(click)

	if err != nil {
		return fmt.Errorf("failed to marshal click data: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = clicksColl.InsertOne(ctx, click)
	if err != nil {
		return fmt.Errorf("failed to insert click data: %w", err)
	}

	kafkaCtx, kafkaCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer kafkaCancel()

	if err := kafka.PublishClick(kafkaCtx, message); err != nil {
		return fmt.Errorf("failed to publish click data to Kafka: %w", err)
	}

	log.Printf("published click event to Kafka: %s", message)

	log.Printf("click data inserted successfully: %s", message)
	return nil
}
