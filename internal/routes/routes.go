package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/url-shortner-go/internal/handlers"
	"github.com/student-ankitpandit/url-shortner-go/internal/middleware"
)

func RegisterRoutes(router *gin.Engine) {
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "Hello, World!"})
	})

	router.POST("/signup", handlers.RegisterUser())
	router.POST("/login", handlers.LoginUser())
	router.POST("/logout", middleware.AuthMiddleware(), handlers.LogoutUser())
	router.GET("/urls", middleware.AuthMiddleware(), handlers.GetUrls())
	router.POST("/shorten-url", middleware.AuthMiddleware(), middleware.RateLimiter(), handlers.ShortendUrl())
	router.GET("/redirect/:shortcode", handlers.RedirectUrl())

}