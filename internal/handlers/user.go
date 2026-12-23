package handlers

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"github.com/student-ankitpandit/url-shortner-go/internal/model"
	"github.com/student-ankitpandit/url-shortner-go/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil	
}

func RegisterUser() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var registerUser model.RegistrationUserDetails

		if err := ctx.ShouldBindJSON(&registerUser); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
			return
		}

		validator := validator.New()

		if validationErr := validator.Struct(registerUser); validationErr != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Validation error", "details": validationErr.Error()})
			return
		}

		hashpassword, err := HashPassword(registerUser.Password)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password", "details": err.Error()})
			return
		}

		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var userColl *mongo.Collection = db.OpenCollection(db.Client, "users")

		userFilter := bson.D{{Key: "email", Value: registerUser.Email}}

		var tempUser model.User
		err = userColl.FindOne(c, userFilter).Decode(&tempUser)

		if err == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "User already exists"})
			return
		}

		if err == mongo.ErrNoDocuments {
			var user model.User
			user.ID = bson.NewObjectID().Hex()
			user.Username = registerUser.Username
			user.Email = registerUser.Email
			user.Password = hashpassword
			user.CreatedAt = time.Now()
			user.URLs = []model.URL{}

			result, err := userColl.InsertOne(c, user)

			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check user existence", "details": err.Error()})
				return
			}
			ctx.JSON(http.StatusCreated, gin.H{"message": "User registered successfully", "user": result})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error", "details": err.Error()})
			return
		}
	} 
}

func isSecureCookie(ctx *gin.Context) bool {
	return ctx.Request.TLS != nil || os.Getenv("ENV") == "production"
}

func LoginUser() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var loginDetails model.LoginUserDetails

		if err := ctx.ShouldBindJSON(&loginDetails); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user data", "details": err.Error()})
			return
		}
		validate := validator.New()
		if err := validate.Struct(loginDetails); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
			return
		}

		c, cancel := context.WithTimeout(ctx.Request.Context(), 3*time.Second)
		defer cancel()
		userCollection := db.OpenCollection(db.Client, "users")

		var foundUser model.User
		filter := bson.D{{Key: "email", Value: loginDetails.Email}}
		if err := userCollection.FindOne(c, filter).Decode(&foundUser); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(loginDetails.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		tokenPair, err := utils.GenerateTokenPair(foundUser.ID, foundUser.Email)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate tokens", "details": err.Error()})
			return
		}

		if err := utils.UpdateAllTokens(foundUser.ID, tokenPair.AccessToken, tokenPair.RefreshToken, db.Client); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tokens"})
			return
		}

		secure := isSecureCookie(ctx)

		http.SetCookie(ctx.Writer, &http.Cookie{
			Name:     "access_token",
			Value:    tokenPair.AccessToken,
			Path:     "/",
			MaxAge:   86400,
			Secure:   secure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		http.SetCookie(ctx.Writer, &http.Cookie{
			Name:     "refresh_token",
			Value:    tokenPair.RefreshToken,
			Path:     "/",
			MaxAge:   604800,
			Secure:   secure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		ctx.JSON(http.StatusOK, gin.H{
			"_id":      foundUser.ID,
			"username": foundUser.Username,
			"email":    foundUser.Email,
		})
	}
}

func LogoutUser() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, exists := ctx.Get("user_id")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User is not logged in"})
			return
		}

		userID, ok := id.(string)
		if !ok {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user session"})
			return
		}

		err := utils.UpdateAllTokens(userID, "", "", db.Client)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tokens"})
			return
		}

		secure := isSecureCookie(ctx)

		http.SetCookie(ctx.Writer, &http.Cookie{
			Name:     "access_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Secure:   secure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		http.SetCookie(ctx.Writer, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Secure:   secure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		ctx.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	}
}