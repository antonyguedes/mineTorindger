package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/antonyguedes/mineTorindger/api/controllers"
	"github.com/antonyguedes/mineTorindger/api/fabric"
	"github.com/antonyguedes/mineTorindger/api/kafka"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Discover crypto-config path
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("failed to get current directory: %v", err)
	}
	cryptoPath := filepath.Join(cwd, "..", "network", "crypto-config")

	log.Println("Initializing Fabric Gateway connection...")
	if err := fabric.InitGateway(cryptoPath); err != nil {
		log.Fatalf("Failed to initialize Fabric Gateway: %v", err)
	}
	defer fabric.Gateway.Close()

	log.Println("Fabric Gateway connected successfully.")

	// Set up Gin router
	r := gin.Default()

	// Configure CORS
	r.Use(cors.Default())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP", "message": "mineTorindger API is running and connected to DLT"})
	})

	// Emissions Routes
	emissions := r.Group("/api/emissions")
	{
		emissions.POST("/", controllers.RecordConsumption)
		emissions.GET("/", controllers.GetAllRecords)
		emissions.GET("/:id", controllers.GetRecordByID)
	}

	// Start Kafka consumer in background
	go kafka.StartConsumer()

	log.Println("Starting REST API on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
