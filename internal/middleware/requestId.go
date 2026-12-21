package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIdKey = "X-Request-ID"

func RequestId() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		reqId := ctx.GetHeader(RequestIdKey)
		
		if reqId == "" {
			reqId = uuid.NewString()
		}
		
		ctx.Set(RequestIdKey, reqId)
		ctx.Header(RequestIdKey, reqId)

		start := time.Now()
		ctx.Next()
		duration := time.Since(start)
		log.Printf("Request ID: %s, Method: %s, Path: %s, Status: %d, Duration: %v", reqId, ctx.Request.Method, ctx.Request.URL.Path, ctx.Writer.Status(), duration)
	}
}