package routes

import (
	"net/http"

	"cloudinary-app/internal/handlers"
	"cloudinary-app/internal/middleware"
	"cloudinary-app/internal/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func Setup(db *mongo.Database, authService *services.AuthService, cloudinaryService *services.CloudinaryService) *gin.Engine {
	router := gin.Default()

	// Load HTML templates
	router.LoadHTMLGlob("templates/*")

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, authService)
	cloudinaryHandler := handlers.NewCloudinaryHandler(cloudinaryService)

	// Public routes
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/login")
	})

	// Auth web routes
	router.GET("/login", authHandler.ShowLoginPage)
	router.GET("/register", authHandler.ShowRegisterPage)
	router.GET("/logout", authHandler.Logout)

	// Test route (public for testing)
	router.GET("/test-upload", func(c *gin.Context) {
		c.HTML(http.StatusOK, "test-upload.html", gin.H{
			"title": "Test Upload",
		})
	})

	// Protected web routes
	protected := router.Group("/")
	protected.Use(middleware.WebAuthMiddleware(authService))
	{
		protected.GET("/dashboard", authHandler.ShowDashboard)
	}

	// API routes
	api := router.Group("/api")
	{
		// Auth API routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected API routes
		protectedAPI := api.Group("/")
		protectedAPI.Use(middleware.AuthMiddleware(authService))
		{
			// Cloudinary routes
			cloudinary := protectedAPI.Group("/cloudinary")
			{
				cloudinary.POST("/upload-image", cloudinaryHandler.UploadImage)
				cloudinary.POST("/upload-video", cloudinaryHandler.UploadVideo)
				cloudinary.GET("/transform/:publicId", cloudinaryHandler.TransformImage)
				cloudinary.POST("/transform", cloudinaryHandler.TransformImageByBody) // Route baru untuk transform
				cloudinary.DELETE("/asset/:publicId", cloudinaryHandler.DeleteAsset)
				cloudinary.POST("/delete-asset", cloudinaryHandler.DeleteAssetByBody) // Route baru untuk delete
				cloudinary.GET("/assets", cloudinaryHandler.ListAssets)
				cloudinary.GET("/asset/:publicId", cloudinaryHandler.GetAssetInfo)
			}
		}
	}

	return router
}
