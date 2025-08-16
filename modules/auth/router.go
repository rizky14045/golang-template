package auth

import (
	"template/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes initializes routes for user-related endpoints
func SetupRoutes(router *gin.RouterGroup, db *gorm.DB) {

	// Dependency injection
	authRepo := NewAuthRepository(db)
	authService := NewAuthService(authRepo)
	authHandler := NewAuthHandler(authService)

	// Route
	auth := router.Group("/auth")
	auth.POST("/login", authHandler.Login)
	auth.POST("/logout", middleware.JWTMiddleware(), authHandler.Login)
}
