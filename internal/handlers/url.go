package handlers

import (
	"context"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"github.com/student-ankitpandit/url-shortner-go/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/sync/singleflight"
)

var urlGroup singleflight.Group

func getUrls() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userId, exists := ctx.Get("userId")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userID, ok := userId.(string)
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
		userId, exists := ctx.Get("userId")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userID, ok := userId.(string)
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
		shortURL := num.Text(62)

		for len(shortURL) < 6 {
			shortURL = "0" + shortURL
		}

		ctx.JSON(http.StatusOK, gin.H{"short_url": shortURL})

		var longUrl struct {
			URL string `json:"url"`
		}

		err = ctx.ShouldBindJSON(&longUrl)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid url payload", "detail": err.Error()})
			return
		}

		url := &model.URL{}

		url.ID = bson.NewObjectID().Hex()
		url.OriginalURL = longUrl.URL
		url.ShortendUrl = shortURL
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
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize the user's url list", "details": err.Error()})
			return
		}

		urlCollection := db.OpenCollection(db.Client, "urls")
		_, err = urlCollection.InsertOne(requestCtx, url)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert URL", "details": err.Error()})
			return
		}

		userExists, err := db.OpenCollection(db.Client, "users").UpdateOne(requestCtx, bson.D{
			{Key: "_id", Value: userID},
		}, bson.D{
			{Key: "$push", Value: bson.D{
				{Key: "urls", Value: url},
			}},
		})

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user's URL list", "details": err.Error()})
			return
		}

		if userExists.MatchedCount == 0 {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Url was create but the user not found"})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{"message": "URL shortened successfully", "short_url": shortURL})
	}
}