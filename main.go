package main

import (
	"log"
	"os"
	"time"

	"template/config"
	"template/database"
	"template/middleware"
	"template/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

func main() {
	// Load environment variables
	err := config.LoadEnv()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed DB:", err)
	}
	rate, err := limiter.NewRateFromFormatted("10-M")
	if err != nil {
		log.Fatal(err)
	}

	store := memory.NewStore()
	limiterInstance := limiter.New(store, rate)

	// Init Gin router
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Use(middleware.RateLimiter(limiterInstance))
	{
		routes.SetupRoutes(r, db)
	}

	// Run the server on configured PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default fallback
	}
	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}
