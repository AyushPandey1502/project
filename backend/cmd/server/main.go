package main

import (
	"log"
	"os"

	"filevault/internal/config"
	"filevault/internal/database"
	"filevault/internal/handlers"
	"filevault/internal/middleware"
	"filevault/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}
	log.Println("Database connected successfully")

	// Create uploads directory
	if err := os.MkdirAll(cfg.UploadPath, 0755); err != nil {
		log.Fatal("Failed to create uploads directory:", err)
	}

	// Initialize services
	fileService := services.NewFileService(db, cfg.UploadPath)
	userService := services.NewUserService(db)
	authService := services.NewAuthService(userService, cfg.JWTSecret)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, userService)
	fileHandler := handlers.NewFileHandler(fileService, userService)
	adminHandler := handlers.NewAdminHandler(fileService, userService)

	// Setup router
	r := gin.Default()

	// CORS middleware
	r.Use(middleware.CORS())

	// Rate limiting middleware
	r.Use(middleware.RateLimit(cfg.RateLimitRPS))

	// Public routes
	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", authHandler.Login)
		api.POST("/auth/register", authHandler.Register)
		api.GET("/files/public/:token", fileHandler.DownloadPublic)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthRequired(cfg.JWTSecret))
	{
		// File routes
		files := protected.Group("/files")
		{
			files.POST("/upload", fileHandler.Upload)
			files.GET("/", fileHandler.List)
			files.POST("/folders", fileHandler.CreateFolder)
			files.GET("/folders", fileHandler.ListFolders)
			files.GET("/:id", fileHandler.GetFile)
			files.DELETE("/:id", fileHandler.Delete)
			files.POST("/:id/share", fileHandler.Share)
			files.GET("/:id/download", fileHandler.Download)
		}

		// Also allow GET without trailing slash for clients calling /files
		protected.GET("/files", fileHandler.List)

		// Search routes
		protected.GET("/search", fileHandler.Search)

		// User routes
		users := protected.Group("/users")
		{
			users.GET("/profile", authHandler.Profile)
			users.PUT("/profile", authHandler.UpdateProfile)
			users.GET("/stats", fileHandler.GetUserStats)
		}

		// Admin routes
		admin := protected.Group("/admin")
		admin.Use(middleware.AdminRequired())
		{
			admin.GET("/users", adminHandler.ListUsers)
			admin.GET("/files", adminHandler.ListAllFiles)
			admin.GET("/stats", adminHandler.GetSystemStats)
			admin.PUT("/users/:id/quota", adminHandler.UpdateUserQuota)
		}
	}

	log.Printf("Server starting on port 8080")
	r.Run(":8080")
}
