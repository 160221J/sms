package main

import (
	"log"

	"strings"

	"student-management-system/internal/config"
	"student-management-system/internal/database"
	"student-management-system/internal/routes"
	"student-management-system/internal/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// allowedOrigin lets local Vite and this project's Vercel URLs call the API.
// Preview deploys get a new host each time (sms-<id>-umesh160221.vercel.app).
func allowedOrigin(origin string) bool {
	switch origin {
	case "http://localhost:5173", "http://localhost:5174":
		return true
	}
	return strings.HasPrefix(origin, "https://sms-") &&
		strings.HasSuffix(origin, "-umesh160221.vercel.app")
}

func main() {

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize JWT secret
	utils.SetJWTSecret(cfg.JWTSecret)

	// Connect to PostgreSQL
	database.Connect(cfg)

	// Create Gin router
	router := gin.Default()

	// Configure CORS
	router.Use(cors.New(cors.Config{
		AllowOriginFunc: allowedOrigin,
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
	}))

	// Register all routes
	routes.SetupRoutes(router)

	log.Printf("🚀 Server running on port %s\n", cfg.Port)

	// Start server
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
