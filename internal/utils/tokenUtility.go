package utils

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/student-ankitpandit/url-shortner-go/internal/db"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func accessSecret() ([]byte, error) {
	secret := os.Getenv("SECRET_ACCESS_KEY")
	if secret == "" {
		return nil, errors.New("SECRET_ACCESS_KEY environment variable is not set")
	}
	return []byte(secret), nil
}

func refreshSecret() ([]byte, error) {
	secret := os.Getenv("SECRET_REFRESH_KEY")
	if secret == "" {
		return nil, errors.New("SECRET_REFRESH_KEY environment variable is not set")
	}
	return []byte(secret), nil
}

type AccessClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func GenerateTokenPair(userID string, email string) (*TokenPair, error) {
	accessClaims := &AccessClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	refreshClaims := &RefreshClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	accessKey, err := accessSecret()
	if err != nil {
		return nil, err
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(accessKey)
	if err != nil {
		return nil, err
	}

	refreshKey, err := refreshSecret()
	if err != nil {
		return nil, err
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(refreshKey)

	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func ValidateAccessToken(tokenString string) (*AccessClaims, error) {
	AccessClaims := &AccessClaims{}

	token, err := jwt.ParseWithClaims(tokenString, AccessClaims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}

		return accessSecret()
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return AccessClaims, nil
}

func RefreshAccessToken(refreshTokenString string) (*string, error) {
	claims := &RefreshClaims{}

	token, err := jwt.ParseWithClaims(refreshTokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return refreshSecret()
	}, 
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	accessClaims := &AccessClaims{
		UserID: claims.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	accessKey, err := accessSecret()
	if err != nil {
		return nil, err
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(accessKey)
	if err != nil {
		return nil, err
	}

	return &accessToken, nil
}

func GetAccessToken(ctx *gin.Context) (string, error) {
	token, err := ctx.Cookie("access_token")
	if err != nil {
		return "", errors.New("access token cookie is missing")
	}
	if token == "" {
		return "", errors.New("access token is missing")
	}

	return token, nil
}

func UpdateAllTokens(userId, accessToken string, refreshToken string, client *mongo.Client) (err error) {
	context, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	updatedAt, _ := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

	updatedTokens := bson.D{
		{Key: "$set", Value: bson.M{
			"access_token": accessToken,
			"refresh_token": refreshToken,
			"updated_at": updatedAt,
		}},
	}

	var usercoll *mongo.Collection = db.OpenCollection(client, "users")

	result, err := usercoll.UpdateOne(context, bson.M{"_id": userId}, updatedTokens)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("no user found with the given ID")
	}

	return nil
}

func IsAccessTokenValid(userID, accessToken string, client *mongo.Client) (bool, error) {
	c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	userColl := db.OpenCollection(client, "users")
	err := userColl.FindOne(c, bson.M{
		"_id": userID,
		"access_token": accessToken,
		}).Err()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		}
		return false, err
	}
	return true, nil
}