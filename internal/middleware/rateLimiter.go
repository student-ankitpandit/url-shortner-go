package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/url-shortner-go/internal/redis"
)

func RateLimiter() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		
		userId, exists := ctx.Get("user_id")

		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": "User ID is missing"})
			ctx.Abort()
			return
		}

		user_id := userId.(string)

		key := "rate:user:" + user_id

		rlCtx, rateCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer rateCancel()

		count, err := redis.RedisClient.Incr(rlCtx, key).Result()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to increment request count", "details": err.Error()})
			ctx.Abort()
			return
		}

		if count == 1 {
			_, err := redis.RedisClient.Expire(rlCtx, key, 1*time.Minute).Result()

			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to set expiration for request count", "details": err.Error()})
				ctx.Abort()
				return
			}
		}

		if count > 10 {
			ctx.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded", "details": "You have exceeded the maximum number of requests per minute"})
		}

		ctx.Set("request_count", count)
	}
}