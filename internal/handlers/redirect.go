package handlers

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/url-shortner-go/internal/redis"
)

func BenchmarkRedirectHandler(b testing.B) {
	gin.SetMode(gin.ReleaseMode)

	redis.ConnectRedis()
	defer redis.RedisClient.Close()

	router := gin.New()

	router.GET("/redirect/:shortcode", RedirectUrl())
}
