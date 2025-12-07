package main

import (
	"fmt"
	"log"
	"os"
	"plant-disease-backend/handlers"
	"plant-disease-backend/services"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	// Initialize ML service (using mock for now)
	mlService := services.NewMockMLService()
	fmt.Println("Initialized Mock ML Service")

	// Create Gin router
	router := gin.Default()

	// Configure CORS to allow mobile app access
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // In production, specify your mobile app's origin
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Initialize handlers
	analyzeHandler := handlers.NewAnalyzeHandler(mlService)

	// API routes
	api := router.Group("/api")
	{
		api.POST("/analyze", analyzeHandler.Handle)
	}

	// Health check endpoint
	router.GET("/health", handlers.HealthHandler)

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Plant Disease Detection API",
			"version": "1.0.0",
			"endpoints": gin.H{
				"health":  "/health",
				"analyze": "/api/analyze (POST)",
			},
		})
	})

	// Start server
	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("\n🌱 Plant Disease Detection API Server\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("Server running on http://localhost%s\n", addr)
	fmt.Printf("Health check: http://localhost%s/health\n", addr)
	fmt.Printf("API endpoint: http://localhost%s/api/analyze\n", addr)
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
