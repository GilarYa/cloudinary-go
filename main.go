package main

import (
	"log"
	"cloudinary-app/internal/config"
	"cloudinary-app/internal/database"
	"cloudinary-app/internal/routes"
	"cloudinary-app/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	db, err := database.Connect(cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Disconnect()

	// Initialize services
	authService := services.NewAuthService(cfg.PasetoSecretKey)
	cloudinaryService := services.NewCloudinaryService(cfg.CloudinaryCloudName, cfg.CloudinaryAPIKey, cfg.CloudinaryAPISecret)

	// Setup routes
	router := routes.Setup(db, authService, cloudinaryService)

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
