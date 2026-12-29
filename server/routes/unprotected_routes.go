package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/monisdx/ATS-Resume-Analyzer/server/controllers"
)

func SetUnprotectedRoutes(router *gin.Engine, db *gorm.DB) {
	
	router.POST("/register", controllers.RegisterUser(db))
	router.POST("/login", controllers.LoginUser(db))
	router.POST("/google-oauth", controllers.GoogleOAuth(db))

}
