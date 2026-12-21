package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"github.com/student-ankitpandit/url-shortner-go/internal/utils"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, err := utils.GetAccessToken(ctx)

		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": err.Error()})
			ctx.Abort()
			return
		}

		if token == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": "Access token is missing"})
			ctx.Abort()
			return
		}

		accessTokenClaims, err := utils.ValidateAccessToken(token)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": "Invalid access token"})
			ctx.Abort()
			return
		}

		isTokenActive, err := utils.IsAccessTokenValid(accessTokenClaims.UserID, token, db.Client)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify login session", "details": err.Error()})
			ctx.Abort()
			return
		}

		if !isTokenActive {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Failed to logged in", "details": "Invalid login session"})
			ctx.Abort()
			return
		}

		ctx.Set("user_id", accessTokenClaims.UserID)
		ctx.Next()
	}
}