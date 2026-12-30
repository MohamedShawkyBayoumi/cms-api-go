// main.go
package main

import (
	"cms-backend/routes"
	"cms-backend/utils"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"
)

// @title CMS Backend API
// @version 1.0
// @description This is a backend API for a Content Management System (CMS).
// @host localhost:8080
// @BasePath /api/v1

func main() {
	// Initialize database connection
	db, err := utils.ConnectDB()
	if err != nil {
		log.Fatalf("Could not initialize the database: %v", err)
	}

	// Get the underlying *sql.DB instance and defer its closure
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}
	defer sqlDB.Close()

	// Set Gin mode based on environment
	if os.Getenv("ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Initialize routes
	routes.InitializeRoutes(router, db)

	// Run the server
	port := getEnv("PORT", "8080")

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
