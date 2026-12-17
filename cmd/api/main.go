package main

import (
	"log"
	"net/http"
	

	"github.com/gin-gonic/gin"
	
)

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	if err := r.Run(); err != nil {
		log.Fatalf("failed to start the server %v", err)
	}
}