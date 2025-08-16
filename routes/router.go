package routes

import (
	"template/modules/auth"
	"template/modules/user"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {

	api := router.Group("/api")
	{
		user.SetupRoutes(api, db)
		auth.SetupRoutes(api, db)
	}

}
