package main

import (
	"multi-channel-billing-engine/config"
	"multi-channel-billing-engine/internal/handlers"
	"multi-channel-billing-engine/internal/repositories"
	"multi-channel-billing-engine/internal/services"
	"multi-channel-billing-engine/internal/services/strategies"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.SetupDatabase()

	// Initialize dependencies
	discountService := strategies.NewDefaultDiscountServiceFromDB(db)
	strategy := &strategies.StandardStrategy{DiscountService: discountService}
	pricingService := services.NewPricingService(strategy)
	usageRecordRepo := repositories.NewUsageRecordRepository(db)
	orderService := services.NewOrderService(usageRecordRepo, pricingService)
	orderHandler := handlers.NewOrderHandler(orderService)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	// Register Order API
	api := r.Group("/api/v1")
	{
		api.POST("/orders", orderHandler.CreateOrder)
	}

	r.Run() // Default listens on :8080
}