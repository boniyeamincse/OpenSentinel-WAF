package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/opensentinel/opensentinel-waf/backend/internal/database"
	"github.com/opensentinel/opensentinel-waf/backend/internal/handlers"
	"github.com/opensentinel/opensentinel-waf/backend/internal/middleware"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	database.InitDB()

	// Initialize Redis
	database.InitRedis()

	// Setup Gin router
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.RateLimiter())

	// API routes
	api := r.Group("/api/v1")
	{
		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/register", handlers.Register)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthRequired())
		{
			// WAF rules management
			rules := protected.Group("/rules")
			{
				rules.GET("", handlers.GetRules)
				rules.POST("", handlers.CreateRule)
				rules.PUT("/:id", handlers.UpdateRule)
				rules.DELETE("/:id", handlers.DeleteRule)
			}

			// Attack logs
			logs := protected.Group("/logs")
			{
				logs.GET("", handlers.GetLogs)
				logs.GET("/:id", handlers.GetLog)
			}

			// Dashboard analytics
			dashboard := protected.Group("/dashboard")
			{
				dashboard.GET("/stats", handlers.GetDashboardStats)
				dashboard.GET("/attacks", handlers.GetAttackTrends)
			}

			// User management (Admin only)
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminRequired())
			{
				admin.GET("/users", handlers.GetUsers)
				admin.POST("/users", handlers.CreateUser)
				admin.PUT("/users/:id", handlers.UpdateUser)
				admin.DELETE("/users/:id", handlers.DeleteUser)
			}
		}
	}

	// Health check
	r.GET("/health", handlers.HealthCheck)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting OpenSentinel WAF API server on port %s", port)
	r.Run(":" + port)
}