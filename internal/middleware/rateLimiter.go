package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	redisv9 "github.com/redis/go-redis/v9"
	"github.com/student-ankitpandit/url-shortner-go/internal/redis"
)

var rateLimitScript = redisv9.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then
	redis.call("EXPIRE", KEYS[1], ARGV[1])
end
return count
`)

func RateLimiter() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userId, exists := ctx.Get("user_id")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": "User ID is missing"})
			ctx.Abort()
			return
		}

		userID, ok := userId.(string)
		if !ok || userID == "" {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
			ctx.Abort()
			return
		}

		key := "rate:user:" + userID

		rlCtx, rateCancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
		defer rateCancel()

		count, err := rateLimitScript.Run(rlCtx, redis.RedisClient, []string{key}, int(time.Minute.Seconds())).Int64()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to increment request count", "details": err.Error()})
			ctx.Abort()
			return
		}

		if count > 10 {
			ctx.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded", "details": "You have exceeded the maximum number of requests per minute"})
			ctx.Abort()
			return
		}

		ctx.Set("request_count", count)
		ctx.Next()
	}
}