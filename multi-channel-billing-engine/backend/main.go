package main

import (
	"multi-channel-billing-engine/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	config.SetupDatabase()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	r.Run() // Default listens on :8080
}